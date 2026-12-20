package store

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite" // 纯 Go 的 SQLite 驱动，Windows 上不需要 gcc
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Open 打开 SQLite：WAL + busy_timeout，写连接串行化（MaxOpenConns=1），
// 单机自用场景下这是最省心、最不容易踩 SQLITE_BUSY 的配置。
func Open(path string) (*sql.DB, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}

	dsn := fmt.Sprintf(
		"file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)",
		filepath.ToSlash(path),
	)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// 4 个连接：WAL 下读可以并行，写由 busy_timeout 排队；
	// 设成 1 会在"遍历结果集时又发查询"的地方自锁，这里留出余量。
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

// Migrate 按文件名顺序执行 migrations/*.sql，已执行过的记录在 schema_migrations 里。
// 新加表/字段只需新增 0002_xxx.sql，重启即自动升级。
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return err
	}

	applied := map[string]bool{}
	rows, err := db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return err
		}
		applied[v] = true
	}
	rows.Close()

	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		if applied[name] {
			continue
		}
		content, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}

		tx, err := db.Begin()
		if err != nil {
			return err
		}
		for _, stmt := range splitStatements(string(content)) {
			if _, err := tx.Exec(stmt); err != nil {
				tx.Rollback()
				return fmt.Errorf("%s 执行失败: %w", name, err)
			}
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)`, name, Now()); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		log.Printf("[db] 已应用迁移 %s", name)
	}
	return nil
}

// splitStatements 按分号切分 SQL，跳过 -- 注释与引号内的分号
func splitStatements(src string) []string {
	var out []string
	var b strings.Builder
	inSingle, inDouble := false, false
	lines := strings.Split(src, "\n")

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inSingle && !inDouble && strings.HasPrefix(trimmed, "--") {
			continue
		}
		for i := 0; i < len(line); i++ {
			ch := line[i]
			switch {
			case ch == '\'' && !inDouble:
				inSingle = !inSingle
			case ch == '"' && !inSingle:
				inDouble = !inDouble
			case ch == ';' && !inSingle && !inDouble:
				if stmt := strings.TrimSpace(b.String()); stmt != "" {
					out = append(out, stmt)
				}
				b.Reset()
				continue
			}
			b.WriteByte(ch)
		}
		b.WriteByte('\n')
	}
	if stmt := strings.TrimSpace(b.String()); stmt != "" {
		out = append(out, stmt)
	}
	return out
}

// Now 统一时间格式：UTC 毫秒 ISO8601，字典序即时间序
func Now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
}

// FmtTime 把 time.Time 转成库内格式
func FmtTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

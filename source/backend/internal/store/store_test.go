package store

import (
	"path/filepath"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// 空库能一次迁移到最新版，重复执行也不会报错（启动时每次都会跑一遍 Migrate）
func TestMigrateFromScratch(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "fresh.db"))
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	want := []string{
		"users", "problems", "tags", "problem_tags", "testdata_versions", "testdata_cases",
		"submissions", "submission_cases", "discussions", "comments", "likes",
		"contests", "contest_problems", "contest_participants",
		"favorites", "announcements", "notifications", "password_resets",
		"training_lists", "training_items", "teams", "team_members", "team_assignments",
		"plagiarism_runs", "plagiarism_pairs",
		"schema_migrations",
	}
	for _, name := range want {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n); err != nil {
			t.Fatalf("查询表 %s 失败: %v", name, err)
		}
		if n == 0 {
			t.Errorf("迁移后缺少表 %s", name)
		}
	}

	// 迁移记录条数应与 migrations 目录里的文件数一致
	var applied int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatalf("读取迁移记录失败: %v", err)
	}
	if applied < 8 {
		t.Errorf("迁移记录应有 8 条以上，实际 %d", applied)
	}

	// 幂等：再跑一次不应重新执行任何一条
	if err := Migrate(db); err != nil {
		t.Fatalf("重复迁移应幂等，实际报错: %v", err)
	}
	var after int
	_ = db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&after)
	if after != applied {
		t.Errorf("重复迁移后记录数变了：%d → %d", applied, after)
	}
}

// 0007 给 submission_cases 加的四个字段必须在，评测详情页要靠它们
func TestSubmissionCasesIOColumns(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "cols.db"))
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	rows, err := db.Query(`PRAGMA table_info(submission_cases)`)
	if err != nil {
		t.Fatalf("读取表结构失败: %v", err)
	}
	defer rows.Close()

	cols := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull int
		var dflt any
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("扫描表结构失败: %v", err)
		}
		cols[name] = true
	}
	for _, c := range []string{"input_data", "user_output", "expected_output", "diff_hint"} {
		if !cols[c] {
			t.Errorf("submission_cases 缺少字段 %s", c)
		}
	}
}

// 种子数据只在空库写入一次，重启不会重复插
func TestSeedIsIdempotent(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "seed.db"))
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	cfg := testConfig()
	if err := Seed(db, cfg); err != nil {
		t.Fatalf("第一次种子失败: %v", err)
	}
	var users1, problems1 int
	_ = db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users1)
	_ = db.QueryRow(`SELECT COUNT(*) FROM problems`).Scan(&problems1)
	// 现在只留一个超级管理员账号，所以人数就是 1
	if users1 < 1 || problems1 < 4 {
		t.Fatalf("种子数据不足：users=%d problems=%d", users1, problems1)
	}

	if err := Seed(db, cfg); err != nil {
		t.Fatalf("第二次种子失败: %v", err)
	}
	var users2, problems2 int
	_ = db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users2)
	_ = db.QueryRow(`SELECT COUNT(*) FROM problems`).Scan(&problems2)
	if users2 != users1 || problems2 != problems1 {
		t.Errorf("种子重复写入：users %d→%d problems %d→%d", users1, users2, problems1, problems2)
	}
}

// 老库升级：内置 admin 改名为 FSOJ（id 不变）、演示账号连同数据一起清掉；
// 重复执行不再动手，也不覆盖已改过的 FSOJ 密码。
func TestEnsureSoleAdminUpgradesLegacyDB(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	now := Now()
	adminID, err := insertUser(db, "admin", "admin123", "平台管理员", "admin@local.oj", "admin", now)
	if err != nil {
		t.Fatalf("插入 admin 失败: %v", err)
	}
	if _, err := db.Exec(`UPDATE users SET is_super = 1 WHERE id = ?`, adminID); err != nil {
		t.Fatal(err)
	}
	demoID, err := insertUser(db, "demo", "123456", "本地使用者", "demo@local.oj", "user", now)
	if err != nil {
		t.Fatalf("插入 demo 失败: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO notifications(user_id, type, title, content, link, created_at) VALUES(?,?,?,?,?,?)`,
		demoID, "system", "欢迎", "欢迎使用", "", now); err != nil {
		t.Fatalf("插入通知失败: %v", err)
	}

	if err := EnsureSoleAdmin(db); err != nil {
		t.Fatalf("账号收口失败: %v", err)
	}

	var n int
	for _, name := range []string{"admin", "demo"} {
		_ = db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, name).Scan(&n)
		if n != 0 {
			t.Fatalf("账号 %s 应该被清掉，实际还有 %d 条", name, n)
		}
	}
	var id int64
	var hash string
	var isSuper int
	if err := db.QueryRow(`SELECT id, password_hash, is_super FROM users WHERE username = 'FSOJ'`).Scan(&id, &hash, &isSuper); err != nil {
		t.Fatalf("没找到 FSOJ: %v", err)
	}
	if id != adminID {
		t.Fatalf("FSOJ 应沿用 admin 的 id（%d），实际 %d", adminID, id)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte("FSOJ2026")) != nil {
		t.Fatal("FSOJ 的初始密码应为 FSOJ2026")
	}
	if isSuper != 1 {
		t.Fatal("FSOJ 应是超级管理员")
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ?`, demoID).Scan(&n)
	if n != 0 {
		t.Fatalf("demo 的通知应清掉，剩 %d 条", n)
	}

	// 用户自己改了密码之后再启动，不能被重置回 FSOJ2026
	newHash, _ := bcrypt.GenerateFromPassword([]byte("my-own-pass"), bcrypt.DefaultCost)
	if _, err := db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, string(newHash), id); err != nil {
		t.Fatal(err)
	}
	if err := EnsureSoleAdmin(db); err != nil {
		t.Fatalf("二次执行失败: %v", err)
	}
	_ = db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, id).Scan(&hash)
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte("my-own-pass")) != nil {
		t.Fatal("二次启动不该覆盖用户自己设置的密码")
	}
}

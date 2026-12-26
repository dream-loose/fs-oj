package store

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"log"
)

// 内置课程内容：由 CSP/NOIP 考纲教程包整理而来，随二进制一起发布。
// 只在 chapters 表为空时导入一次，之后完全交给后台维护。
//
//go:embed seed_chapters.json
var chapterSeedJSON []byte

type chapterSeed struct {
	Ordinal     int    `json:"ordinal"`
	Group       string `json:"grp"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Content     string `json:"content"`
	PassPercent int    `json:"passPercent"`
	Enabled     int    `json:"enabled"`
}

// SeedChapters 首次启动时把内置的章节讲解灌进库
func SeedChapters(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM chapters`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	var list []chapterSeed
	if err := json.Unmarshal(chapterSeedJSON, &list); err != nil {
		return err
	}
	if len(list) == 0 {
		return nil
	}

	now := Now()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO chapters(ordinal, grp, title, summary, content, pass_percent, enabled, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, ch := range list {
		if _, err := stmt.Exec(ch.Ordinal, ch.Group, ch.Title, ch.Summary, ch.Content, ch.PassPercent, ch.Enabled, now, now); err != nil {
			tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("[db] 已导入 %d 章训练讲解", len(list))
	return nil
}

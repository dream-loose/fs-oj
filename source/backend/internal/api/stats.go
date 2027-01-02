package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// todayStart 本地时区当天 00:00，转成库内时间格式
func todayStart() string {
	now := time.Now()
	y, m, d := now.Date()
	return store.FmtTime(time.Date(y, m, d, 0, 0, 0, 0, now.Location()))
}

func (a *API) statsOverview(c *gin.Context) {
	var problemCount, userCount, submissionCount, todayCount, acceptCount int
	// 一次查询拿齐所有统计，少开 4 次库连接往返
	_ = a.db.QueryRow(`SELECT
			(SELECT COUNT(*) FROM problems WHERE visibility = 'public'),
			(SELECT COUNT(*) FROM users),
			(SELECT COUNT(*) FROM submissions),
			(SELECT COUNT(*) FROM submissions WHERE created_at >= ?),
			(SELECT COUNT(*) FROM submissions WHERE verdict = 'AC')`, todayStart()).
		Scan(&problemCount, &userCount, &submissionCount, &todayCount, &acceptCount)

	acceptRate := 0.0
	if submissionCount > 0 {
		acceptRate = float64(acceptCount) / float64(submissionCount)
	}

	recent := []model.RecentAC{}
	rows, err := a.db.Query(`SELECT s.id, u.nickname, p.display_id, p.title, s.created_at
		FROM submissions s JOIN users u ON u.id = s.user_id JOIN problems p ON p.id = s.problem_id
		WHERE s.verdict = 'AC' ORDER BY s.id DESC LIMIT 8`)
	if err == nil {
		for rows.Next() {
			var r model.RecentAC
			if err := rows.Scan(&r.ID, &r.Username, &r.ProblemDisplayID, &r.ProblemTitle, &r.Time); err == nil {
				recent = append(recent, r)
			}
		}
		rows.Close()
	}

	a.ok(c, model.StatsOverview{
		ProblemCount:         problemCount,
		UserCount:            userCount,
		SubmissionCount:      submissionCount,
		TodaySubmissionCount: todayCount,
		AcceptRate:           acceptRate,
		RecentAC:             recent,
	})
}

func (a *API) statsRank(c *gin.Context) {
	rows, err := a.db.Query(`SELECT id, username, nickname, solved_count, rating FROM users
		WHERE is_banned = 0 ORDER BY solved_count DESC, id ASC LIMIT 20`)
	if err != nil {
		a.fail(c, 500, "查询排行失败")
		return
	}
	defer rows.Close()

	list := make([]model.RankRow, 0, 20)
	for rows.Next() {
		var r model.RankRow
		if err := rows.Scan(&r.ID, &r.Username, &r.Nickname, &r.SolvedCount, &r.Rating); err == nil {
			list = append(list, r)
		}
	}
	a.ok(c, list)
}

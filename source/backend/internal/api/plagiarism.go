package api

import (
	"database/sql"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/anticheat"
	"fs-oj/backend/internal/store"
)

// 代码查重
//
// 后台手动对某道题跑一次：把最近 N 天、非编译错误、不同用户的提交两两比一遍，
// 超过阈值的记进 plagiarism_pairs。自用规模（单题一两百条提交）一次几秒内跑完，
// 所以直接在请求里同步算，不额外引入任务队列。

type plagiarismScanReq struct {
	Days      int     `json:"days"`      // 考察最近多少天，默认 30
	Threshold float64 `json:"threshold"` // 相似度阈值，默认 0.75
	Limit     int     `json:"limit"`     // 最多比较多少条最近提交，默认 150
}

type keywordPlagiarismPair struct {
	ID          int64   `json:"id"`
	ProblemID   int64   `json:"problemId"`
	ProblemDid  string  `json:"problemDisplayId"`
	ProblemName string  `json:"problemTitle"`
	SubA        int64   `json:"subA"`
	SubB        int64   `json:"subB"`
	UserA       string  `json:"userA"`
	NickA       string  `json:"nickA"`
	UserB       string  `json:"userB"`
	NickB       string  `json:"nickB"`
	Similarity  float64 `json:"similarity"`
	Kind        string  `json:"kind"`
	Shared      int     `json:"shared"`
	CreatedAt   string  `json:"createdAt"`
}

// adminPlagiarismScan POST /admin/problems/:id/plagiarism
func (a *API) adminPlagiarismScan(c *gin.Context) {
	problemID := atoi64(c.Param("id"))

	var req plagiarismScanReq
	_ = c.ShouldBindJSON(&req)
	if req.Days <= 0 || req.Days > 365 {
		req.Days = 30
	}
	if req.Threshold <= 0 || req.Threshold > 1 {
		req.Threshold = 0.75
	}
	if req.Limit <= 1 || req.Limit > 400 {
		req.Limit = 150
	}

	var displayID, title string
	if err := a.db.QueryRow(`SELECT display_id, title FROM problems WHERE id=?`, problemID).Scan(&displayID, &title); err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}

	since := time.Now().UTC().AddDate(0, 0, -req.Days).Format("2006-01-02T15:04:05.000Z")
	rows, err := a.db.Query(`SELECT s.id, s.user_id, u.username, u.nickname, s.source_code
		FROM submissions s JOIN users u ON u.id = s.user_id
		WHERE s.problem_id=? AND s.verdict<>'CE' AND length(s.source_code) > 0 AND s.created_at >= ?
		ORDER BY s.id DESC LIMIT ?`, problemID, since, req.Limit)
	if err != nil {
		a.fail(c, 500, "读取提交失败")
		return
	}

	type item struct {
		id       int64
		userID   int64
		username string
		nickname string
		fp       *anticheat.Fingerprint
	}
	items := make([]item, 0, req.Limit)
	for rows.Next() {
		var it item
		var code string
		if err := rows.Scan(&it.id, &it.userID, &it.username, &it.nickname, &code); err != nil {
			continue
		}
		it.fp = anticheat.Build(code)
		// token 太少（比如只写了个 main 空壳）比出来没意义
		if it.fp.Tokens < 20 {
			continue
		}
		items = append(items, it)
	}
	rows.Close()

	res, err := a.db.Exec(`INSERT INTO plagiarism_runs(problem_id, days, threshold, scanned, pairs, created_at) VALUES(?,?,?,?,?,?)`,
		problemID, req.Days, req.Threshold, len(items), 0, store.Now())
	if err != nil {
		a.fail(c, 500, "记录查重任务失败")
		return
	}
	runID, _ := res.LastInsertId()

	type pair struct {
		a, b  item
		score float64
		kind  string
		share int
	}
	found := make([]pair, 0, 16)
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			// 同一个人的两次提交比不出抄袭
			if items[i].userID == items[j].userID {
				continue
			}
			score, kind, shared := anticheat.Compare(items[i].fp, items[j].fp)
			if score < req.Threshold {
				continue
			}
			if items[i].id > items[j].id {
				items[i], items[j] = items[j], items[i]
			}
			found = append(found, pair{a: items[i], b: items[j], score: score, kind: kind, share: shared})
		}
	}

	sort.Slice(found, func(i, j int) bool { return found[i].score > found[j].score })

	inserted := 0
	for _, p := range found {
		_, err := a.db.Exec(`INSERT INTO plagiarism_pairs(run_id, problem_id, sub_a, sub_b, user_a, user_b, similarity, kind, shared, created_at)
			VALUES(?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(problem_id, sub_a, sub_b) DO UPDATE SET similarity=excluded.similarity, kind=excluded.kind,
				shared=excluded.shared, run_id=excluded.run_id, created_at=excluded.created_at`,
			runID, problemID, p.a.id, p.b.id, p.a.userID, p.b.userID, p.score, p.kind, p.share, store.Now())
		if err == nil {
			inserted++
		}
	}
	_, _ = a.db.Exec(`UPDATE plagiarism_runs SET pairs=? WHERE id=?`, inserted, runID)

	a.ok(c, gin.H{
		"runId":         runID,
		"problemId":     problemID,
		"displayId":     displayID,
		"title":         title,
		"scanned":       len(items),
		"pairs":         inserted,
		"threshold":     req.Threshold,
		"days":          req.Days,
		"comparedPairs": len(items) * (len(items) - 1) / 2,
	})
}

// adminPlagiarismList GET /admin/plagiarism?problemId=&minScore=&limit=
func (a *API) adminPlagiarismList(c *gin.Context) {
	where := []string{"1=1"}
	args := []any{}
	if pid := c.Query("problemId"); pid != "" && pid != "0" {
		where = append(where, "p.problem_id = ?")
		args = append(args, atoi64(pid))
	}
	minScore := 0.0
	if v := c.Query("minScore"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 && f <= 1 {
			minScore = f
		}
	}
	if minScore > 0 {
		where = append(where, "p.similarity >= ?")
		args = append(args, minScore)
	}
	limit := 100
	if v := c.Query("limit"); v != "" {
		if n := int(atoi64(v)); n > 0 && n <= 500 {
			limit = n
		}
	}
	args = append(args, limit)

	rows, err := a.db.Query(`SELECT p.id, p.problem_id, pr.display_id, pr.title, p.sub_a, p.sub_b,
			ua.username, ua.nickname, ub.username, ub.nickname, p.similarity, p.kind, p.shared, p.created_at
		FROM plagiarism_pairs p
		JOIN problems pr ON pr.id = p.problem_id
		JOIN users ua ON ua.id = p.user_a
		JOIN users ub ON ub.id = p.user_b
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY p.similarity DESC, p.id DESC LIMIT ?`, args...)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	list := make([]keywordPlagiarismPair, 0, 32)
	for rows.Next() {
		var it keywordPlagiarismPair
		if err := rows.Scan(&it.ID, &it.ProblemID, &it.ProblemDid, &it.ProblemName, &it.SubA, &it.SubB,
			&it.UserA, &it.NickA, &it.UserB, &it.NickB, &it.Similarity, &it.Kind, &it.Shared, &it.CreatedAt); err != nil {
			continue
		}
		list = append(list, it)
	}
	rows.Close()
	a.ok(c, gin.H{"list": list, "total": len(list)})
}

// adminPlagiarismDetail GET /admin/plagiarism/:id
// 返回两份提交的源码、作者、相似度，以及「最像的几段」原始片段
func (a *API) adminPlagiarismDetail(c *gin.Context) {
	id := atoi64(c.Param("id"))

	var (
		pID, pProblemID, subA, subB int64
		sim                         float64
		kind                        string
		shared                      int
		createdAt                   string
	)
	err := a.db.QueryRow(`SELECT id, problem_id, sub_a, sub_b, similarity, kind, shared, created_at
		FROM plagiarism_pairs WHERE id=?`, id).Scan(&pID, &pProblemID, &subA, &subB, &sim, &kind, &shared, &createdAt)
	if err == sql.ErrNoRows {
		a.fail(c, 404, "记录不存在")
		return
	}
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}

	type side struct {
		ID          int64  `json:"id"`
		Username    string `json:"username"`
		Nickname    string `json:"nickname"`
		CodeLength  int    `json:"codeLength"`
		SourceCode  string `json:"sourceCode"`
		Verdict     string `json:"verdict"`
		Score       int    `json:"score"`
		CreatedAt   string `json:"createdAt"`
		ProblemDid  string `json:"problemDisplayId"`
		ProblemName string `json:"problemTitle"`
	}
	readSide := func(subID int64) (side, error) {
		var s side
		err := a.db.QueryRow(`SELECT s.id, u.username, u.nickname, s.code_length, s.source_code, s.verdict, s.score,
				s.created_at, p.display_id, p.title
			FROM submissions s JOIN users u ON u.id=s.user_id JOIN problems p ON p.id=s.problem_id
			WHERE s.id=?`, subID).Scan(&s.ID, &s.Username, &s.Nickname, &s.CodeLength, &s.SourceCode,
			&s.Verdict, &s.Score, &s.CreatedAt, &s.ProblemDid, &s.ProblemName)
		return s, err
	}
	aSide, errA := readSide(subA)
	bSide, errB := readSide(subB)
	if errA != nil || errB != nil {
		a.fail(c, 404, "提交已不存在")
		return
	}

	a.ok(c, gin.H{
		"id":          pID,
		"problemId":   pProblemID,
		"similarity":  sim,
		"kind":        kind,
		"shared":      shared,
		"createdAt":   createdAt,
		"a":           aSide,
		"b":           bSide,
		"sharedCodes": anticheat.TopShared(aSide.SourceCode, bSide.SourceCode, 5),
	})
}

// adminPlagiarismDelete DELETE /admin/plagiarism/:id —— 判成误报就删掉
func (a *API) adminPlagiarismDelete(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.db.Exec(`DELETE FROM plagiarism_pairs WHERE id=?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, true)
}

// 用户提交日历（洛谷那种绿格子）
type calendarDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
	AC    int    `json:"ac"`
}

// userCalendar GET /users/:username/calendar?days=182
// 按北京时间（UTC+8）分天统计，跟用户看到的日期一致
func (a *API) userCalendar(c *gin.Context) {
	username := c.Param("username")
	var uid int64
	if err := a.db.QueryRow(`SELECT id FROM users WHERE username=?`, username).Scan(&uid); err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}

	days := 182 // 半年，26 周
	if v := c.Query("days"); v != "" {
		if n := int(atoi64(v)); n >= 7 && n <= 730 {
			days = n
		}
	}

	since := time.Now().UTC().AddDate(0, 0, -days).Format("2006-01-02T15:04:05.000Z")
	rows, err := a.db.Query(`SELECT date(datetime(replace(substr(created_at,1,19),'T',' '), '+8 hours')) AS d,
			COUNT(*), SUM(CASE WHEN verdict='AC' THEN 1 ELSE 0 END)
		FROM submissions WHERE user_id=? AND created_at >= ?
		GROUP BY d ORDER BY d`, uid, since)
	if err != nil {
		a.fail(c, 500, "统计失败")
		return
	}
	list := make([]calendarDay, 0, days)
	total, acTotal, max := 0, 0, 0
	for rows.Next() {
		var d sql.NullString
		var cnt int
		var ac sql.NullInt64
		if err := rows.Scan(&d, &cnt, &ac); err != nil {
			continue
		}
		if !d.Valid {
			continue
		}
		day := calendarDay{Date: d.String, Count: cnt, AC: int(ac.Int64)}
		list = append(list, day)
		total += cnt
		acTotal += day.AC
		if cnt > max {
			max = cnt
		}
	}
	rows.Close()

	a.ok(c, gin.H{
		"days":  list,
		"total": total,
		"ac":    acTotal,
		"max":   max,
		"span":  days,
	})
}

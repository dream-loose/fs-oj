package api

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"

	"github.com/gin-gonic/gin"
)

/* ==================== 公开 Rated 赛审核申请 ====================

规则：
  · 只有「公开比赛」（全站赛，owner_team_id = 0）才允许计入 rating，且由管理员设。
  · 团队比赛一律不计 rating。团队想办公开 Rated 赛，先在团队里把比赛建好、
    配好题目，再在团队页的比赛卡片上点「转为公开赛」提交；这是唯一入口，
    工单系统里不再提供比赛申请分类。
  · 管理员审一遍（题目数量、题面、测试点、难度标注、原创性）通过后，比赛转成
    全站公开赛，才由管理员决定是否计入 rating。
================================================================== */

// requestRatedContest POST /contests/:id/request-rated  {note, div}
func (a *API) requestRatedContest(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	cid := atoi64(c.Param("id"))
	ct, err := a.loadContest(cid)
	if err != nil {
		a.fail(c, 404, "比赛不存在")
		return
	}
	if ct.OwnerTeamID == 0 {
		a.fail(c, 400, "这已经是公开比赛了")
		return
	}
	if ct.RatedAt != "" {
		a.fail(c, 400, "这场比赛已经结算过 rating，不能再申请")
		return
	}
	if !canManage(a.teamAccess(ct.OwnerTeamID, u)) {
		a.fail(c, 403, "只有团长或教练能提交审核工单")
		return
	}

	var body struct {
		Note string `json:"note"`
		Div  int    `json:"div"`
	}
	_ = c.ShouldBindJSON(&body)

	// 同一场比赛只允许有一条待审工单；已经通过的也不用再提
	var pending int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_requests WHERE contest_id = ? AND status = 'pending'`, cid).Scan(&pending)
	if pending > 0 {
		a.fail(c, 400, "这场比赛已经提交过审核，等管理员处理就好")
		return
	}
	var approved int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_requests WHERE contest_id = ? AND status = 'approved'`, cid).Scan(&approved)
	if approved > 0 {
		a.fail(c, 400, "这场比赛已经通过审核了")
		return
	}

	div := normDiv(body.Div)
	if body.Div < 1 || body.Div > 4 {
		div = normDiv(ct.Div)
	}
	var teamName string
	_ = a.db.QueryRow(`SELECT name FROM teams WHERE id = ?`, ct.OwnerTeamID).Scan(&teamName)
	var problemCount int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_problems WHERE contest_id = ?`, cid).Scan(&problemCount)

	now := store.Now()
	res, err := a.db.Exec(`INSERT INTO contest_requests
		(contest_id, team_id, team_name, applicant_id, applicant_name, note, div, problem_count, status, created_at)
		VALUES(?,?,?,?,?,?,?,?,'pending',?)`,
		cid, ct.OwnerTeamID, teamName, u.ID, u.Nickname, strings.TrimSpace(body.Note), div, problemCount, now)
	if err != nil {
		a.fail(c, 500, "提交失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()

	// 通知所有管理员（含超级账号）
	admins := []struct {
		id   int64
		name string
	}{}
	rows, err := a.db.Query(`SELECT id, nickname FROM users WHERE role = 'admin'`)
	if err == nil {
		for rows.Next() {
			var t struct {
				id   int64
				name string
			}
			if rows.Scan(&t.id, &t.name) == nil {
				admins = append(admins, t)
			}
		}
		rows.Close()
	}
	for _, ad := range admins {
		a.createNotification(ad.id, u.ID, "system",
			"新比赛审核工单："+ct.Title,
			teamName+" 申请把「"+ct.Title+"」（Div."+itoa(int64(div))+"，"+itoa(int64(problemCount))+" 题）转为公开赛，去「工单大厅 · 比赛审核」看。",
			"/admin/tickets")
	}

	a.ok(c, gin.H{"id": id, "status": "pending", "problemCount": problemCount, "div": div})
}

// contestRequestOf GET /contests/:id/request-rated —— 看这场比赛的最新工单
func (a *API) contestRequestOf(c *gin.Context) {
	cid := atoi64(c.Param("id"))
	ct, err := a.loadContest(cid)
	if err != nil {
		a.fail(c, 404, "比赛不存在")
		return
	}
	if ct.OwnerTeamID != 0 {
		u := a.currentUser(c)
		if u == nil || a.teamAccess(ct.OwnerTeamID, u) == "" {
			a.fail(c, 403, "你不在这个团队里")
			return
		}
	}
	req, err := a.latestRequestOf(cid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.ok(c, nil)
			return
		}
		a.fail(c, 500, "查询失败")
		return
	}
	a.ok(c, req)
}

func (a *API) latestRequestOf(contestID int64) (*model.ContestRequest, error) {
	var r model.ContestRequest
	err := a.db.QueryRow(`SELECT id, contest_id, team_id, team_name, applicant_id, applicant_name, note, div,
		problem_count, status, reviewer_name, review_note, created_at, reviewed_at
		FROM contest_requests WHERE contest_id = ? ORDER BY id DESC LIMIT 1`, contestID).
		Scan(&r.ID, &r.ContestID, &r.TeamID, &r.TeamName, &r.ApplicantID, &r.ApplicantName, &r.Note, &r.Div,
			&r.ProblemCount, &r.Status, &r.ReviewerName, &r.ReviewNote, &r.CreatedAt, &r.ReviewedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// adminContestRequests GET /admin/contest-requests?status=pending
func (a *API) adminContestRequests(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	where := "1=1"
	args := []any{}
	if status == "pending" || status == "approved" || status == "rejected" {
		where = "r.status = ?"
		args = append(args, status)
	}
	rows, err := a.db.Query(`SELECT r.id, r.contest_id, r.team_id, r.team_name, r.applicant_id, r.applicant_name,
		r.note, r.div, r.problem_count, r.status, r.reviewer_name, r.review_note, r.created_at, r.reviewed_at,
		COALESCE(c.title,''), COALESCE(c.rule,''), COALESCE(c.start_time,''), COALESCE(c.end_time,''),
		COALESCE(c.owner_team_id,0), COALESCE(c.rated,0), COALESCE(c.rated_at,'')
		FROM contest_requests r LEFT JOIN contests c ON c.id = r.contest_id
		WHERE `+where+` ORDER BY CASE r.status WHEN 'pending' THEN 0 ELSE 1 END, r.id DESC`, args...)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()

	out := make([]model.ContestRequest, 0, 8)
	for rows.Next() {
		var r model.ContestRequest
		var owner int64
		var rated int
		if rows.Scan(&r.ID, &r.ContestID, &r.TeamID, &r.TeamName, &r.ApplicantID, &r.ApplicantName,
			&r.Note, &r.Div, &r.ProblemCount, &r.Status, &r.ReviewerName, &r.ReviewNote, &r.CreatedAt, &r.ReviewedAt,
			&r.ContestTitle, &r.Rule, &r.StartTime, &r.EndTime, &owner, &rated, &r.RatedAt) != nil {
			continue
		}
		r.ContestOwnerTeam = owner
		r.ContestRated = rated == 1
		out = append(out, r)
	}
	a.ok(c, out)
}

// adminReviewContestRequest POST /admin/contest-requests/:id/review {approve, rated, div, note}
func (a *API) adminReviewContestRequest(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	var body struct {
		Approve bool   `json:"approve"`
		Rated   bool   `json:"rated"`
		Div     int    `json:"div"`
		Note    string `json:"note"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}

	var r model.ContestRequest
	err := a.db.QueryRow(`SELECT id, contest_id, team_id, team_name, applicant_id, applicant_name, note, div,
		problem_count, status FROM contest_requests WHERE id = ?`, id).
		Scan(&r.ID, &r.ContestID, &r.TeamID, &r.TeamName, &r.ApplicantID, &r.ApplicantName, &r.Note, &r.Div,
			&r.ProblemCount, &r.Status)
	if err != nil {
		a.fail(c, 404, "工单不存在")
		return
	}
	if r.Status != "pending" {
		a.fail(c, 400, "这条工单已经处理过了")
		return
	}

	now := store.Now()
	reviewer := ""
	if me != nil {
		reviewer = me.Nickname
	}

	if !body.Approve {
		if _, err := a.db.Exec(`UPDATE contest_requests SET status='rejected', reviewer_id=?, reviewer_name=?, review_note=?, reviewed_at=? WHERE id = ?`,
			idOf(me), reviewer, strings.TrimSpace(body.Note), now, id); err != nil {
			a.fail(c, 500, "操作失败")
			return
		}
		msg := "理由：" + strings.TrimSpace(body.Note)
		if strings.TrimSpace(body.Note) == "" {
			msg = "可以按反馈把比赛信息补全后再提交一次。"
		}
		a.createNotificationForce(r.ApplicantID, idOf(me), "system",
			"比赛审核未通过："+contestTitleOf(a, r.ContestID), msg, "/teams/"+itoa(r.TeamID))
		a.ok(c, gin.H{"status": "rejected"})
		return
	}

	// 通过：比赛必须还在、还没结算，且确实属于这个团队
	var owner int64
	var rated int
	var ratedAt string
	if err := a.db.QueryRow(`SELECT owner_team_id, rated, rated_at FROM contests WHERE id = ?`, r.ContestID).
		Scan(&owner, &rated, &ratedAt); err != nil {
		a.fail(c, 404, "比赛不存在")
		return
	}
	if owner != r.TeamID {
		a.fail(c, 400, "这场比赛已经转成公开赛了")
		return
	}
	if ratedAt != "" {
		a.fail(c, 400, "这场比赛已经结算过 rating，不能再改")
		return
	}

	div := normDiv(body.Div)
	if body.Div < 1 || body.Div > 4 {
		div = normDiv(r.Div)
	}
	wantRated := body.Rated

	tx, err := a.db.Begin()
	if err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	defer tx.Rollback()

	// 比赛转全站公开赛：owner_team_id 归零、记下主办团队、按管理员的判断设 rating 与难度
	if _, err := tx.Exec(`UPDATE contests SET owner_team_id = 0, host_team = ?, rated = ?, div = ? WHERE id = ?`,
		r.TeamName, boolToInt(wantRated), div, r.ContestID); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	// 赛题改成「赛时可见」：外人赛前看不到，报名后赛中能看，赛后对其他人隐藏
	if _, err := tx.Exec(`UPDATE problems SET visibility = 'contest'
		WHERE id IN (SELECT problem_id FROM contest_problems WHERE contest_id = ?)`, r.ContestID); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	if _, err := tx.Exec(`UPDATE contest_requests SET status='approved', reviewer_id=?, reviewer_name=?, review_note=?, reviewed_at=?, div=? WHERE id = ?`,
		idOf(me), reviewer, strings.TrimSpace(body.Note), now, div, id); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	if err := tx.Commit(); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}

	head := "✅ 比赛审核通过：" + contestTitleOf(a, r.ContestID)
	body2 := "「" + contestTitleOf(a, r.ContestID) + "」已转为公开赛（Div." + itoa(int64(div)) + "）"
	if wantRated {
		body2 += "，结束后按名次结算 rating。"
	} else {
		body2 += "，这场不计入 rating。"
	}
	a.createNotificationForce(r.ApplicantID, idOf(me), "system", head, body2, "/contests/"+itoa(r.ContestID))

	// 转成公开赛后给全站用户发一条「新比赛上线」，相当于赛前宣传
	var startAt string
	_ = a.db.QueryRow(`SELECT start_time FROM contests WHERE id = ?`, r.ContestID).Scan(&startAt)
	promo := "「" + contestTitleOf(a, r.ContestID) + "」Div." + itoa(int64(div))
	if wantRated {
		promo += " · Rated"
	}
	promo += "，"
	if t, err := time.Parse(time.RFC3339, startAt); err == nil {
		promo += t.Local().Format("1月2日 15:04") + " 开赛，"
	} else if len(startAt) >= 16 {
		promo += startAt[:16] + " 开赛，"
	}
	promo += "点进去就能报名。"
	if rows, err := a.db.Query(`SELECT id FROM users WHERE id <> ? AND role = 'user'`, r.ApplicantID); err == nil {
		ids := []int64{}
		for rows.Next() {
			var x int64
			if rows.Scan(&x) == nil {
				ids = append(ids, x)
			}
		}
		rows.Close()
		for _, uid := range ids {
			a.createNotification(uid, idOf(me), "system",
				"新比赛上线："+contestTitleOf(a, r.ContestID), promo, "/contests/"+itoa(r.ContestID))
		}
	}
	a.ok(c, gin.H{"status": "approved", "rated": wantRated, "div": div})
}

func idOf(u *model.User) int64 {
	if u == nil {
		return 0
	}
	return u.ID
}

func contestTitleOf(a *API, id int64) string {
	var t string
	_ = a.db.QueryRow(`SELECT title FROM contests WHERE id = ?`, id).Scan(&t)
	if t == "" {
		t = "比赛 #" + itoa(id)
	}
	return t
}

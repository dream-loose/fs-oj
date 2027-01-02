package api

import (
	"sort"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

func contestStatus(start, end string) string {
	now := time.Now().UTC()
	st, err1 := time.Parse(time.RFC3339, start)
	et, err2 := time.Parse(time.RFC3339, end)
	if err1 != nil || err2 != nil {
		return "upcoming"
	}
	if now.Before(st) {
		return "upcoming"
	}
	if now.After(et) {
		return "ended"
	}
	return "running"
}

func (a *API) loadContest(id int64) (*model.Contest, error) {
	row := a.db.QueryRow(`SELECT c.id, c.title, c.description, c.rule, c.start_time, c.end_time, c.freeze_minutes,
			c.owner_team_id, c.rated, c.rated_at, c.div, c.host_team,
			COALESCE((SELECT name FROM teams t WHERE t.id = c.owner_team_id), ''),
			(SELECT COUNT(*) FROM contest_participants cp WHERE cp.contest_id = c.id),
			(SELECT COUNT(*) FROM contest_problems cp WHERE cp.contest_id = c.id)
		FROM contests c WHERE c.id = ?`, id)
	c := &model.Contest{}
	var rated int
	if err := row.Scan(&c.ID, &c.Title, &c.Description, &c.Rule, &c.StartTime, &c.EndTime, &c.FreezeMinutes, &c.OwnerTeamID, &rated, &c.RatedAt, &c.Div, &c.HostTeam,
		&c.OwnerTeamName, &c.ParticipantCount, &c.ProblemCount); err != nil {
		return nil, err
	}
	c.Rated = rated == 1
	c.Status = contestStatus(c.StartTime, c.EndTime)
	return c, nil
}

func (a *API) contestList(c *gin.Context) {
	u := a.currentUser(c)
	// 团队赛不对外公开：全站比赛谁都看得见，团队赛只给本团队成员看。
	// 管理员也不例外（团队赛从团队页进，后台有单独的比赛管理）。
	cond := "COALESCE(c.owner_team_id, 0) = 0"
	var cargs []any
	if u != nil {
		if ids := a.myTeamIDs(u.ID); len(ids) > 0 {
			cargs = make([]any, len(ids))
			for i, id := range ids {
				cargs[i] = id
			}
			cond = "(COALESCE(c.owner_team_id, 0) = 0 OR c.owner_team_id IN (" + placeholders(len(ids)) + "))"
		}
	}
	// 报名数、题数、我是否报名一次性查出来，不再每场比赛补 3 条查询
	myID := int64(0)
	if u != nil {
		myID = u.ID
	}
	rows, err := a.db.Query(`SELECT c.id, c.title, c.description, c.rule, c.start_time, c.end_time, c.freeze_minutes,
			c.owner_team_id, c.rated, c.rated_at, c.div, c.host_team,
			(SELECT COUNT(*) FROM contest_participants cp WHERE cp.contest_id = c.id),
			(SELECT COUNT(*) FROM contest_problems cp WHERE cp.contest_id = c.id),
			EXISTS (SELECT 1 FROM contest_participants cp WHERE cp.contest_id = c.id AND cp.user_id = ?)
		FROM contests c
		WHERE `+cond+` ORDER BY c.start_time DESC`, append([]any{myID}, cargs...)...)
	if err != nil {
		a.fail(c, 500, "查询比赛失败")
		return
	}
	list := make([]model.Contest, 0, 8)
	for rows.Next() {
		ct := model.Contest{}
		var rated, registered int
		if err := rows.Scan(&ct.ID, &ct.Title, &ct.Description, &ct.Rule, &ct.StartTime, &ct.EndTime, &ct.FreezeMinutes, &ct.OwnerTeamID, &rated, &ct.RatedAt, &ct.Div, &ct.HostTeam,
			&ct.ParticipantCount, &ct.ProblemCount, &registered); err != nil {
			continue
		}
		ct.Rated = rated == 1
		ct.Registered = registered == 1
		ct.Status = contestStatus(ct.StartTime, ct.EndTime)
		list = append(list, ct)
	}
	rows.Close()
	a.ok(c, list)
}

func (a *API) contestProblemsOf(id int64) ([]model.ContestProblem, error) {
	rows, err := a.db.Query(`SELECT cp.problem_id, p.display_id, cp.alias, p.title, cp.score,
			(SELECT COUNT(DISTINCT s.user_id) FROM submissions s
			  WHERE s.contest_id = cp.contest_id AND s.problem_id = cp.problem_id AND s.verdict = 'AC')
		FROM contest_problems cp JOIN problems p ON p.id = cp.problem_id
		WHERE cp.contest_id = ? ORDER BY cp.sort_order, cp.problem_id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.ContestProblem, 0, 8)
	for rows.Next() {
		var cp model.ContestProblem
		if err := rows.Scan(&cp.ProblemID, &cp.DisplayID, &cp.Alias, &cp.Title, &cp.Score, &cp.AcceptedCount); err == nil {
			list = append(list, cp)
		}
	}
	return list, nil
}

// canSeeContest 团队私有比赛只有成员能进
func (a *API) canSeeContest(ct *model.Contest, u *model.User) bool {
	if ct == nil {
		return false
	}
	if ct.OwnerTeamID == 0 {
		return true
	}
	return a.teamAccess(ct.OwnerTeamID, u) != ""
}

func (a *API) contestDetail(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))
	ct, err := a.loadContest(id)
	if err != nil || !a.canSeeContest(ct, u) {
		a.fail(c, 404, "比赛不存在")
		return
	}
	if u != nil {
		var n int
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_participants WHERE contest_id = ? AND user_id = ?`, id, u.ID).Scan(&n)
		ct.Registered = n > 0
	}
	if ct.Status != "upcoming" || (u != nil && u.Role == "admin") {
		cps, _ := a.contestProblemsOf(id)
		ct.Problems = cps
	}
	// 结束后有人打开比赛页：顺手把 rating 结掉（惰性结算，不用定时器）
	a.maybeSettle(c, ct)
	a.ok(c, ct)
}

func (a *API) contestProblems(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))
	ct, err := a.loadContest(id)
	if err != nil || !a.canSeeContest(ct, u) {
		a.fail(c, 404, "比赛不存在")
		return
	}
	if ct.Status == "upcoming" && (u == nil || u.Role != "admin") {
		a.ok(c, []model.ContestProblem{})
		return
	}
	cps, _ := a.contestProblemsOf(id)
	a.ok(c, cps)
}

func (a *API) contestRegister(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))
	ct, cerr := a.loadContest(id)
	if cerr != nil || !a.canSeeContest(ct, u) {
		a.fail(c, 404, "比赛不存在")
		return
	}
	_, err := a.db.Exec(`INSERT OR IGNORE INTO contest_participants(contest_id, user_id, registered_at) VALUES(?,?,?)`,
		id, u.ID, store.Now())
	if err != nil {
		a.fail(c, 500, "报名失败")
		return
	}
	a.ok(c, gin.H{"registered": true})
}

type subLite struct {
	userID    int64
	problemID int64
	verdict   string
	score     int
	createdAt time.Time
}

// contestScoreboard 榜单：ACM 看通过题数+罚时，OI 看总分；封榜期间他人新增提交显示 FROZEN
// buildScoreboard 按赛制算出榜单（封榜、罚时、逐题格子都在这里），
// 页面接口和 SSE 推送共用它。
func (a *API) buildScoreboard(c *gin.Context, id int64, ct *model.Contest) (model.Scoreboard, error) {
	u := a.currentUser(c)
	cps, _ := a.contestProblemsOf(id)

	start, _ := time.Parse(time.RFC3339, ct.StartTime)
	end, _ := time.Parse(time.RFC3339, ct.EndTime)
	freezeAt := end.Add(-time.Duration(ct.FreezeMinutes) * time.Minute)
	now := time.Now().UTC()
	frozen := ct.Status == "running" && now.After(freezeAt) && now.Before(end)

	// 参赛者 = 报名的人 ∪ 在比赛内提交过的人
	participantIDs := []int64{}
	seen := map[int64]bool{}
	for _, q := range []string{
		`SELECT user_id FROM contest_participants WHERE contest_id = ?`,
		`SELECT DISTINCT user_id FROM submissions WHERE contest_id = ?`,
	} {
		rows, err := a.db.Query(q, id)
		if err != nil {
			continue
		}
		for rows.Next() {
			var uid int64
			if err := rows.Scan(&uid); err == nil && !seen[uid] {
				seen[uid] = true
				participantIDs = append(participantIDs, uid)
			}
		}
		rows.Close()
	}
	if len(participantIDs) == 0 {
		freeze := ""
		if frozen {
			freeze = store.FmtTime(freezeAt)
		}
		var fp *string
		if freeze != "" {
			fp = &freeze
		}
		return model.Scoreboard{Rule: ct.Rule, Frozen: frozen, FreezeAt: fp, Rows: []model.ScoreboardRow{}, Total: 0}, nil
	}

	subs := []subLite{}
	srows, err := a.db.Query(`SELECT user_id, problem_id, verdict, score, created_at FROM submissions
		WHERE contest_id = ? AND status = 'finished' ORDER BY created_at ASC`, id)
	if err == nil {
		for srows.Next() {
			var s subLite
			var ts string
			if err := srows.Scan(&s.userID, &s.problemID, &s.verdict, &s.score, &ts); err == nil {
				s.createdAt, _ = time.Parse(time.RFC3339, ts)
				subs = append(subs, s)
			}
		}
		srows.Close()
	}

	byUser := map[int64]map[int64][]subLite{}
	for _, s := range subs {
		if byUser[s.userID] == nil {
			byUser[s.userID] = map[int64][]subLite{}
		}
		byUser[s.userID][s.problemID] = append(byUser[s.userID][s.problemID], s)
	}

	// 参赛者信息一次查全，避免每个参赛者单独查一次 users
	type userInfo struct {
		username, nickname, role string
		cheat                    int
	}
	users := make(map[int64]userInfo, len(participantIDs))
	if len(participantIDs) > 0 {
		uargs := make([]any, 0, len(participantIDs))
		for _, uid := range participantIDs {
			uargs = append(uargs, uid)
		}
		if urows, err := a.db.Query(`SELECT id, username, nickname, role, COALESCE(cheat_mark,0) FROM users
			WHERE id IN (`+placeholders(len(participantIDs))+`)`, uargs...); err == nil {
			for urows.Next() {
				var uid int64
				var ui userInfo
				if urows.Scan(&uid, &ui.username, &ui.nickname, &ui.role, &ui.cheat) == nil {
					users[uid] = ui
				}
			}
			urows.Close()
		}
	}

	rows := make([]model.ScoreboardRow, 0, len(participantIDs))
	for _, uid := range participantIDs {
		ui, ok := users[uid]
		if !ok {
			continue
		}
		row := model.ScoreboardRow{UserID: uid, Username: ui.username, Nickname: ui.nickname, Role: ui.role, CheatMark: ui.cheat == 1,
			Cells: make([]model.ScoreboardCell, 0, len(cps))}

		for _, cp := range cps {
			cell := model.ScoreboardCell{Alias: cp.Alias, Verdict: "NONE"}
			wrong := 0
			visibleAC := false
			totalAC := false
			firstACAt := time.Time{}
			bestVisible := 0
			hiddenAfterFreeze := false

			for _, s := range byUser[uid][cp.ProblemID] {
				hidden := frozen && (u == nil || u.ID != uid) && s.createdAt.After(freezeAt)
				if hidden {
					hiddenAfterFreeze = true
					if s.verdict == "AC" {
						totalAC = true
					}
					continue
				}
				if s.verdict == "AC" {
					if !visibleAC {
						visibleAC = true
						totalAC = true
						firstACAt = s.createdAt
					}
				} else if !visibleAC {
					wrong++
				}
				if s.score > bestVisible {
					bestVisible = s.score
				}
			}

			if ct.Rule == "ACM" {
				switch {
				case visibleAC:
					cell.Verdict = "AC"
					cell.Attempts = wrong
					cell.Score = cp.Score
					cell.TimeMinutes = minutesBetween(start, firstACAt)
					row.Solved++
					row.Penalty += cell.TimeMinutes + wrong*20
					row.Score += cp.Score
				case totalAC && frozen:
					cell.Verdict = "FROZEN"
					cell.Attempts = wrong
				case wrong > 0:
					cell.Verdict = "FAIL"
					cell.Attempts = wrong
				}
			} else {
				switch {
				case visibleAC:
					cell.Verdict = "AC"
					cell.Attempts = wrong
					cell.Score = cp.Score
					cell.TimeMinutes = minutesBetween(start, firstACAt)
					row.Score += cp.Score
					row.Solved++
					row.Penalty += cell.TimeMinutes
				case bestVisible > 0:
					cell.Verdict = "FAIL"
					cell.Attempts = wrong + 1
					cell.Score = bestVisible
					row.Score += bestVisible
				case hiddenAfterFreeze && frozen:
					cell.Verdict = "FROZEN"
					cell.Attempts = wrong
				case wrong > 0:
					cell.Verdict = "FAIL"
					cell.Attempts = wrong
				}
			}
			row.Cells = append(row.Cells, cell)
		}
		rows = append(rows, row)
	}

	if ct.Rule == "ACM" {
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Solved != rows[j].Solved {
				return rows[i].Solved > rows[j].Solved
			}
			return rows[i].Penalty < rows[j].Penalty
		})
	} else {
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Score != rows[j].Score {
				return rows[i].Score > rows[j].Score
			}
			return rows[i].Penalty < rows[j].Penalty
		})
	}
	for i := range rows {
		rows[i].Rank = i + 1
	}

	var freezePtr *string
	if frozen {
		v := store.FmtTime(freezeAt)
		freezePtr = &v
	}
	return model.Scoreboard{Rule: ct.Rule, Frozen: frozen, FreezeAt: freezePtr, Rows: rows, Total: len(rows)}, nil
}

// contestScoreboard GET /contests/:id/scoreboard
func (a *API) contestScoreboard(c *gin.Context) {
	id := atoi64(c.Param("id"))
	ct, err := a.loadContest(id)
	if err != nil || !a.canSeeContest(ct, a.currentUser(c)) {
		a.fail(c, 404, "比赛不存在")
		return
	}
	if ct.Status == "upcoming" {
		if u := a.currentUser(c); u == nil || u.Role != "admin" {
			a.fail(c, 400, "比赛还没开始，榜单要等开赛后才有")
			return
		}
	}
	board, err := a.buildScoreboard(c, id, ct)
	if err != nil {
		a.fail(c, 500, "榜单计算失败")
		return
	}
	// 榜单一出来，如果这场比赛该结算 rating，就地结算
	if ct.Status == "ended" && ct.Rated && ct.RatedAt == "" {
		_ = a.settleContest(ct, board.Rows)
	}
	a.ok(c, board)
}

func minutesBetween(from, to time.Time) int {
	if to.IsZero() || to.Before(from) {
		return 0
	}
	return int(to.Sub(from).Minutes())
}

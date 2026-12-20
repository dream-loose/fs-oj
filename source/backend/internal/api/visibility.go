package api

import (
	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

/* ======================= 题目三态可见性 =======================
   public  公开     ：谁都能看，出现在题库
   private 私有     ：只有归属者能看（个人 owner_user_id / 团队成员）
   contest 赛时     ：平时谁都看不到；只有包含它的比赛正在进行，且自己报了名才可见
   归属：owner_team_id > 0 → 团队题库；owner_user_id > 0 → 个人题库；都为 0 → 公共题库
============================================================= */

// visibleProblemCond 返回 SQL 可见性条件（alias 一般是 "p"），配套参数按顺序 append。
func (a *API) visibleProblemCond(alias string, u *model.User) (string, []any) {
	if u != nil && u.Role == "admin" {
		return "1=1", nil
	}
	now := store.Now()
	pub := alias + ".visibility = 'public'"

	if u == nil {
		// 未登录：公开题直接给；赛时题只有"比赛进行中"这件事对游客也没意义
		return "(" + pub + ")", nil
	}

	mine := alias + ".owner_user_id = ?"
	teamPart := ""
	var teamArgs []any
	if ids := a.myTeamIDs(u.ID); len(ids) > 0 {
		teamArgs = make([]any, len(ids))
		for i, id := range ids {
			teamArgs[i] = id
		}
		teamPart = " OR " + alias + ".owner_team_id IN (" + placeholders(len(ids)) + ")"
	}

	// private：本人 or 我所在团队
	privateCond := "(" + alias + ".visibility = 'private' AND (" + mine + teamPart + "))"
	args := append([]any{u.ID}, teamArgs...)

	// contest：本人/团队能提前看；别人要"比赛进行中 + 已报名"
	contestCond := "(" + alias + ".visibility = 'contest' AND (" +
		mine + teamPart +
		" OR EXISTS (SELECT 1 FROM contest_problems cp JOIN contests c ON c.id = cp.contest_id" +
		" JOIN contest_participants pp ON pp.contest_id = c.id AND pp.user_id = ?" +
		" WHERE cp.problem_id = " + alias + ".id AND c.start_time <= ? AND c.end_time >= ?)))"
	args = append(args, u.ID)
	args = append(args, teamArgs...)
	args = append(args, u.ID, now, now)

	return "(" + pub + " OR " + privateCond + " OR " + contestCond + ")", args
}

// canSeeProblem 单题判定，语义与 visibleProblemCond 完全一致。
func (a *API) canSeeProblem(p *model.Problem, u *model.User) bool {
	if u != nil && u.Role == "admin" {
		return true
	}
	switch p.Visibility {
	case "", "public":
		return true
	case "private":
		if u == nil {
			return false
		}
		if p.OwnerUserID != 0 {
			return p.OwnerUserID == u.ID
		}
		if p.OwnerTeamID != 0 {
			return a.teamAccess(p.OwnerTeamID, u) != ""
		}
		return false
	case "contest":
		if u == nil {
			return false
		}
		if p.OwnerUserID != 0 && p.OwnerUserID == u.ID {
			return true
		}
		if p.OwnerTeamID != 0 && a.teamAccess(p.OwnerTeamID, u) != "" {
			return true
		}
		// 只有"正在进行 + 我报了名"才放行
		now := store.Now()
		var n int
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_problems cp
			JOIN contests c ON c.id = cp.contest_id
			JOIN contest_participants pp ON pp.contest_id = c.id AND pp.user_id = ?
			WHERE cp.problem_id = ? AND c.start_time <= ? AND c.end_time >= ?`,
			u.ID, p.ID, now, now).Scan(&n)
		return n > 0
	}
	return false
}

// canManageProblem 能否改题/传测试点：系统管理员、个人题库的本人、团队题的团队管理员。
func (a *API) canManageProblem(p *model.Problem, u *model.User) bool {
	if u == nil {
		return false
	}
	if u.Role == "admin" {
		return true
	}
	if p.OwnerUserID != 0 {
		return p.OwnerUserID == u.ID
	}
	if p.OwnerTeamID != 0 {
		role := a.teamAccess(p.OwnerTeamID, u)
		return role == "owner" || role == "admin"
	}
	return false
}

// contestPickable 比赛能不能用这道题：只能来自"个人题库"或"团队题库"，且不是公开题。
// teamID > 0 表示团队比赛，只认该团队的题。
func (a *API) contestPickable(problemID int64, u *model.User, teamID int64) (ok bool, reason string) {
	var vis string
	var ownerUser, ownerTeam int64
	if err := a.db.QueryRow(`SELECT visibility, owner_user_id, owner_team_id FROM problems WHERE id = ?`, problemID).
		Scan(&vis, &ownerUser, &ownerTeam); err != nil {
		return false, "题目不存在"
	}
	if vis == "" {
		vis = "public"
	}
	if vis == "public" {
		return false, "公共题不能直接拿来出比赛，先复制到你的题库"
	}
	if teamID > 0 {
		if ownerTeam != teamID {
			return false, "这道题不属于本团队题库"
		}
		return true, ""
	}
	// 系统管理员办全站比赛：任何"非公开"的题都能用（站长自己的题可能挂在别的账号下）
	if u != nil && u.Role == "admin" {
		return true, ""
	}
	if ownerUser != 0 && u != nil && ownerUser == u.ID {
		return true, ""
	}
	if ownerTeam != 0 && u != nil && a.teamAccess(ownerTeam, u) != "" {
		return true, ""
	}
	return false, "这道题不在你的题库里"
}

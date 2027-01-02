package api

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 团队：建团队 → 邀请码拉人 → 按团队布置题单 → 看成员完成矩阵

type teamBrief struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Intro           string `json:"intro"`
	OwnerID         int64  `json:"ownerId"`
	OwnerName       string `json:"ownerName"`
	InviteCode      string `json:"inviteCode,omitempty"`
	IsPublic        bool   `json:"isPublic"`
	MemberCount     int    `json:"memberCount"`
	AssignmentCount int    `json:"assignmentCount"`
	MyRole          string `json:"myRole"`
	CreatedAt       string `json:"createdAt"`
}

type teamMember struct {
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	AvatarURL   string `json:"avatarUrl"`
	Role        string `json:"role"`
	SolvedCount int    `json:"solvedCount"`
	SubmitCount int    `json:"submitCount"`
	JoinedAt    string `json:"joinedAt"`
}

type teamAssignment struct {
	ID           int64  `json:"id"`
	TeamID       int64  `json:"teamId"`
	TrainingID   int64  `json:"trainingListId"`
	TrainingSlug string `json:"trainingSlug"`
	Title        string `json:"title"`
	ProblemCount int    `json:"problemCount"`
	DueAt        string `json:"dueAt"`
	CreatedAt    string `json:"createdAt"`
	Finished     int    `json:"finished"` // 已全过的成员数
}

const inviteAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func newInviteCode() string {
	b := make([]byte, 8)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(inviteAlphabet))))
		if err != nil {
			b[i] = inviteAlphabet[0]
			continue
		}
		b[i] = inviteAlphabet[n.Int64()]
	}
	return string(b)
}

// roleInTeam 返回 owner/admin/member/""（不是成员）
func (a *API) roleInTeam(teamID, userID int64) string {
	if userID == 0 {
		return ""
	}
	var role string
	err := a.db.QueryRow(`SELECT role FROM team_members WHERE team_id = ? AND user_id = ?`, teamID, userID).Scan(&role)
	if err != nil {
		// 老数据可能没有 owner 成员行，兜底看 teams.owner_id
		var owner int64
		if e2 := a.db.QueryRow(`SELECT owner_id FROM teams WHERE id = ?`, teamID).Scan(&owner); e2 == nil && owner == userID {
			return "owner"
		}
		return ""
	}
	return role
}

func canManage(role string) bool { return role == "owner" || role == "admin" }

func (a *API) teamByID(id int64) (*teamBrief, error) {
	var t teamBrief
	var pub int
	err := a.db.QueryRow(`
		SELECT t.id, t.name, t.intro, t.owner_id, COALESCE(u.nickname, u.username, ''), t.invite_code, t.is_public, t.created_at,
		       (SELECT COUNT(*) FROM team_members m WHERE m.team_id = t.id),
		       (SELECT COUNT(*) FROM team_assignments ta WHERE ta.team_id = t.id)
		FROM teams t LEFT JOIN users u ON u.id = t.owner_id WHERE t.id = ?`, id).
		Scan(&t.ID, &t.Name, &t.Intro, &t.OwnerID, &t.OwnerName, &t.InviteCode, &pub, &t.CreatedAt, &t.MemberCount, &t.AssignmentCount)
	if err != nil {
		return nil, err
	}
	t.IsPublic = pub == 1
	return &t, nil
}

func (a *API) teamMembersOf(teamID int64) ([]teamMember, error) {
	rows, err := a.db.Query(`
		SELECT m.user_id, u.username, u.nickname, COALESCE(u.avatar_url, ''), m.role, m.joined_at,
		       (SELECT COUNT(*) FROM user_problem_status s WHERE s.user_id = m.user_id AND s.status = 'solved')
		FROM team_members m JOIN users u ON u.id = m.user_id
		WHERE m.team_id = ?
		ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, m.joined_at`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]teamMember, 0, 8)
	for rows.Next() {
		var m teamMember
		if err := rows.Scan(&m.UserID, &m.Username, &m.Nickname, &m.AvatarURL, &m.Role, &m.JoinedAt, &m.SolvedCount); err == nil {
			out = append(out, m)
		}
	}
	return out, nil
}

func (a *API) teamAssignmentsOf(teamID int64) ([]teamAssignment, error) {
	rows, err := a.db.Query(`
		SELECT ta.id, ta.team_id, ta.training_list_id, COALESCE(tl.slug, ''), ta.title, ta.due_at, ta.created_at,
		       (SELECT COUNT(*) FROM training_items ti WHERE ti.list_id = ta.training_list_id)
		FROM team_assignments ta LEFT JOIN training_lists tl ON tl.id = ta.training_list_id
		WHERE ta.team_id = ? ORDER BY ta.id DESC`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]teamAssignment, 0, 8)
	for rows.Next() {
		var x teamAssignment
		var due sql.NullString
		if err := rows.Scan(&x.ID, &x.TeamID, &x.TrainingID, &x.TrainingSlug, &x.Title, &due, &x.CreatedAt, &x.ProblemCount); err == nil {
			x.DueAt = due.String
			out = append(out, x)
		}
	}
	// 每份作业算「全部题目都过了」的成员数
	for i := range out {
		var finished int
		_ = a.db.QueryRow(`
			SELECT COUNT(*) FROM (
				SELECT m.user_id
				FROM team_members m
				WHERE m.team_id = ?
				  AND (SELECT COUNT(*) FROM training_items ti
				        JOIN user_problem_status s ON s.problem_id = ti.problem_id AND s.user_id = m.user_id AND s.status = 'solved'
				       WHERE ti.list_id = ?) >= (SELECT COUNT(*) FROM training_items ti2 WHERE ti2.list_id = ?)
			)`, out[i].TeamID, out[i].TrainingID, out[i].TrainingID).Scan(&finished)
		out[i].Finished = finished
	}
	return out, nil
}

/* ------------------------------ 团队列表 ------------------------------ */

func (a *API) teamList(c *gin.Context) {
	me := a.currentUser(c)
	rows, err := a.db.Query(`
		SELECT t.id FROM teams t JOIN team_members m ON m.team_id = t.id AND m.user_id = ?
		ORDER BY t.id DESC`, me.ID)
	if err != nil {
		a.fail(c, 500, "查询团队失败")
		return
	}
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()

	out := make([]teamBrief, 0, len(ids))
	for _, id := range ids {
		t, err := a.teamByID(id)
		if err != nil {
			continue
		}
		t.MyRole = a.roleInTeam(id, me.ID)
		if !canManage(t.MyRole) {
			t.InviteCode = ""
		}
		out = append(out, *t)
	}
	a.ok(c, out)
}

type teamReq struct {
	Name     string `json:"name"`
	Intro    string `json:"intro"`
	IsPublic *bool  `json:"isPublic"`
}

func (a *API) teamCreate(c *gin.Context) {
	me := a.currentUser(c)
	var req teamReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		a.fail(c, 400, "团队名不能为空")
		return
	}
	if len([]rune(name)) > 30 {
		a.fail(c, 400, "团队名最多 30 个字")
		return
	}
	pub := 1
	if req.IsPublic != nil && !*req.IsPublic {
		pub = 0
	}
	var code string
	for i := 0; i < 8; i++ {
		code = newInviteCode()
		var n int
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM teams WHERE invite_code = ?`, code).Scan(&n)
		if n == 0 {
			break
		}
	}
	res, err := a.db.Exec(`INSERT INTO teams(name, intro, owner_id, invite_code, is_public, created_at) VALUES(?,?,?,?,?,?)`,
		name, strings.TrimSpace(req.Intro), me.ID, code, pub, nowString())
	if err != nil {
		a.fail(c, 500, "创建团队失败")
		return
	}
	id, _ := res.LastInsertId()
	if _, err := a.db.Exec(`INSERT INTO team_members(team_id, user_id, role, joined_at) VALUES(?,?,?,?)`,
		id, me.ID, "owner", nowString()); err != nil {
		a.fail(c, 500, "创建团队失败")
		return
	}
	t, _ := a.teamByID(id)
	t.MyRole = "owner"
	a.ok(c, t)
}

func (a *API) teamJoin(c *gin.Context) {
	me := a.currentUser(c)
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		a.fail(c, 400, "请输入邀请码")
		return
	}
	var id int64
	if err := a.db.QueryRow(`SELECT id FROM teams WHERE invite_code = ?`, code).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.fail(c, 404, "邀请码不存在，确认一下有没有输错")
			return
		}
		a.fail(c, 500, "加入失败")
		return
	}
	if a.roleInTeam(id, me.ID) != "" {
		t, _ := a.teamByID(id)
		t.MyRole = a.roleInTeam(id, me.ID)
		a.ok(c, t)
		return
	}
	if _, err := a.db.Exec(`INSERT INTO team_members(team_id, user_id, role, joined_at) VALUES(?,?, 'member', ?)`,
		id, me.ID, nowString()); err != nil {
		a.fail(c, 500, "加入失败")
		return
	}
	t, _ := a.teamByID(id)
	t.MyRole = "member"
	a.ok(c, t)
}

func (a *API) teamDetail(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	t, err := a.teamByID(id)
	if err != nil {
		a.fail(c, 404, "团队不存在")
		return
	}
	role := a.roleInTeam(id, me.ID)
	if role == "" && !t.IsPublic {
		a.fail(c, 404, "团队不存在")
		return
	}
	t.MyRole = role
	if !canManage(role) {
		t.InviteCode = ""
	}
	members, _ := a.teamMembersOf(id)
	assigns, _ := a.teamAssignmentsOf(id)
	a.ok(c, gin.H{"team": t, "members": members, "assignments": assigns})
}

func (a *API) teamUpdate(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	if role := a.roleInTeam(id, me.ID); !canManage(role) {
		a.fail(c, 403, "只有团长或管理员能改团队信息")
		return
	}
	var req teamReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		a.fail(c, 400, "团队名不能为空")
		return
	}
	sets := []string{"name = ?", "intro = ?"}
	args := []any{name, strings.TrimSpace(req.Intro)}
	if req.IsPublic != nil {
		pub := 0
		if *req.IsPublic {
			pub = 1
		}
		sets = append(sets, "is_public = ?")
		args = append(args, pub)
	}
	args = append(args, id)
	if _, err := a.db.Exec(`UPDATE teams SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	t, _ := a.teamByID(id)
	t.MyRole = a.roleInTeam(id, me.ID)
	a.ok(c, t)
}

func (a *API) teamDelete(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	if a.roleInTeam(id, me.ID) != "owner" {
		a.fail(c, 403, "只有团长能解散团队")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM teams WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "解散失败")
		return
	}
	a.ok(c, true)
}

func (a *API) teamLeave(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	role := a.roleInTeam(id, me.ID)
	if role == "" {
		a.fail(c, 404, "你不在这个团队里")
		return
	}
	if role == "owner" {
		a.fail(c, 400, "团长不能直接退出，先解散团队或把团长转给别人")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM team_members WHERE team_id = ? AND user_id = ?`, id, me.ID); err != nil {
		a.fail(c, 500, "退出失败")
		return
	}
	a.ok(c, true)
}

func (a *API) teamRemoveMember(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	uid := atoi64(c.Param("uid"))
	myRole := a.roleInTeam(id, me.ID)
	if !canManage(myRole) {
		a.fail(c, 403, "没有权限")
		return
	}
	target := a.roleInTeam(id, uid)
	if target == "" {
		a.fail(c, 404, "该用户不在团队里")
		return
	}
	if target == "owner" {
		a.fail(c, 400, "不能移出团长")
		return
	}
	if target == "admin" && myRole != "owner" {
		a.fail(c, 403, "只有团长能移出管理员")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM team_members WHERE team_id = ? AND user_id = ?`, id, uid); err != nil {
		a.fail(c, 500, "移出失败")
		return
	}
	a.ok(c, true)
}

func (a *API) teamSetMemberRole(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	uid := atoi64(c.Param("uid"))
	if a.roleInTeam(id, me.ID) != "owner" {
		a.fail(c, 403, "只有团长能改成员角色")
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	if req.Role != "admin" && req.Role != "member" {
		a.fail(c, 400, "角色只能是 admin 或 member")
		return
	}
	if a.roleInTeam(id, uid) == "owner" {
		a.fail(c, 400, "不能改团长的角色")
		return
	}
	if a.roleInTeam(id, uid) == "" {
		a.fail(c, 404, "该用户不在团队里")
		return
	}
	if _, err := a.db.Exec(`UPDATE team_members SET role = ? WHERE team_id = ? AND user_id = ?`, req.Role, id, uid); err != nil {
		a.fail(c, 500, "修改失败")
		return
	}
	a.ok(c, true)
}

/* ------------------------------ 团队作业 ------------------------------ */

func (a *API) teamAssign(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	if !canManage(a.roleInTeam(id, me.ID)) {
		a.fail(c, 403, "只有团长或管理员能布置作业")
		return
	}
	var req struct {
		TrainingListID int64   `json:"trainingListId"`
		ProblemIDs     []int64 `json:"problemIds"`
		Title          string  `json:"title"`
		DueAt          string  `json:"dueAt"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	title := strings.TrimSpace(req.Title)
	listID := req.TrainingListID

	if listID == 0 {
		// 自选题目：现建一个团队私有的隐藏题单装这些题（kind='assignment'，不出现在题单列表里）
		if len(req.ProblemIDs) == 0 {
			a.fail(c, 400, "请选题单，或至少挑一道题")
			return
		}
		if title == "" {
			title = "自选作业"
		}
		// 只能放公共题或本团队的题
		for _, pid := range req.ProblemIDs {
			var owner int64
			if err := a.db.QueryRow(`SELECT owner_team_id FROM problems WHERE id = ?`, pid).Scan(&owner); err != nil {
				a.fail(c, 400, "有题目不存在")
				return
			}
			if owner != 0 && owner != id {
				a.fail(c, 400, "不能把别的团队的私有题放进作业")
				return
			}
		}
		res, err := a.db.Exec(`INSERT INTO training_lists(slug, title, intro, accent, sort, is_public, owner_team_id, kind, created_at)
			VALUES(?,?,?,?,0,0,?, 'assignment', ?)`,
			a.uniqueTrainingSlug(fmt.Sprintf("t%d-a%d", id, time.Now().UnixNano()%1000000)), title, "", "#0f8a58", id, nowString())
		if err != nil {
			a.fail(c, 500, "创建作业失败："+err.Error())
			return
		}
		listID, _ = res.LastInsertId()
		for i, pid := range req.ProblemIDs {
			if _, err := a.db.Exec(`INSERT INTO training_items(list_id, problem_id, idx, note) VALUES(?,?,?, '')`, listID, pid, i); err != nil {
				a.fail(c, 500, "写入作业题目失败")
				return
			}
		}
	} else {
		t, err := a.loadTraining(listID)
		if err != nil {
			a.fail(c, 404, "题单不存在")
			return
		}
		// 只能布置公共题单或本团队题单
		var owner int64
		_ = a.db.QueryRow(`SELECT owner_team_id FROM training_lists WHERE id = ?`, listID).Scan(&owner)
		if owner != 0 && owner != id {
			a.fail(c, 400, "这个题单属于别的团队")
			return
		}
		if title == "" {
			title = t.Title
		}
	}

	var due any
	if strings.TrimSpace(req.DueAt) != "" {
		due = strings.TrimSpace(req.DueAt)
	}
	if _, err := a.db.Exec(`INSERT INTO team_assignments(team_id, training_list_id, title, due_at, created_by, created_at)
		VALUES(?,?,?,?,?,?)`, id, listID, title, due, me.ID, nowString()); err != nil {
		a.fail(c, 500, "布置失败")
		return
	}
	assigns, _ := a.teamAssignmentsOf(id)
	a.ok(c, assigns)
}

func (a *API) teamDeleteAssign(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	if !canManage(a.roleInTeam(id, me.ID)) {
		a.fail(c, 403, "没有权限")
		return
	}
	aid := atoi64(c.Param("aid"))
	if _, err := a.db.Exec(`DELETE FROM team_assignments WHERE id = ? AND team_id = ?`, aid, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, true)
}

// teamAssignmentDetail 完成矩阵：行=成员，列=题单里的题
func (a *API) teamAssignmentDetail(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	aid := atoi64(c.Param("aid"))
	if a.roleInTeam(id, me.ID) == "" {
		a.fail(c, 403, "你不在这个团队里")
		return
	}
	var trainingID int64
	var title, due, createdAt string
	var dueNull sql.NullString
	err := a.db.QueryRow(`SELECT training_list_id, title, due_at, created_at FROM team_assignments WHERE id = ? AND team_id = ?`, aid, id).
		Scan(&trainingID, &title, &dueNull, &createdAt)
	if err != nil {
		a.fail(c, 404, "作业不存在")
		return
	}
	due = dueNull.String

	items, err := a.trainingItemsOf(trainingID, 0)
	if err != nil {
		a.fail(c, 500, "读取题目失败")
		return
	}
	members, _ := a.teamMembersOf(id)

	type cell struct {
		Status string `json:"status"` // solved|attempted|none
	}
	// 整个完成矩阵一次查出来，避免按「成员数 × 题数」逐个查库
	statusByUser := map[int64]map[int64]string{}
	if len(members) > 0 && len(items) > 0 {
		srows, err := a.db.Query(`SELECT s.user_id, s.problem_id, s.status
			FROM user_problem_status s
			JOIN training_items ti ON ti.problem_id = s.problem_id AND ti.list_id = ?
			WHERE s.user_id IN (SELECT user_id FROM team_members WHERE team_id = ?)`, trainingID, id)
		if err == nil {
			for srows.Next() {
				var uid, pid int64
				var st string
				if srows.Scan(&uid, &pid, &st) == nil {
					if statusByUser[uid] == nil {
						statusByUser[uid] = map[int64]string{}
					}
					statusByUser[uid][pid] = st
				}
			}
			srows.Close()
		}
	}
	rowsOut := make([]gin.H, 0, len(members))
	for _, m := range members {
		cells := make([]cell, 0, len(items))
		solved := 0
		for _, it := range items {
			st := statusByUser[m.UserID][it.ProblemID]
			switch st {
			case "solved":
				solved++
				cells = append(cells, cell{Status: "solved"})
			case "attempted":
				cells = append(cells, cell{Status: "attempted"})
			default:
				cells = append(cells, cell{Status: "none"})
			}
		}
		rowsOut = append(rowsOut, gin.H{
			"userId": m.UserID, "username": m.Username, "nickname": m.Nickname, "avatarUrl": m.AvatarURL,
			"role": m.Role, "solved": solved, "cells": cells,
		})
	}

	problemsOut := make([]gin.H, 0, len(items))
	for i, it := range items {
		problemsOut = append(problemsOut, gin.H{
			"idx": i + 1, "problemId": it.ProblemID, "displayId": it.DisplayID,
			"title": it.Title, "difficulty": it.Difficulty, "note": it.Note,
		})
	}

	a.ok(c, gin.H{
		"id": aid, "teamId": id, "title": title, "dueAt": due, "createdAt": createdAt,
		"trainingListId": trainingID, "problems": problemsOut, "rows": rowsOut,
	})
}

func (a *API) teamMyAssignments(c *gin.Context) {
	me := a.currentUser(c)
	rows, err := a.db.Query(`
		SELECT ta.id, ta.team_id, t.name, ta.title, ta.due_at, ta.training_list_id, COALESCE(tl.slug, '')
		FROM team_assignments ta
		JOIN team_members m ON m.team_id = ta.team_id AND m.user_id = ?
		JOIN teams t ON t.id = ta.team_id
		LEFT JOIN training_lists tl ON tl.id = ta.training_list_id
		ORDER BY ta.id DESC LIMIT 20`, me.ID)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var aid, tid, trainingID int64
		var teamName, title, due, slug string
		var dueNull sql.NullString
		if err := rows.Scan(&aid, &tid, &teamName, &title, &dueNull, &trainingID, &slug); err != nil {
			continue
		}
		due = dueNull.String
		var total, solved int
		_ = a.db.QueryRow(`SELECT
				(SELECT COUNT(*) FROM training_items WHERE list_id = ?),
				(SELECT COUNT(*) FROM training_items ti JOIN user_problem_status s
				   ON s.problem_id = ti.problem_id AND s.user_id = ? AND s.status = 'solved'
				 WHERE ti.list_id = ?)`, trainingID, me.ID, trainingID).Scan(&total, &solved)
		out = append(out, gin.H{
			"id": aid, "teamId": tid, "teamName": teamName, "title": title, "dueAt": due,
			"trainingListId": trainingID, "trainingSlug": slug, "total": total, "solved": solved,
			"done": total > 0 && solved >= total,
		})
	}
	a.ok(c, out)
}

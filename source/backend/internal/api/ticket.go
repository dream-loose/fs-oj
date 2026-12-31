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

/* ======================= 通用工单（举报 / 申诉 / 建议） =======================

用户侧：
  · 提交工单：举报违规（辱骂、抄袭、比赛作弊、灌水广告）、申诉（误判/误封）、建议与申请。
    比赛转公开不在这里，走团队页比赛卡片上的「转为公开赛」。
  · 我的工单：看进度、管理员回复；待处理可以撤回。
管理员侧：
  · 工单中心：待处理 / 处理中 / 已处理 / 已驳回，按类型筛选。
  · 处理时可以一键落咕值：核实辱骂 → 基础信用 -50；核实抄袭 → 练习情况清零；
    核实比赛作弊 → 比赛情况清零。记账带 ref=ticket，重复点不会扣两次。
============================================================================ */

var ticketKinds = map[string][]string{
	"report":     {"abuse", "plagiarism", "cheating", "spam", "other"},
	"appeal":     {"judge", "ban", "other"},
	"suggestion": {"feature", "quota", "other"},
}

var ticketCategoryName = map[string]string{
	"abuse":      "辱骂/人身攻击",
	"plagiarism": "抄袭他人代码/题解",
	"cheating":   "比赛作弊",
	"spam":       "灌水/广告",
	"judge":      "评测结果有误",
	"ban":        "封禁申诉",
	"feature":    "功能建议",
	"quota":      "上传额度申请",
	"other":      "其他",
}

func ticketKindOK(kind, category string) bool {
	list, ok := ticketKinds[kind]
	if !ok {
		return false
	}
	for _, c := range list {
		if c == category {
			return true
		}
	}
	return false
}

func normalizeTicketStatus(s string) string {
	switch s {
	case "pending", "processing", "resolved", "rejected", "withdrawn":
		return s
	}
	return ""
}

// createTicket POST /tickets
func (a *API) createTicket(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	var req struct {
		Kind        string `json:"kind"`
		Category    string `json:"category"`
		Title       string `json:"title"`
		Content     string `json:"content"`
		TargetType  string `json:"targetType"`
		TargetLabel string `json:"targetLabel"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	req.Kind = strings.TrimSpace(req.Kind)
	req.Category = strings.TrimSpace(req.Category)
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Kind == "" {
		req.Kind = "report"
	}
	if req.Category == "" {
		req.Category = "other"
	}
	if !ticketKindOK(req.Kind, req.Category) {
		a.fail(c, 400, "工单类型和分类对不上")
		return
	}
	if len(req.Title) < 4 {
		a.fail(c, 400, "标题至少 4 个字")
		return
	}
	if len([]rune(req.Content)) < 10 {
		a.fail(c, 400, "请把情况写清楚（至少 10 个字），方便管理员核实")
		return
	}
	// 同一个人 10 分钟内最多提 5 单，防刷
	if ok, _ := a.limiter.allow("ticket:"+itoa(u.ID), 5, 10*time.Minute); !ok {
		a.fail(c, 429, "提得有点频繁，歇一会儿再来")
		return
	}

	targetType := strings.TrimSpace(req.TargetType)
	switch targetType {
	case "user", "problem", "submission", "contest":
	default:
		targetType = ""
	}
	targetLabel := strings.TrimSpace(req.TargetLabel)
	var targetID int64
	if targetType == "user" && targetLabel != "" {
		// 填用户名或 UID 都行（000002 这种），解析成 id 后处理时可以直接扣咕值
		if tu, err := a.resolveUserRef(targetLabel); err == nil {
			targetID = tu.ID
			targetLabel = tu.Username
		}
	}

	now := store.Now()
	res, err := a.db.Exec(`INSERT INTO tickets(kind, category, title, content, reporter_id, reporter_name,
		target_type, target_id, target_label, status, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,'pending',?,?)`,
		req.Kind, req.Category, req.Title, req.Content, u.ID, u.Nickname,
		targetType, targetID, targetLabel, now, now)
	if err != nil {
		a.fail(c, 500, "提交失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()

	// 通知所有管理员
	rows, err := a.db.Query(`SELECT id FROM users WHERE role = 'admin'`)
	if err == nil {
		ids := []int64{}
		for rows.Next() {
			var x int64
			if rows.Scan(&x) == nil {
				ids = append(ids, x)
			}
		}
		rows.Close()
		for _, aid := range ids {
			a.createNotification(aid, u.ID, "system",
				"新工单 #"+itoa(id)+"："+req.Title,
				ticketKindName(req.Kind)+" · "+ticketCategoryName[req.Category]+"，去「工单中心」处理。",
				"/admin/tickets")
		}
	}
	a.ok(c, gin.H{"id": id, "status": "pending"})
}

func ticketKindName(kind string) string {
	switch kind {
	case "report":
		return "举报"
	case "appeal":
		return "申诉"
	case "suggestion":
		return "建议/申请"
	}
	return "工单"
}

func scanTicket(sc interface{ Scan(...any) error }) (*model.Ticket, error) {
	var t model.Ticket
	err := sc.Scan(&t.ID, &t.Kind, &t.Category, &t.Title, &t.Content, &t.ReporterID, &t.ReporterName,
		&t.TargetType, &t.TargetID, &t.TargetLabel, &t.Status, &t.HandlerID, &t.HandlerName, &t.Reply,
		&t.CreditAction, &t.CreatedAt, &t.UpdatedAt, &t.HandledAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

const ticketCols = `id, kind, category, title, content, reporter_id, reporter_name, target_type, target_id,
	target_label, status, handler_id, handler_name, reply, credit_action, created_at, updated_at, handled_at`

// myTickets GET /tickets/mine?status=
func (a *API) myTickets(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	status := normalizeTicketStatus(c.Query("status"))
	where := "reporter_id = ?"
	args := []any{u.ID}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	rows, err := a.db.Query(`SELECT `+ticketCols+` FROM tickets WHERE `+where+` ORDER BY id DESC LIMIT 100`, args...)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()
	out := make([]model.Ticket, 0, 8)
	for rows.Next() {
		if t, err := scanTicket(rows); err == nil {
			out = append(out, *t)
		}
	}
	a.ok(c, out)
}

// ticketDetail GET /tickets/:id —— 本人或管理员
func (a *API) ticketDetail(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	t, err := scanTicket(a.db.QueryRow(`SELECT `+ticketCols+` FROM tickets WHERE id = ?`, atoi64(c.Param("id"))))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.fail(c, 404, "工单不存在")
			return
		}
		a.fail(c, 500, "查询失败")
		return
	}
	if t.ReporterID != u.ID && u.Role != "admin" {
		a.fail(c, 403, "这是别人的工单")
		return
	}
	a.ok(c, t)
}

// closeTicket POST /tickets/:id/close —— 本人撤回还没处理的工单
func (a *API) closeTicket(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	id := atoi64(c.Param("id"))
	var reporter int64
	var status string
	if err := a.db.QueryRow(`SELECT reporter_id, status FROM tickets WHERE id = ?`, id).Scan(&reporter, &status); err != nil {
		a.fail(c, 404, "工单不存在")
		return
	}
	if reporter != u.ID {
		a.fail(c, 403, "这是别人的工单")
		return
	}
	if status != "pending" {
		a.fail(c, 400, "已经在处理了，不能撤回")
		return
	}
	now := store.Now()
	_, _ = a.db.Exec(`UPDATE tickets SET status = 'withdrawn', reply = ?, handler_id = 0, handler_name = '', handled_at = ?, updated_at = ? WHERE id = ?`,
		"提交人已撤回", now, now, id)
	a.ok(c, true)
}

// adminTicketList GET /admin/tickets?status=&kind=
func (a *API) adminTicketList(c *gin.Context) {
	status := normalizeTicketStatus(c.Query("status"))
	kind := strings.TrimSpace(c.Query("kind"))
	where := "1=1"
	args := []any{}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	if _, ok := ticketKinds[kind]; ok {
		where += " AND kind = ?"
		args = append(args, kind)
	}
	rows, err := a.db.Query(`SELECT `+ticketCols+` FROM tickets WHERE `+where+`
		ORDER BY CASE status WHEN 'pending' THEN 0 WHEN 'processing' THEN 1 ELSE 2 END, id DESC LIMIT 200`, args...)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()
	out := make([]model.Ticket, 0, 16)
	for rows.Next() {
		if t, err := scanTicket(rows); err == nil {
			out = append(out, *t)
		}
	}
	// 附带各状态数量，前端 tab 上可以显示
	counts := map[string]int{}
	// 计数跟着 kind 走，工单大厅的分类卡才能显示各自待处理数
	countSQL := `SELECT status, COUNT(*) FROM tickets`
	countArgs := []any{}
	if kind != "" {
		countSQL += ` WHERE kind = ?`
		countArgs = append(countArgs, kind)
	}
	countSQL += ` GROUP BY status`
	crows, err := a.db.Query(countSQL, countArgs...)
	if err == nil {
		for crows.Next() {
			var s string
			var n int
			if crows.Scan(&s, &n) == nil {
				counts[s] = n
			}
		}
		crows.Close()
	}
	a.ok(c, gin.H{"list": out, "counts": counts})
}

// adminClaimTicket POST /admin/tickets/:id/claim —— 管理员承接工单，系统记下负责人并通知提交人
func (a *API) adminClaimTicket(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	var status string
	var handlerID int64
	var handlerName, title string
	var reporterID int64
	err := a.db.QueryRow(`SELECT status, handler_id, handler_name, title, reporter_id FROM tickets WHERE id = ?`, id).
		Scan(&status, &handlerID, &handlerName, &title, &reporterID)
	if err != nil {
		a.fail(c, 404, "工单不存在")
		return
	}
	if status == "resolved" || status == "rejected" || status == "withdrawn" {
		a.fail(c, 400, "这张工单已经结案了，不用再承接")
		return
	}
	if handlerID != 0 && handlerID != idOf(me) {
		a.fail(c, 409, "这张工单已经由「"+handlerName+"」承接了")
		return
	}
	now := store.Now()
	if _, err := a.db.Exec(`UPDATE tickets SET status = 'processing', handler_id = ?, handler_name = ?, updated_at = ? WHERE id = ?`,
		idOf(me), me.Nickname, now, id); err != nil {
		a.fail(c, 500, "承接失败")
		return
	}
	if handlerID == 0 {
		a.createNotificationForce(reporterID, idOf(me), "system",
			"工单 #"+itoa(id)+" 已被接手",
			"管理员「"+me.Nickname+"」已接手工单「"+title+"」，处理完会再通知你结果。",
			"/tickets")
	}
	a.ok(c, gin.H{"status": "processing", "handlerName": me.Nickname})
}

// adminHandleTicket POST /admin/tickets/:id/handle {status, reply, creditAction, targetUserId}
func (a *API) adminHandleTicket(c *gin.Context) {
	me := a.currentUser(c)
	id := atoi64(c.Param("id"))
	var req struct {
		Status         string `json:"status"`
		Reply          string `json:"reply"`
		CreditAction   string `json:"creditAction"`
		TargetUserID   int64  `json:"targetUserId"`
		TargetUsername string `json:"targetUsername"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	status := normalizeTicketStatus(req.Status)
	if status == "" {
		status = "resolved"
	}
	if status == "pending" {
		a.fail(c, 400, "处理工单不能改成待处理")
		return
	}
	reply := strings.TrimSpace(req.Reply)
	if status == "rejected" && reply == "" {
		a.fail(c, 400, "驳回请写一句理由，方便提交人理解")
		return
	}

	var t model.Ticket
	var handler string
	if me != nil {
		handler = me.Nickname
	}
	err := a.db.QueryRow(`SELECT `+ticketCols+` FROM tickets WHERE id = ?`, id).Scan(&t.ID, &t.Kind, &t.Category, &t.Title,
		&t.Content, &t.ReporterID, &t.ReporterName, &t.TargetType, &t.TargetID, &t.TargetLabel, &t.Status,
		&t.HandlerID, &t.HandlerName, &t.Reply, &t.CreditAction, &t.CreatedAt, &t.UpdatedAt, &t.HandledAt)
	if err != nil {
		a.fail(c, 404, "工单不存在")
		return
	}
	if t.Status == "resolved" || t.Status == "rejected" || t.Status == "withdrawn" {
		a.fail(c, 400, "这张工单已经结案了")
		return
	}

	// 咕值联动：只有举报类工单可以扣
	creditAction := strings.TrimSpace(req.CreditAction)
	switch creditAction {
	case "", "none":
		creditAction = ""
	case "base50", "cheat_mark":
	default:
		a.fail(c, 400, "未知的处理动作")
		return
	}
	var targetUser int64
	if creditAction != "" {
		if t.Kind != "report" {
			a.fail(c, 400, "只有举报类工单能扣咕值")
			return
		}
		targetUser = req.TargetUserID
		if targetUser == 0 && t.TargetType == "user" {
			targetUser = t.TargetID
		}
		if targetUser == 0 {
			if ref := strings.TrimSpace(strings.TrimPrefix(req.TargetUsername, "@")); ref != "" {
				// 用户名和 UID 都认（UID 就是个人主页上那个 000002）
				if tu, e := a.resolveUserRef(ref); e == nil {
					targetUser = tu.ID
				}
			}
		}
		if targetUser == 0 {
			a.fail(c, 400, "请先指定被处理的用户名")
			return
		}
	}

	now := store.Now()
	if _, err := a.db.Exec(`UPDATE tickets SET status = ?, reply = ?, handler_id = ?, handler_name = ?,
		credit_action = ?, handled_at = ?, updated_at = ? WHERE id = ?`,
		status, reply, idOf(me), handler, creditAction, now, now, id); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}

	if creditAction != "" {
		reason := "工单 #" + itoa(id) + " 核实：" + ticketCategoryName[t.Category]
		var cerr error
		switch creditAction {
		case "base50":
			cerr = a.creditAddOnce(targetUser, "base", -50, reason, "ticket", id, idOf(me))
		case "cheat_mark":
			// 学术不端：基础信用 -50，同时打棕名（名字后面挂「作弊者」牌子）
			if cerr = a.creditAddOnce(targetUser, "base", -50, reason, "ticket", id, idOf(me)); cerr == nil {
				cerr = a.setCheatMark(targetUser, true)
			}
		}
		if cerr != nil {
			a.fail(c, 500, "工单已处理，但咕值记账失败："+cerr.Error())
			return
		}
		// 顺带告诉被处理的人为什么被扣
		var uname string
		_ = a.db.QueryRow(`SELECT username FROM users WHERE id = ?`, targetUser).Scan(&uname)
		head, body := "你被举报并核实："+ticketCategoryName[t.Category], "处理结果已记在咕值里："+reason+"。有异议可以提申诉工单。"
		if creditAction == "cheat_mark" {
			head = "学术不端已核实：" + ticketCategoryName[t.Category]
			body = "经管理员核实，你的账号已处以「棕名」处罚：基础信用 -50，用户名后面会显示作弊者标记。" +
				"改正后可以向工单大厅提交申诉，由管理员决定是否撤销。"
		}
		a.createNotificationForce(targetUser, idOf(me), "credit", head, body, "/credit/"+uname)
	}

	// 通知提交人
	head := "工单 #" + itoa(id) + " 已处理"
	body := "处理结果：" + map[string]string{"resolved": "已核实并处理", "rejected": "未通过", "processing": "处理中"}[status]
	if reply != "" {
		body += "。" + reply
	}
	a.createNotificationForce(t.ReporterID, idOf(me), "system", head, body, "/tickets")
	a.ok(c, gin.H{"status": status, "creditAction": creditAction})
}

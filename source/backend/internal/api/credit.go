package api

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"

	"github.com/gin-gonic/gin"
)

/* ======================= 咕值（信用分） =======================

四项各自 0-100，总分 0-400：

  基础信用 base        起始 100  辱骂/抄袭/作弊被举报核实，一次 -50
  练习情况 practice    起始 0    **按近 7 天新通过的题目数实时算**：每题 +5，封顶 100
  社区贡献 community   起始 0    一篇题解通过审核 +8
  获得成就 achievement 起始 0    由管理员加分

「比赛情况」这一项已经取消：比赛只在 rating 里体现，不再动咕值。
练习情况不落流水，每次查询按服务端记录的最近通过时间现算，所以「这几天没做题」分数自然会落回去；
学术不端被核实的账号另走「棕名」处罚（基础信用 -50 + 名字后挂作弊者牌子）。

当前分 = 起始值 + 该类别所有流水之和，再夹到 [0,100]。
流水只增不改，扣错了就补一条反向流水，谁扣的、为什么，页面上都能看到。
============================================================= */

type creditCategory struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Start int    `json:"start"`
	Max   int    `json:"max"`
	Note  string `json:"note"`
}

var creditCategories = []creditCategory{
	{"base", "基础信用", 100, 100, "骂人、抄袭、作弊等被举报核实，一次扣 50"},
	{"practice", "练习情况", 0, 100, "按近 7 天新通过的题目数实时算：每题 +5，封顶 100"},
	{"community", "社区贡献", 0, 100, "一篇题解通过审核 +8"},
	{"achievement", "获得成就", 0, 100, "由管理员在工单大厅授予，单项 1~20 分"},
}

// practicePerSolve 近 7 天每新通过一题加多少分
const practicePerSolve = 5

type creditPart struct {
	creditCategory
	Score          int `json:"score"`
	Events         int `json:"events"`
	RecentAccepted int `json:"recentAccepted,omitempty"` // 只有 practice 用：近 7 天新通过题数
}

type creditSummary struct {
	UserID    int64        `json:"userId"`
	Username  string       `json:"username"`
	Nickname  string       `json:"nickname"`
	AvatarURL string       `json:"avatarUrl"`
	Role      string       `json:"role"`
	CheatMark bool         `json:"cheatMark"`
	Total     int          `json:"total"`
	MaxTotal  int          `json:"maxTotal"`
	Parts     []creditPart `json:"parts"`
}

type creditEvent struct {
	ID         int64  `json:"id"`
	Category   string `json:"category"`
	CategoryCN string `json:"categoryCN"`
	Delta      int    `json:"delta"`
	Reason     string `json:"reason"`
	RefType    string `json:"refType"`
	RefID      int64  `json:"refId"`
	OperatorID int64  `json:"operatorId"`
	Operator   string `json:"operator"`
	CreatedAt  string `json:"createdAt"`
}

func creditCategoryOf(key string) (creditCategory, bool) {
	for _, c := range creditCategories {
		if c.Key == key {
			return c, true
		}
	}
	return creditCategory{}, false
}

func clampScore(v, max int) int {
	if v < 0 {
		return 0
	}
	if v > max {
		return max
	}
	return v
}

// creditSums 返回每个类别的流水总和
func (a *API) creditSums(userID int64) (map[string]int, map[string]int) {
	sums := map[string]int{}
	cnts := map[string]int{}
	rows, err := a.db.Query(`SELECT category, COALESCE(SUM(delta),0), COUNT(*) FROM credit_events WHERE user_id = ? GROUP BY category`, userID)
	if err != nil {
		return sums, cnts
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var s, n int
		if rows.Scan(&k, &s, &n) == nil {
			sums[k] = s
			cnts[k] = n
		}
	}
	return sums, cnts
}

// recentAccepted 近 days 天新通过的题目数（按 user_problem_status 里第一次 AC 的时间算）
func (a *API) recentAccepted(userID int64, days int) int {
	var n int
	since := time.Now().UTC().AddDate(0, 0, -days)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM user_problem_status
		WHERE user_id = ? AND status = 'solved' AND first_ac_at >= ?`, userID, store.FmtTime(since)).Scan(&n)
	return n
}

// creditTotalsBatch 一次算出多个用户的咕值总分，后台用户列表不再逐人查库
func (a *API) creditTotalsBatch(ids []int64) map[int64]int {
	out := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return out
	}
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	ph := placeholders(len(ids))

	sums := map[int64]map[string]int{}
	if rows, err := a.db.Query(`SELECT user_id, category, COALESCE(SUM(delta), 0)
		FROM credit_events WHERE user_id IN (`+ph+`) GROUP BY user_id, category`, args...); err == nil {
		for rows.Next() {
			var uid int64
			var k string
			var s int
			if rows.Scan(&uid, &k, &s) == nil {
				if sums[uid] == nil {
					sums[uid] = map[string]int{}
				}
				sums[uid][k] = s
			}
		}
		rows.Close()
	}

	recent := map[int64]int{}
	since := store.FmtTime(time.Now().UTC().AddDate(0, 0, -7))
	rargs := append([]any{since}, args...)
	if rows, err := a.db.Query(`SELECT user_id, COUNT(*) FROM user_problem_status
		WHERE status = 'solved' AND first_ac_at >= ? AND user_id IN (`+ph+`) GROUP BY user_id`, rargs...); err == nil {
		for rows.Next() {
			var uid int64
			var n int
			if rows.Scan(&uid, &n) == nil {
				recent[uid] = n
			}
		}
		rows.Close()
	}

	for _, id := range ids {
		total := 0
		for _, c := range creditCategories {
			start := c.Start
			if c.Key == "practice" {
				start = recent[id] * practicePerSolve
			}
			total += clampScore(start+sums[id][c.Key], c.Max)
		}
		out[id] = total
	}
	return out
}

func (a *API) creditOf(u *model.User) creditSummary {
	sums, cnts := a.creditSums(u.ID)
	recent := a.recentAccepted(u.ID, 7)
	out := creditSummary{
		UserID: u.ID, Username: u.Username, Nickname: u.Nickname,
		AvatarURL: u.AvatarURL, Role: u.Role, CheatMark: u.CheatMark,
	}
	for _, c := range creditCategories {
		start := c.Start
		part := creditPart{creditCategory: c, Events: cnts[c.Key]}
		if c.Key == "practice" {
			// 练习情况是「近 7 天新通过题数 × 5」，实时算，不落流水
			start = recent * practicePerSolve
			part.RecentAccepted = recent
		}
		part.Score = clampScore(start+sums[c.Key], c.Max)
		out.Parts = append(out.Parts, part)
		out.Total += part.Score
		out.MaxTotal += c.Max
	}
	return out
}

// creditAdd 记一条流水；category 非法直接报错。delta 可以正可负。
func (a *API) creditAdd(userID int64, category string, delta int, reason, refType string, refID, operatorID int64) error {
	if _, ok := creditCategoryOf(category); !ok {
		return errors.New("未知的咕值分类")
	}
	if delta == 0 {
		return nil
	}
	_, err := a.db.Exec(`INSERT INTO credit_events(user_id, category, delta, reason, ref_type, ref_id, operator_id, created_at)
		VALUES(?,?,?,?,?,?,?,?)`, userID, category, delta, reason, refType, refID, operatorID, store.Now())
	return err
}

// creditAddOnce 同一 ref 只加一次（例如同一篇题解反复通过/驳回只算一次 +8）
func (a *API) creditAddOnce(userID int64, category string, delta int, reason, refType string, refID, operatorID int64) error {
	var n int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM credit_events WHERE ref_type = ? AND ref_id = ? AND category = ?`,
		refType, refID, category).Scan(&n)
	if n > 0 {
		return nil
	}
	return a.creditAdd(userID, category, delta, reason, refType, refID, operatorID)
}

// creditZeroOut 把某一项直接扣到 0（用于「抄题解」「比赛作弊」这类一票清零）
func (a *API) creditZeroOut(userID int64, category string, reason string, operatorID int64) error {
	c, ok := creditCategoryOf(category)
	if !ok {
		return errors.New("未知的咕值分类")
	}
	sums, _ := a.creditSums(userID)
	cur := clampScore(c.Start+sums[category], c.Max)
	if cur == 0 {
		return nil // 已经是 0，不重复记账
	}
	return a.creditAdd(userID, category, -cur, reason, "manual", 0, operatorID)
}

func (a *API) creditEventsOf(userID int64, limit int) ([]creditEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := a.db.Query(`
		SELECT e.id, e.category, e.delta, e.reason, e.ref_type, e.ref_id, e.operator_id, e.created_at,
		       COALESCE(op.nickname, op.username, '')
		FROM credit_events e
		LEFT JOIN users op ON op.id = e.operator_id
		WHERE e.user_id = ?
		ORDER BY e.id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]creditEvent, 0, 16)
	for rows.Next() {
		var e creditEvent
		if rows.Scan(&e.ID, &e.Category, &e.Delta, &e.Reason, &e.RefType, &e.RefID, &e.OperatorID, &e.CreatedAt, &e.Operator) == nil {
			if c, ok := creditCategoryOf(e.Category); ok {
				e.CategoryCN = c.Name
			}
			out = append(out, e)
		}
	}
	return out, nil
}

func (a *API) userByUsername(username string) (*model.User, error) {
	row := a.db.QueryRow(`SELECT id, username, nickname, email, avatar_url, bio, role,
			solved_count, submit_count, accept_count, rating, max_rating, is_banned, is_super, created_at, password_hash, cheat_mark
		FROM users WHERE username = ?`, username)
	return scanUser(row)
}

func (a *API) userByID(id int64) (*model.User, error) {
	row := a.db.QueryRow(`SELECT id, username, nickname, email, avatar_url, bio, role,
			solved_count, submit_count, accept_count, rating, max_rating, is_banned, is_super, created_at, password_hash, cheat_mark
		FROM users WHERE id = ?`, id)
	return scanUser(row)
}

/* --------------------------- 前台 --------------------------- */

// creditDetail GET /users/:username/credit —— 公开可见，谁都能查一个人的咕值
func (a *API) creditDetail(c *gin.Context) {
	u, err := a.resolveUserRef(c.Param("username"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.fail(c, 404, "用户不存在")
			return
		}
		a.fail(c, 500, "查询失败")
		return
	}
	events, _ := a.creditEventsOf(u.ID, 50)
	a.ok(c, gin.H{
		"summary": a.creditOf(u),
		"events":  events,
		"rules":   creditCategories,
	})
}

/* --------------------------- 后台 --------------------------- */

func (a *API) adminUserCredit(c *gin.Context) {
	id := atoi64(c.Param("id"))
	u, err := a.userByID(id)
	if err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}
	events, _ := a.creditEventsOf(u.ID, 200)
	a.ok(c, gin.H{"summary": a.creditOf(u), "events": events, "rules": creditCategories})
}

// adminGrantAchievement POST /admin/achievements {username,title,score}
//
// 咕值不在用户管理里手动加减：扣分只能由「举报核实」工单产生，加分由「题解审核」产生，
// 唯一还能手动给的是「获得成就」，也必须走审核工作台、写清成就名，单项 1~20 分并留痕。
func (a *API) adminGrantAchievement(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Title    string `json:"title"`
		Score    int    `json:"score"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	name := strings.TrimPrefix(strings.TrimSpace(req.Username), "@")
	if name == "" {
		a.fail(c, 400, "请填写要授予的用户名")
		return
	}
	title := strings.TrimSpace(req.Title)
	if len([]rune(title)) < 2 {
		a.fail(c, 400, "成就名称至少 2 个字")
		return
	}
	if req.Score <= 0 || req.Score > 20 {
		a.fail(c, 400, "单项成就 1~20 分")
		return
	}
	u, err := a.userByUsername(name)
	if err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}
	me := a.currentUser(c)
	var opID int64
	if me != nil {
		opID = me.ID
	}
	if err := a.creditAdd(u.ID, "achievement", req.Score, "获得成就："+title, "achievement", 0, opID); err != nil {
		a.fail(c, 500, "记账失败："+err.Error())
		return
	}
	a.createNotification(u.ID, opID, "credit", "获得成就："+title,
		"管理员授予成就「"+title+"」，咕值「获得成就」+"+strconv.Itoa(req.Score)+" 分。", "/credit/"+u.Username)
	a.ok(c, a.creditOf(u))
}

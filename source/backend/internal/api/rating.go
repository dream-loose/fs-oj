package api

import (
	"database/sql"
	"errors"
	"math"
	"sort"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"

	"github.com/gin-gonic/gin"
)

/* ======================= 比赛等级分（rating） =======================

只有「计入 rating」的比赛，在结束后结算一次。思路很简单，三件事：

1) 名次换成「赢了全场百分之多少的人」
       q = (n - r + 0.5) / n        n=参赛人数，r=名次（1 最好）
   本场表现分（只用来展示，跟加减分同源）：
       performance = 1500 + 400·(2q - 1)
   冠军 ≈ 1900，中位 ≈ 1500，垫底 ≈ 1100。这是单场表现的抽象刻度，不是你的 rating。

2) 名次优势 adv = 2q - 1，冠军 +1、中间 0、垫底 −1

3) 难度分级决定「这一场值多少分」
   Div.1 = 1.0（满额）  Div.2 = 0.85   Div.3 = 0.70   Div.4 = 0.55
   越难的比赛，同样的名次涨跌更多；越水的小场，加减都收着来。

4) 人数决定这一场值多少分
       K = 60 + 12·√n    （夹到 60 ~ 200）
       delta = K · adv · tilt
   2 人场冠军约 +58，6 人场约 +74，20 人场约 +108，100 人场约 +178。
   人多的话名次含金量高、加减分都更狠；小场不敢给太多。

   tilt = 1 + (1500 - 你的分)/4000  （夹 0.7 ~ 1.3）
   新账号 0 分起步，tilt 顶到 1.3，前几场攒得快；
   上了 1500 之后 tilt < 1，越往上同样的名次加得越少、掉得越多，避免高分段无限膨胀。

最后 delta 夹在 ±(220/260 × 难度系数)，rating 夹在 0 ~ 3500。
**新账号从 0 开始**：没打过比赛就是 0 分，全靠一场一场累加（打崩了也可能掉回 0，不会变负）。
============================================================= */

const (
	ratingInit = 0    // 新账号起点：没比过赛就是 0 分
	ratingMid  = 1500 // tilt 的分段参考点（中段水平），不是起点
	ratingMin  = 0
	ratingMax  = 3500
	deltaFloor = -220
	deltaCap   = 260
	minSettleN = 2
	perfSpan   = 400.0
)

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// performanceOf 名次 → 本场表现分（线性百分位，冠军最高、垫底最低）
func performanceOf(rank, total int) int {
	if total <= 0 || rank <= 0 {
		return ratingMid
	}
	if rank > total {
		rank = total
	}
	q := (float64(total-rank) + 0.5) / float64(total)
	perf := float64(ratingMid) + perfSpan*(2*q-1)
	return clampInt(int(math.Round(perf)), ratingMin, ratingMax)
}

// divFactor 难度系数：Div.1 满额，Div.4 最小
func divFactor(div int) float64 {
	switch div {
	case 1:
		return 1.0
	case 2:
		return 0.85
	case 3:
		return 0.7
	case 4:
		return 0.55
	}
	return 0.7
}

// normDiv 兜底到 1..4
func normDiv(div int) int {
	if div < 1 {
		return 3
	}
	if div > 4 {
		return 4
	}
	return div
}

// ratingDeltaOf 一场比赛的分数变化：名次优势 × 难度系数 × 人数权重 × 分段修正
func ratingDeltaOf(rating, rank, total, div int) (delta int, perf int) {
	perf = performanceOf(rank, total)
	adv := 2 * (float64(perf-ratingMid) / (2 * perfSpan)) // = 2q - 1，落在 [-1,1]
	k := 60 + 12*math.Sqrt(float64(total))
	if k > 200 {
		k = 200
	}
	tilt := 1 + float64(ratingMid-rating)/4000
	if tilt < 0.7 {
		tilt = 0.7
	}
	if tilt > 1.3 {
		tilt = 1.3
	}
	f := divFactor(normDiv(div))
	delta = int(math.Round(k * adv * tilt * f))
	return clampInt(delta, int(math.Round(float64(deltaFloor)*f)), int(math.Round(float64(deltaCap)*f))), perf
}

/* --------------------------- 结算 --------------------------- */

// akBonusOf AK 的额外奖励：AK 的人越少越值钱，场子越大越值钱，Div 越高越值钱，封顶 200。
// 全员 AK（比如两题小场）就几乎不给——那种 AK 含金量本来就低。
func akBonusOf(total, akCount, div int) int {
	if akCount <= 0 || total <= 0 {
		return 0
	}
	rarity := 2.0 / float64(akCount) // AK 1 人 → 2，2 人 → 1，5 人 → 0.4
	if rarity > 2 {
		rarity = 2
	}
	scale := 30 + 6*math.Sqrt(float64(total))
	b := math.Round(scale * rarity * divFactor(normDiv(div)))
	if b > 200 {
		b = 200
	}
	if b < 1 {
		b = 1
	}
	return int(b)
}

// settleContest 按最终榜单给参赛者算分。已经结算过就什么都不做。
func (a *API) settleContest(ct *model.Contest, rows []model.ScoreboardRow) error {
	if ct == nil || !ct.Rated || ct.RatedAt != "" {
		return nil
	}
	n := len(rows)
	if n < minSettleN {
		// 人太少，不算分（也标成已结算，避免反复尝试）
		_, err := a.db.Exec(`UPDATE contests SET rated_at = ? WHERE id = ?`, store.Now(), ct.ID)
		return err
	}
	now := store.Now()
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 先按「当前 rating」给每个人算，避免有人先算完拉高平均影响别人
	type pending struct {
		uid                    int64
		rank, total            int
		old                    int
		delta, perf, newRating int
		ak                     bool
		akBonus                int
	}
	// AK 判定：过题数等于本场题目数。题目数从榜单第一行的格子数推，避免再多查一次库
	probCount := 0
	if len(rows) > 0 {
		probCount = len(rows[0].Cells)
	}
	akCount := 0
	for _, r := range rows {
		if probCount > 0 && r.Solved >= probCount {
			akCount++
		}
	}
	akBonus := akBonusOf(n, akCount, ct.Div)
	list := make([]pending, 0, n)
	for _, r := range rows {
		var old int
		if err := tx.QueryRow(`SELECT rating FROM users WHERE id = ?`, r.UserID).Scan(&old); err != nil {
			continue
		}
		if old < 0 {
			old = ratingMin
		}
		d, perf := ratingDeltaOf(old, r.Rank, n, ct.Div)
		isAK := probCount > 0 && r.Solved >= probCount
		if isAK && akCount < n {
			d += akBonus
		}
		list = append(list, pending{
			uid: r.UserID, rank: r.Rank, total: n, old: old,
			delta: d, perf: perf, newRating: clampInt(old+d, ratingMin, ratingMax),
			ak: isAK, akBonus: akBonus,
		})
	}
	for _, p := range list {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO rating_history
			(user_id, contest_id, contest_title, rank, total, old_rating, new_rating, delta, performance, div, created_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			p.uid, ct.ID, ct.Title, p.rank, p.total, p.old, p.newRating, p.newRating-p.old, p.perf, normDiv(ct.Div), now); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE users SET rating = ?, max_rating = MAX(max_rating, ?) WHERE id = ?`,
			p.newRating, p.newRating, p.uid); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE contests SET rated_at = ? WHERE id = ?`, now, ct.ID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	// 通知本人：这场比赛加/扣了多少
	for _, p := range list {
		var title string
		_ = a.db.QueryRow(`SELECT title FROM contests WHERE id = ?`, ct.ID).Scan(&title)
		sign := "+"
		if p.newRating-p.old < 0 {
			sign = ""
		}
		a.createNotification(p.uid, 0, "rating",
			"「"+title+"」rating 已结算",
			"Div."+itoa(int64(normDiv(ct.Div)))+" 第 "+itoa(int64(p.rank))+"/"+itoa(int64(p.total))+" 名"+
				func() string {
					if p.ak && akCount < n {
						return "（AK，额外 +"+itoa(int64(p.akBonus))+"）"
					}
					return ""
				}()+sign+itoa(int64(p.newRating-p.old))+"，现在 "+itoa(int64(p.newRating))+"。",
			"/u/"+a.usernameOf(p.uid))
	}
	return nil
}

func (a *API) usernameOf(id int64) string {
	var name string
	_ = a.db.QueryRow(`SELECT username FROM users WHERE id = ?`, id).Scan(&name)
	return name
}

// maybeSettle 惰性结算：比赛结束、计入 rating、还没结算过，就现在算。
// 挂在「比赛详情」和「榜单」两个接口上，不用额外定时器。
func (a *API) maybeSettle(c *gin.Context, ct *model.Contest) {
	if ct == nil || !ct.Rated || ct.RatedAt != "" || ct.Status != "ended" {
		return
	}
	board, err := a.buildScoreboard(c, ct.ID, ct)
	if err != nil || len(board.Rows) == 0 {
		return
	}
	if err := a.settleContest(ct, board.Rows); err != nil {
		return
	}
	// 结算后刷新内存里的标记
	ct.RatedAt = store.Now()
}

/* --------------------------- 查询接口 --------------------------- */

// userRating GET /users/:username/rating
func (a *API) userRating(c *gin.Context) {
	u, err := a.resolveUserRef(c.Param("username"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.fail(c, 404, "用户不存在")
			return
		}
		a.fail(c, 500, "查询失败")
		return
	}
	points, err := a.ratingPointsOf(u.ID)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	var rank int
	_ = a.db.QueryRow(`SELECT COUNT(*)+1 FROM users WHERE rating > ? AND role <> 'admin'`, u.Rating).Scan(&rank)
	var peak int
	_ = a.db.QueryRow(`SELECT COALESCE(MAX(new_rating),?) FROM rating_history WHERE user_id = ?`, u.Rating, u.ID).Scan(&peak)
	a.ok(c, gin.H{
		"username":   u.Username,
		"nickname":   u.Nickname,
		"rating":     u.Rating,
		"maxRating":  maxInt(u.MaxRating, peak),
		"rank":       rank,
		"contests":   len(points),
		"history":    points,
		"initRating": ratingInit,
	})
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (a *API) ratingPointsOf(userID int64) ([]model.RatingPoint, error) {
	rows, err := a.db.Query(`
		SELECT contest_id, contest_title, rank, total, old_rating, new_rating, delta, performance, div, created_at
		FROM rating_history WHERE user_id = ? ORDER BY id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.RatingPoint, 0, 16)
	for rows.Next() {
		var p model.RatingPoint
		if rows.Scan(&p.ContestID, &p.ContestTitle, &p.Rank, &p.Total, &p.OldRating, &p.NewRating,
			&p.Delta, &p.Performance, &p.Div, &p.CreatedAt) == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

// ratingLeaderboard GET /rating —— 全站等级分排行
func (a *API) ratingLeaderboard(c *gin.Context) {
	page, pageSize, offset := pagination(c, 30)
	if pageSize > 100 {
		pageSize = 100
	}
	var total int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role <> 'admin'`).Scan(&total)

	rows, err := a.db.Query(`
		SELECT u.id, u.username, u.nickname, u.avatar_url, u.role, COALESCE(u.cheat_mark,0), u.rating, u.max_rating,
		       (SELECT COUNT(*) FROM rating_history h WHERE h.user_id = u.id) AS contests,
		       (SELECT COALESCE(SUM(solved_count),0) FROM users x WHERE x.id = u.id) AS solved
		FROM users u WHERE u.role <> 'admin'
		ORDER BY u.rating DESC, u.max_rating DESC, u.id ASC
		LIMIT ? OFFSET ?`, pageSize, offset)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()

	type entry struct {
		Rank        int    `json:"rank"`
		UserID      int64  `json:"userId"`
		Username    string `json:"username"`
		Nickname    string `json:"nickname"`
		AvatarURL   string `json:"avatarUrl"`
		Role        string `json:"role"`
		CheatMark   bool   `json:"cheatMark"`
		Rating      int    `json:"rating"`
		MaxRating   int    `json:"maxRating"`
		Contests    int    `json:"contests"`
		SolvedCount int    `json:"solvedCount"`
		IsMe        bool   `json:"isMe"`
	}
	list := make([]entry, 0, pageSize)
	var me *model.User
	if u := a.currentUser(c); u != nil {
		me = u
	}
	idx := offset
	for rows.Next() {
		var e entry
		var cheat int
		if rows.Scan(&e.UserID, &e.Username, &e.Nickname, &e.AvatarURL, &e.Role, &cheat, &e.Rating, &e.MaxRating,
			&e.Contests, &e.SolvedCount) == nil {
			e.CheatMark = cheat == 1
			idx++
			e.Rank = idx
			if me != nil {
				e.IsMe = me.ID == e.UserID
			}
			list = append(list, e)
		}
	}
	resp := gin.H{"list": list, "total": total, "page": page, "pageSize": pageSize}
	if me != nil {
		var myRank int
		_ = a.db.QueryRow(`SELECT COUNT(*)+1 FROM users WHERE rating > ? AND role <> 'admin'`, me.Rating).Scan(&myRank)
		resp["me"] = gin.H{"rank": myRank, "rating": me.Rating, "maxRating": me.MaxRating}
	}
	a.ok(c, resp)
}

// adminSettleContest POST /admin/contests/:id/settle —— 手动补算（幂等）
func (a *API) adminSettleContest(c *gin.Context) {
	id := atoi64(c.Param("id"))
	ct, err := a.loadContest(id)
	if err != nil {
		a.fail(c, 404, "比赛不存在")
		return
	}
	if ct.OwnerTeamID != 0 {
		a.fail(c, 400, "团队内部赛不计 rating，不用在这里结算")
		return
	}
	if !ct.Rated {
		a.fail(c, 400, "这场比赛没有勾选「计入 rating」")
		return
	}
	if ct.RatedAt != "" {
		a.fail(c, 400, "已经结算过了，分数不会重复计算")
		return
	}
	if ct.Status != "ended" {
		a.fail(c, 400, "比赛还没结束，结束后才能结算")
		return
	}
	board, err := a.buildScoreboard(c, id, ct)
	if err != nil {
		a.fail(c, 500, "榜单计算失败")
		return
	}
	if err := a.settleContest(ct, board.Rows); err != nil {
		a.fail(c, 500, "结算失败："+err.Error())
		return
	}
	a.ok(c, gin.H{"settled": len(board.Rows)})
}

// sortedRatingPoints 给前端图表用：按时间正序（接口已保证），这里只是留个口子便于以后过滤
func sortedRatingPoints(in []model.RatingPoint) []model.RatingPoint {
	out := append([]model.RatingPoint{}, in...)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out
}

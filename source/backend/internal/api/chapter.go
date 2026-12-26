package api

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// 训练路径：章节按 ordinal 串成一条线，上一章练到 pass_percent 才解锁下一章。
// 讲解内容体量大，列表接口不带 content，详情才给。

func (a *API) loadChapters(u *model.User) ([]model.Chapter, error) {
	rows, err := a.db.Query(`SELECT id, ordinal, grp, title, summary, pass_percent FROM chapters WHERE enabled = 1 ORDER BY ordinal, id`)
	if err != nil {
		return nil, err
	}
	list := []model.Chapter{}
	ids := []int64{}
	byID := map[int64]int{}
	for rows.Next() {
		var ch model.Chapter
		var pct int
		if err := rows.Scan(&ch.ID, &ch.Ordinal, &ch.Group, &ch.Title, &ch.Summary, &pct); err != nil {
			rows.Close()
			return nil, err
		}
		ch.PassPercent = pct
		ch.Enabled = true
		byID[ch.ID] = len(list)
		list = append(list, ch)
		ids = append(ids, ch.ID)
	}
	rows.Close()

	if len(list) == 0 {
		return list, nil
	}

	// 每章题数、章内题目归属、我在这些题上过了哪些
	counts, err := a.chapterProblemCounts(ids)
	if err != nil {
		return nil, err
	}
	memb, err := a.chapterMembers(ids)
	if err != nil {
		return nil, err
	}
	solved, err := a.solvedProblemSet(u, ids)
	if err != nil {
		return nil, err
	}

	for i := range list {
		list[i].Total = counts[list[i].ID]
		pids := memb[list[i].ID]
		got := 0
		for _, pid := range pids {
			if solved[pid] {
				got++
			}
		}
		list[i].Solved = got
		if list[i].Total > 0 {
			list[i].Percent = got * 100 / list[i].Total
		} else {
			// 还没配练习的章：读完即算过关，免得整条路线卡死在空章上
			list[i].Percent = 100
		}
	}

	isAdmin := u != nil && u.Role == "admin"
	for i := range list {
		ch := &list[i]
		if i == 0 || isAdmin {
			ch.Unlocked = true
			continue
		}
		// 只有上一章「本身已解锁」且达到它自己的阈值，才能往下走
		p := &list[i-1]
		if p.Unlocked && p.Percent >= p.PassPercent {
			ch.Unlocked = true
		} else {
			ch.Unlocked = false
			ch.LockedBy = p.Title
			ch.NeedPct = p.PassPercent
		}
	}
	return list, nil
}

func (a *API) chapterProblemCounts(chapterIDs []int64) (map[int64]int, error) {
	out := map[int64]int{}
	if len(chapterIDs) == 0 {
		return out, nil
	}
	q := `SELECT chapter_id, COUNT(*) FROM chapter_problems WHERE chapter_id IN (` + placeholders(len(chapterIDs)) + `) GROUP BY chapter_id`
	args := toAny(chapterIDs)
	rows, err := a.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

func (a *API) chapterMembers(chapterIDs []int64) (map[int64][]int64, error) {
	out := map[int64][]int64{}
	if len(chapterIDs) == 0 {
		return out, nil
	}
	q := `SELECT chapter_id, problem_id FROM chapter_problems WHERE chapter_id IN (` + placeholders(len(chapterIDs)) + `) ORDER BY ordinal, id`
	rows, err := a.db.Query(q, toAny(chapterIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, pid int64
		if err := rows.Scan(&cid, &pid); err != nil {
			return nil, err
		}
		out[cid] = append(out[cid], pid)
	}
	return out, rows.Err()
}

// solvedProblemSet 我在给定章节涉及的所有题里 AC 过哪些
func (a *API) solvedProblemSet(u *model.User, chapterIDs []int64) (map[int64]bool, error) {
	out := map[int64]bool{}
	if u == nil || len(chapterIDs) == 0 {
		return out, nil
	}
	q := `SELECT DISTINCT cp.problem_id FROM chapter_problems cp
		JOIN submissions s ON s.problem_id = cp.problem_id AND s.user_id = ? AND s.verdict = 'AC'
		WHERE cp.chapter_id IN (` + placeholders(len(chapterIDs)) + `)`
	args := append([]any{u.ID}, toAny(chapterIDs)...)
	rows, err := a.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pid int64
		if err := rows.Scan(&pid); err != nil {
			return nil, err
		}
		out[pid] = true
	}
	return out, rows.Err()
}

func toAny(ids []int64) []any {
	out := make([]any, len(ids))
	for i, v := range ids {
		out[i] = v
	}
	return out
}

// ---------- 前台 ----------

func (a *API) chapterList(c *gin.Context) {
	u := a.currentUser(c)
	list, err := a.loadChapters(u)
	if err != nil {
		a.fail(c, 500, "加载训练章节失败："+err.Error())
		return
	}
	a.ok(c, list)
}

func (a *API) chapterDetail(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))

	var ch model.Chapter
	var pct int
	var enabled int
	err := a.db.QueryRow(`SELECT id, ordinal, grp, title, summary, content, pass_percent, enabled FROM chapters WHERE id = ?`, id).
		Scan(&ch.ID, &ch.Ordinal, &ch.Group, &ch.Title, &ch.Summary, &ch.Content, &pct, &enabled)
	if err == sql.ErrNoRows {
		a.fail(c, 404, "章节不存在")
		return
	}
	if err != nil {
		a.fail(c, 500, "读取章节失败："+err.Error())
		return
	}
	ch.PassPercent = pct
	ch.Enabled = enabled == 1
	isAdmin := u != nil && u.Role == "admin"
	if !ch.Enabled && !isAdmin {
		a.fail(c, 404, "章节不存在")
		return
	}

	// 用列表那套算法拿到解锁状态，保证前后端一致
	list, err := a.loadChapters(u)
	if err != nil {
		a.fail(c, 500, "加载训练章节失败："+err.Error())
		return
	}
	unlocked := isAdmin
	percent, solved, total := ch.Percent, ch.Solved, ch.Total
	var lockedBy string
	var needPct int
	for _, it := range list {
		if it.ID == ch.ID {
			unlocked = it.Unlocked
			percent, solved, total = it.Percent, it.Solved, it.Total
			lockedBy, needPct = it.LockedBy, it.NeedPct
			break
		}
	}
	if !ch.Enabled {
		unlocked = true // 后台预览：停用的章也能看，但不进路线
	}

	ch.Unlocked = unlocked
	ch.Percent = percent
	ch.Solved = solved
	ch.Total = total
	ch.LockedBy = lockedBy
	ch.NeedPct = needPct
	if !unlocked {
		ch.Content = "" // 锁着就别把讲解发下去
	}

	// 章内题目：带上我的状态
	probs := []model.ChapterProblem{}
	rows, err := a.db.Query(`SELECT cp.id, p.id, p.display_id, p.title, p.difficulty, cp.ordinal
		FROM chapter_problems cp JOIN problems p ON p.id = cp.problem_id
		WHERE cp.chapter_id = ? ORDER BY cp.ordinal, cp.id`, ch.ID)
	if err != nil {
		a.fail(c, 500, "读取章内题目失败："+err.Error())
		return
	}
	for rows.Next() {
		var p model.ChapterProblem
		if err := rows.Scan(&p.ID, &p.ProblemID, &p.DisplayID, &p.Title, &p.Difficulty, &p.Ordinal); err != nil {
			rows.Close()
			a.fail(c, 500, "读取章内题目失败："+err.Error())
			return
		}
		p.Status = "none"
		probs = append(probs, p)
	}
	rows.Close()

	if u != nil && len(probs) > 0 {
		pidList := make([]int64, 0, len(probs))
		for _, p := range probs {
			pidList = append(pidList, p.ProblemID)
		}
		q := `SELECT problem_id, verdict FROM submissions WHERE user_id = ? AND problem_id IN (` + placeholders(len(pidList)) + `)`
		args := append([]any{u.ID}, toAny(pidList)...)
		srows, err := a.db.Query(q, args...)
		if err == nil {
			ac := map[int64]bool{}
			tried := map[int64]bool{}
			for srows.Next() {
				var pid int64
				var verdict string
				if srows.Scan(&pid, &verdict) == nil {
					tried[pid] = true
					if verdict == "AC" {
						ac[pid] = true
					}
				}
			}
			srows.Close()
			for i := range probs {
				switch {
				case ac[probs[i].ProblemID]:
					probs[i].Status = "ac"
				case tried[probs[i].ProblemID]:
					probs[i].Status = "tried"
				}
			}
		}
	}

	// 前后章导航
	var prev, next *model.Chapter
	for i := range list {
		if list[i].ID != ch.ID {
			continue
		}
		if i > 0 {
			p := list[i-1]
			prev = &p
		}
		if i+1 < len(list) {
			n := list[i+1]
			next = &n
		}
		break
	}

	a.ok(c, gin.H{"chapter": ch, "problems": probs, "prev": prev, "next": next})
}

// ---------- 后台 ----------

func (a *API) adminChapterList(c *gin.Context) {
	rows, err := a.db.Query(`SELECT id, ordinal, grp, title, summary, pass_percent, enabled,
		(SELECT COUNT(*) FROM chapter_problems cp WHERE cp.chapter_id = chapters.id)
		FROM chapters ORDER BY ordinal, id`)
	if err != nil {
		a.fail(c, 500, "读取章节失败："+err.Error())
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var ch model.Chapter
		var pct, enabled, total int
		if err := rows.Scan(&ch.ID, &ch.Ordinal, &ch.Group, &ch.Title, &ch.Summary, &pct, &enabled, &total); err != nil {
			a.fail(c, 500, "读取章节失败："+err.Error())
			return
		}
		out = append(out, gin.H{
			"id": ch.ID, "ordinal": ch.Ordinal, "group": ch.Group, "title": ch.Title,
			"summary": ch.Summary, "passPercent": pct, "enabled": enabled == 1, "total": total,
		})
	}
	a.ok(c, out)
}

func (a *API) adminChapterDetail(c *gin.Context) {
	var ch model.Chapter
	var pct, enabled int
	err := a.db.QueryRow(`SELECT id, ordinal, grp, title, summary, content, pass_percent, enabled FROM chapters WHERE id = ?`, atoi64(c.Param("id"))).
		Scan(&ch.ID, &ch.Ordinal, &ch.Group, &ch.Title, &ch.Summary, &ch.Content, &pct, &enabled)
	if err == sql.ErrNoRows {
		a.fail(c, 404, "章节不存在")
		return
	}
	if err != nil {
		a.fail(c, 500, "读取章节失败："+err.Error())
		return
	}
	ch.PassPercent = pct
	ch.Enabled = enabled == 1

	probs := []model.ChapterProblem{}
	rows, err := a.db.Query(`SELECT cp.id, p.id, p.display_id, p.title, p.difficulty, cp.ordinal
		FROM chapter_problems cp JOIN problems p ON p.id = cp.problem_id
		WHERE cp.chapter_id = ? ORDER BY cp.ordinal, cp.id`, ch.ID)
	if err != nil {
		a.fail(c, 500, "读取章内题目失败："+err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var p model.ChapterProblem
		if rows.Scan(&p.ID, &p.ProblemID, &p.DisplayID, &p.Title, &p.Difficulty, &p.Ordinal) == nil {
			probs = append(probs, p)
		}
	}
	a.ok(c, gin.H{"chapter": ch, "problems": probs})
}

type chapterReq struct {
	Group       string  `json:"group"`
	Title       string  `json:"title"`
	Summary     string  `json:"summary"`
	Content     *string `json:"content"` // nil 表示这次不动正文（后台列表里开关启用时不带大段内容）
	PassPercent int     `json:"passPercent"`
	Enabled     *bool   `json:"enabled"`
}

func (a *API) adminChapterCreate(c *gin.Context) {
	var req chapterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数格式不对")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		a.fail(c, 400, "章节标题不能为空")
		return
	}
	pct := clampPercent(req.PassPercent)
	enabled := 1
	if req.Enabled != nil && !*req.Enabled {
		enabled = 0
	}
	var maxOrd int
	_ = a.db.QueryRow(`SELECT COALESCE(MAX(ordinal),0) FROM chapters`).Scan(&maxOrd)
	body := ""
	if req.Content != nil {
		body = *req.Content
	}
	now := store.Now()
	res, err := a.db.Exec(`INSERT INTO chapters(ordinal, grp, title, summary, content, pass_percent, enabled, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, maxOrd+1, req.Group, strings.TrimSpace(req.Title), req.Summary, body, pct, enabled, now, now)
	if err != nil {
		a.fail(c, 500, "新建章节失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	a.ok(c, gin.H{"id": id})
}

func (a *API) adminChapterUpdate(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var req chapterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数格式不对")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		a.fail(c, 400, "章节标题不能为空")
		return
	}
	enabled := 1
	if req.Enabled != nil && !*req.Enabled {
		enabled = 0
	}
	var err error
	if req.Content == nil {
		// 只改元信息（比如列表里切启用），正文原样保留
		_, err = a.db.Exec(`UPDATE chapters SET grp = ?, title = ?, summary = ?, pass_percent = ?, enabled = ?, updated_at = ? WHERE id = ?`,
			req.Group, strings.TrimSpace(req.Title), req.Summary, clampPercent(req.PassPercent), enabled, store.Now(), id)
	} else {
		_, err = a.db.Exec(`UPDATE chapters SET grp = ?, title = ?, summary = ?, content = ?, pass_percent = ?, enabled = ?, updated_at = ? WHERE id = ?`,
			req.Group, strings.TrimSpace(req.Title), req.Summary, *req.Content, clampPercent(req.PassPercent), enabled, store.Now(), id)
	}
	if err != nil {
		a.fail(c, 500, "保存章节失败："+err.Error())
		return
	}
	a.ok(c, gin.H{"id": id})
}

func (a *API) adminChapterDelete(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.db.Exec(`DELETE FROM chapter_problems WHERE chapter_id = ?`, id); err != nil {
		a.fail(c, 500, "删除章节失败："+err.Error())
		return
	}
	if _, err := a.db.Exec(`DELETE FROM chapters WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除章节失败："+err.Error())
		return
	}
	a.ok(c, gin.H{"deleted": id})
}

// adminChapterReorder 传整串章节 id，按数组顺序重排 ordinal
func (a *API) adminChapterReorder(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		a.fail(c, 400, "参数格式不对")
		return
	}
	now := store.Now()
	tx, err := a.db.Begin()
	if err != nil {
		a.fail(c, 500, "排序失败："+err.Error())
		return
	}
	for i, id := range req.IDs {
		if _, err := tx.Exec(`UPDATE chapters SET ordinal = ?, updated_at = ? WHERE id = ?`, i+1, now, id); err != nil {
			tx.Rollback()
			a.fail(c, 500, "排序失败："+err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		a.fail(c, 500, "排序失败："+err.Error())
		return
	}
	a.ok(c, gin.H{"count": len(req.IDs)})
}

// adminChapterProblems 整体替换章内题目与顺序
func (a *API) adminChapterProblems(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var req struct {
		ProblemIDs []int64 `json:"problemIds"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数格式不对")
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		a.fail(c, 500, "保存题目失败："+err.Error())
		return
	}
	if _, err := tx.Exec(`DELETE FROM chapter_problems WHERE chapter_id = ?`, id); err != nil {
		tx.Rollback()
		a.fail(c, 500, "保存题目失败："+err.Error())
		return
	}
	seen := map[int64]bool{}
	ord := 0
	for _, pid := range req.ProblemIDs {
		if pid <= 0 || seen[pid] {
			continue
		}
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM problems WHERE id = ?`, pid).Scan(&exists); err != nil || exists == 0 {
			continue
		}
		seen[pid] = true
		ord++
		if _, err := tx.Exec(`INSERT INTO chapter_problems(chapter_id, problem_id, ordinal) VALUES(?,?,?)`, id, pid, ord); err != nil {
			tx.Rollback()
			a.fail(c, 500, "保存题目失败："+err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		a.fail(c, 500, "保存题目失败："+err.Error())
		return
	}
	a.ok(c, gin.H{"count": ord})
}

func clampPercent(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

package api

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

type problemScanner interface {
	Scan(dest ...any) error
}

const problemColumns = `id, display_id, title, difficulty, COALESCE(background,''), description, input_format, output_format, hint,
	samples, time_limit_ms, memory_limit_mb, judge_mode, checker_lang, checker_source,
	case_count, submit_count, accept_count, is_public, visibility, owner_user_id, owner_team_id, created_at`

func scanProblem(s problemScanner) (*model.Problem, error) {
	p := &model.Problem{}
	var samples string
	var isPublic int
	err := s.Scan(&p.ID, &p.DisplayID, &p.Title, &p.Difficulty, &p.Background, &p.Description, &p.InputFormat, &p.OutputFormat, &p.Hint,
		&samples, &p.TimeLimitMs, &p.MemoryLimitMb, &p.JudgeMode, &p.CheckerLang, &p.CheckerSource,
		&p.CaseCount, &p.SubmitCount, &p.AcceptCount, &isPublic, &p.Visibility, &p.OwnerUserID, &p.OwnerTeamID, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	p.IsPublic = isPublic == 1
	if p.Visibility == "" {
		p.Visibility = "public"
	}
	p.Samples = []model.Sample{}
	if strings.TrimSpace(samples) != "" {
		_ = json.Unmarshal([]byte(samples), &p.Samples)
	}
	p.Tags = []model.Tag{}
	p.MyStatus = "none"
	return p, nil
}

// problemBriefColumns 列表接口用的轻列：不带题面正文、样例、checker 源码这些大字段
const problemBriefColumns = `id, display_id, title, difficulty, time_limit_ms, memory_limit_mb, judge_mode, checker_lang,
	case_count, submit_count, accept_count, is_public, visibility, owner_user_id, owner_team_id, created_at`

func scanProblemBrief(s problemScanner) (*model.Problem, error) {
	p := &model.Problem{}
	var isPublic int
	err := s.Scan(&p.ID, &p.DisplayID, &p.Title, &p.Difficulty, &p.TimeLimitMs, &p.MemoryLimitMb, &p.JudgeMode, &p.CheckerLang,
		&p.CaseCount, &p.SubmitCount, &p.AcceptCount, &isPublic, &p.Visibility, &p.OwnerUserID, &p.OwnerTeamID, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	p.IsPublic = isPublic == 1
	if p.Visibility == "" {
		p.Visibility = "public"
	}
	p.Samples = []model.Sample{}
	p.Tags = []model.Tag{}
	p.MyStatus = "none"
	return p, nil
}

func (a *API) invalidateTagCache() {
	a.tagMu.Lock()
	a.tagAt = time.Time{}
	a.tagMu.Unlock()
}

func (a *API) loadProblem(displayID string) (*model.Problem, error) {
	key := strings.TrimSpace(displayID)
	row := a.db.QueryRow(`SELECT `+problemColumns+` FROM problems WHERE display_id = ?`, key)
	p, err := scanProblem(row)
	if err == nil {
		a.attachTags(p)
		return p, nil
	}
	// 兼容「内部 id 当题号」的地址（/problems/1）：列表链接给的是 display_id，
	// 但手改 URL、旧书签、外部脚本常给数字 id，之前会直接 404、页面还像没反应。
	if id, cErr := strconv.ParseInt(key, 10, 64); cErr == nil && id > 0 {
		row = a.db.QueryRow(`SELECT `+problemColumns+` FROM problems WHERE id = ?`, id)
		if p2, e2 := scanProblem(row); e2 == nil {
			a.attachTags(p2)
			return p2, nil
		}
	}
	return nil, err
}

func (a *API) attachTags(p *model.Problem) {
	rows, err := a.db.Query(`SELECT t.id, t.name, t.category, t.color
		FROM tags t JOIN problem_tags pt ON pt.tag_id = t.id
		WHERE pt.problem_id = ? ORDER BY t.id`, p.ID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.Color); err == nil {
			p.Tags = append(p.Tags, t)
		}
	}
}

func (a *API) attachMyStatus(p *model.Problem, userID int64) {
	if userID == 0 {
		return
	}
	var status string
	err := a.db.QueryRow(`SELECT status FROM user_problem_status WHERE user_id = ? AND problem_id = ?`, userID, p.ID).Scan(&status)
	if err == nil {
		p.MyStatus = status
	}
}

// attachTagsBatch 一次查询给一页题目补标签，替掉逐题 N+1
func (a *API) attachTagsBatch(list []model.Problem) {
	if len(list) == 0 {
		return
	}
	args := make([]any, 0, len(list))
	for i := range list {
		args = append(args, list[i].ID)
	}
	rows, err := a.db.Query(`SELECT pt.problem_id, t.id, t.name, t.category, t.color
		FROM problem_tags pt JOIN tags t ON t.id = pt.tag_id
		WHERE pt.problem_id IN (`+placeholders(len(list))+`) ORDER BY t.id`, args...)
	if err != nil {
		return
	}
	defer rows.Close()
	byProblem := make(map[int64][]model.Tag, len(list))
	for rows.Next() {
		var pid int64
		var t model.Tag
		if err := rows.Scan(&pid, &t.ID, &t.Name, &t.Category, &t.Color); err == nil {
			byProblem[pid] = append(byProblem[pid], t)
		}
	}
	for i := range list {
		if tags, ok := byProblem[list[i].ID]; ok {
			list[i].Tags = tags
		}
	}
}

// attachMyStatusBatch 一次查询给一页题目补「我做到哪了」
func (a *API) attachMyStatusBatch(list []model.Problem, userID int64) {
	if userID == 0 || len(list) == 0 {
		return
	}
	args := make([]any, 0, len(list)+1)
	args = append(args, userID)
	for i := range list {
		args = append(args, list[i].ID)
	}
	rows, err := a.db.Query(`SELECT problem_id, status FROM user_problem_status
		WHERE user_id = ? AND problem_id IN (`+placeholders(len(list))+`)`, args...)
	if err != nil {
		return
	}
	defer rows.Close()
	status := make(map[int64]string, len(list))
	for rows.Next() {
		var pid int64
		var st string
		if err := rows.Scan(&pid, &st); err == nil {
			status[pid] = st
		}
	}
	for i := range list {
		if st, ok := status[list[i].ID]; ok {
			list[i].MyStatus = st
		}
	}
}

func (a *API) tagList(c *gin.Context) {
	// 按热度排序：用得多的标签（动态规划、模拟……）排前面，年份这类冷门标签沉底
	a.tagMu.Lock()
	if a.tagCache != nil && time.Since(a.tagAt) < 5*time.Second {
		cached := a.tagCache
		a.tagMu.Unlock()
		a.ok(c, cached)
		return
	}
	a.tagMu.Unlock()

	rows, err := a.db.Query(`SELECT t.id, t.name, t.category, t.color, COUNT(pt.problem_id) AS cnt
		FROM tags t LEFT JOIN problem_tags pt ON pt.tag_id = t.id
		GROUP BY t.id ORDER BY cnt DESC, t.id`)
	if err != nil {
		a.fail(c, 500, "读取标签失败")
		return
	}
	defer rows.Close()

	list := make([]model.Tag, 0, 64)
	for rows.Next() {
		var t model.Tag
		var cnt int
		if err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.Color, &cnt); err == nil {
			list = append(list, t)
		}
	}
	a.tagMu.Lock()
	a.tagCache, a.tagAt = list, time.Now()
	a.tagMu.Unlock()
	a.ok(c, list)
}

func (a *API) problemList(c *gin.Context) {
	u := a.currentUser(c)
	page, pageSize, offset := pagination(c, 20)

	// 先把已经赛完的赛时题放回原处，再查列表
	a.releaseFinishedContestProblems()

	where := []string{"1=1"}
	args := []any{}

	// 可见性：public 全见 / private 归属者 / contest 只有赛时且报名者
	// 题库列表是「公开题库」，个人题和团队题回各自的题库里看，不混进来
	vc, vargs := a.visibleProblemCond("p", u)
	where = append(where, vc, "p.visibility <> 'private'",
		"p.display_id NOT GLOB 'U[0-9]*'", "p.display_id NOT GLOB 'T[0-9]*'")
	args = append(args, vargs...)
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		where = append(where, "(p.title LIKE ? OR p.display_id LIKE ?)")
		args = append(args, "%"+kw+"%", "%"+kw+"%")
	}
	if d := c.Query("difficulty"); d != "" {
		where = append(where, "p.difficulty = ?")
		args = append(args, atoiDefault(d, 0))
	}
	if tags := c.Query("tagIds"); tags != "" {
		ids := strings.Split(tags, ",")
		ph := []string{}
		for _, id := range ids {
			if strings.TrimSpace(id) != "" {
				ph = append(ph, "?")
				args = append(args, atoi64(strings.TrimSpace(id)))
			}
		}
		if len(ph) > 0 {
			where = append(where, "EXISTS (SELECT 1 FROM problem_tags pt WHERE pt.problem_id = p.id AND pt.tag_id IN ("+strings.Join(ph, ",")+"))")
		}
	}
	if u != nil {
		switch c.Query("status") {
		case "solved":
			where = append(where, "EXISTS (SELECT 1 FROM user_problem_status st WHERE st.user_id = ? AND st.problem_id = p.id AND st.status = 'solved')")
			args = append(args, u.ID)
		case "attempted":
			where = append(where, "EXISTS (SELECT 1 FROM user_problem_status st WHERE st.user_id = ? AND st.problem_id = p.id AND st.status = 'attempted')")
			args = append(args, u.ID)
		case "todo":
			where = append(where, "NOT EXISTS (SELECT 1 FROM user_problem_status st WHERE st.user_id = ? AND st.problem_id = p.id)")
			args = append(args, u.ID)
		}
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM problems p WHERE `+cond, args...).Scan(&total); err != nil {
		a.fail(c, 500, "查询题目失败："+err.Error())
		return
	}

	qargs := append(append([]any{}, args...), pageSize, offset)
	rows, err := a.db.Query(`SELECT `+problemBriefColumns+` FROM problems p WHERE `+cond+` ORDER BY p.id ASC LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		a.fail(c, 500, "查询题目失败："+err.Error())
		return
	}
	list := make([]model.Problem, 0, pageSize)
	for rows.Next() {
		p, err := scanProblemBrief(rows)
		if err != nil {
			rows.Close()
			a.fail(c, 500, "读取题目失败")
			return
		}
		list = append(list, *p)
	}
	rows.Close()

	// 结果集关掉之后再批量补标签/状态/收藏，避免逐题 N+1
	a.attachTagsBatch(list)
	if u != nil {
		a.attachMyStatusBatch(list, u.ID)
		a.attachMyFavorites(list, u.ID)
	}
	a.paged(c, list, total, page, pageSize)
}

func (a *API) problemDetail(c *gin.Context) {
	u := a.currentUser(c)
	a.releaseFinishedContestProblems()
	p, err := a.loadProblem(c.Param("displayId"))
	if err != nil {
		if err == sql.ErrNoRows {
			a.fail(c, 404, "题目不存在")
			return
		}
		a.fail(c, 404, "题目不存在")
		return
	}
	if !a.canSeeProblem(p, u) {
		// 赛时题对没有比赛资格的人，按“不存在”处理，别泄露题面
		if p.Visibility == "contest" {
			a.fail(c, 404, "题目不存在")
			return
		}
		a.fail(c, 403, "题目不可见")
		return
	}
	// 比赛进行中：这道题处于赛事状态，只有报名那场比赛的人能看
	if l := a.contestLockedFor(p.ID, u); l != nil {
		a.fail(c, 403, "这道题正在「"+l.ContestName+"」比赛中，报名后才能查看")
		return
	}
	if u != nil {
		a.attachMyStatus(p, u.ID)
		a.attachMyFavorite(p, u.ID)
	}
	// 这道题正挂在某场进行中的比赛里：比赛中不给看题解，赛后自动放开
	if name := a.activeContestOf(p.ID); name != "" {
		p.InContest = true
	}
	a.ok(c, p)
}

// activeContestOf 返回包含该题、且此刻正在进行的比赛名（没有就返回空）。
func (a *API) activeContestOf(problemID int64) string {
	now := store.Now()
	var name string
	_ = a.db.QueryRow(`SELECT c.title FROM contest_problems cp JOIN contests c ON c.id = cp.contest_id
		WHERE cp.problem_id = ? AND c.start_time <= ? AND c.end_time >= ? LIMIT 1`, problemID, now, now).Scan(&name)
	return name
}

func (a *API) problemStats(c *gin.Context) {
	p, err := a.loadProblem(c.Param("displayId"))
	if err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}

	verdictCount := map[string]int{}
	var avgTime sql.NullFloat64
	rows, err := a.db.Query(`SELECT verdict, COUNT(*), COALESCE(AVG(CASE WHEN verdict = 'AC' THEN time_used_ms END), 0)
		FROM submissions WHERE problem_id = ? GROUP BY verdict`, p.ID)
	if err == nil {
		for rows.Next() {
			var v string
			var n int
			var avg float64
			if err := rows.Scan(&v, &n, &avg); err == nil {
				verdictCount[v] = n
				if v == "AC" {
					avgTime = sql.NullFloat64{Float64: avg, Valid: true}
				}
			}
		}
		rows.Close()
	}

	acceptRate := 0.0
	if p.SubmitCount > 0 {
		acceptRate = float64(p.AcceptCount) / float64(p.SubmitCount)
	}

	a.ok(c, gin.H{
		"submitCount":  p.SubmitCount,
		"acceptCount":  p.AcceptCount,
		"acceptRate":   acceptRate,
		"verdictCount": verdictCount,
		"avgTimeMs":    int(avgTime.Float64),
	})
}

// releaseFinishedContestProblems 比赛结束后把赛时题放回原处：公共题回公开题库，个人/团队题回私有。
// 只处理「确实挂过比赛、且所有比赛都已结束」的题；手动设成赛时可见但还没排进比赛的题保持不动。
func (a *API) releaseFinishedContestProblems() {
	now := store.Now()
	// 先用只读 EXISTS 判断有没有要释放的题，避免每次读列表都抢写锁跑一遍 UPDATE
	var pending int
	if err := a.db.QueryRow(`SELECT EXISTS (
		SELECT 1 FROM problems p
		WHERE p.visibility = 'contest'
		  AND EXISTS (SELECT 1 FROM contest_problems cp WHERE cp.problem_id = p.id)
		  AND NOT EXISTS (SELECT 1 FROM contest_problems cp JOIN contests c ON c.id = cp.contest_id
			WHERE cp.problem_id = p.id AND c.end_time >= ?))`, now).Scan(&pending); err != nil || pending == 0 {
		return
	}
	_, _ = a.db.Exec(`UPDATE problems SET visibility = CASE
			WHEN owner_team_id > 0 OR owner_user_id > 0 THEN 'private' ELSE 'public' END
		WHERE visibility = 'contest'
		  AND EXISTS (SELECT 1 FROM contest_problems cp WHERE cp.problem_id = problems.id)
		  AND NOT EXISTS (SELECT 1 FROM contest_problems cp JOIN contests c ON c.id = cp.contest_id
			WHERE cp.problem_id = problems.id AND c.end_time >= ?)`, now)
}

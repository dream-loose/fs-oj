package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

/* ============================ 团队空间 ============================
   私有题目 / 私有题单 / 私有比赛：owner_team_id = 0 表示公共资源。
   可见性规则统一走 ownerCond：公共的 + 我已加入团队的。
   写操作要求 team owner/admin（系统管理员也能管，方便排查）。
================================================================= */

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

// myTeamIDs 我加入的团队
func (a *API) myTeamIDs(userID int64) []int64 {
	rows, err := a.db.Query(`SELECT team_id FROM team_members WHERE user_id = ?`, userID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]int64, 0, 4)
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}

// ownerCond 资源可见性条件；alias 是表别名，如 "p"
func (a *API) ownerCond(alias string, u *model.User) (string, []any) {
	pub := alias + ".owner_team_id = 0"
	if u == nil {
		return pub, nil
	}
	if u.Role == "admin" {
		return "1=1", nil
	}
	ids := a.myTeamIDs(u.ID)
	if len(ids) == 0 {
		return pub, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return "(" + pub + " OR " + alias + ".owner_team_id IN (" + placeholders(len(ids)) + "))", args
}

// teamAccess 我在团队里的角色；系统管理员视作 owner
func (a *API) teamAccess(teamID int64, u *model.User) string {
	if u == nil || teamID == 0 {
		return ""
	}
	if u.Role == "admin" {
		return "owner"
	}
	return a.roleInTeam(teamID, u.ID)
}

func (a *API) requireTeamMember(c *gin.Context, teamID int64) (*model.User, bool) {
	u := a.currentUser(c)
	if a.teamAccess(teamID, u) == "" {
		a.fail(c, 403, "你不在这个团队里")
		return nil, false
	}
	return u, true
}

func (a *API) requireTeamAdmin(c *gin.Context, teamID int64) (*model.User, bool) {
	u := a.currentUser(c)
	if !canManage(a.teamAccess(teamID, u)) {
		a.fail(c, 403, "只有团长或管理员能操作")
		return nil, false
	}
	return u, true
}

// teamProblemGuard 校验 :pid 属于团队 :id，然后把参数 id 换成题目 id，
// 这样后台那套「测试点 / checker / 重测 / 导出」的 handler 可以原样复用。
func (a *API) teamProblemGuard(c *gin.Context, needAdmin bool) bool {
	teamID := atoi64(c.Param("id"))
	pid := atoi64(c.Param("pid"))
	u := a.currentUser(c)
	role := a.teamAccess(teamID, u)
	if role == "" {
		a.fail(c, 403, "你不在这个团队里")
		return false
	}
	if needAdmin && !canManage(role) {
		a.fail(c, 403, "只有团长或管理员能改题目")
		return false
	}
	var owner int64
	if err := a.db.QueryRow(`SELECT owner_team_id FROM problems WHERE id = ?`, pid).Scan(&owner); err != nil || owner != teamID {
		a.fail(c, 404, "题目不存在")
		return false
	}
	for i := range c.Params {
		if c.Params[i].Key == "id" {
			c.Params[i].Value = fmt.Sprint(pid)
		}
	}
	return true
}

const (
	guardMember = false
	guardAdmin  = true
)

// teamTestdata 把团队路由的 :pid 换成后台 handler 认的 :id 再交给它，
// 顺带把 :vid 映射成 :version，省得测试点那套逻辑抄两遍。
func (a *API) teamTestdata(needAdmin bool, h gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !a.teamProblemGuard(c, needAdmin) {
			return
		}
		if v := c.Param("vid"); v != "" {
			c.Params = append(c.Params, gin.Param{Key: "version", Value: v})
		}
		h(c)
	}
}

/* --------------------------- 团队题目 --------------------------- */

func (a *API) teamProblemList(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamMember(c, teamID); !ok {
		return
	}
	rows, err := a.db.Query(`SELECT `+problemColumns+` FROM problems WHERE owner_team_id = ? ORDER BY id ASC`, teamID)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	list := make([]model.Problem, 0, 8)
	for rows.Next() {
		p, err := scanProblem(rows)
		if err != nil {
			continue
		}
		list = append(list, *p)
	}
	rows.Close()
	for i := range list {
		a.attachTags(&list[i])
	}
	a.ok(c, list)
}

func (a *API) teamProblemCreate(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	var req problemPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		a.fail(c, 400, "请填写题目标题")
		return
	}
	vis := req.Visibility
	if vis != "public" && vis != "private" && vis != "contest" {
		vis = "private"
	}
	p, err := a.insertProblem(req, teamID, 0, vis)
	if err != nil {
		a.fail(c, 500, "创建题目失败："+err.Error())
		return
	}
	a.ok(c, p)
}

// insertProblem 建题；ownerTeamID > 0 时是团队私有题（is_public 固定 0，靠团队关系可见）
func (a *API) insertProblem(req problemPayload, ownerTeamID, ownerUserID int64, visibility string) (*model.Problem, error) {
	if req.TimeLimitMs <= 0 {
		req.TimeLimitMs = 1000
	}
	if req.MemoryLimitMb <= 0 {
		req.MemoryLimitMb = 256
	}
	if req.Difficulty < 1 || req.Difficulty > 7 {
		req.Difficulty = 1
	}
	if req.JudgeMode != "spj" {
		req.JudgeMode = "normal"
	}
	// 三态可见性：显式传的优先，否则按归属推断（团队/个人默认私有）
	if visibility != "public" && visibility != "private" && visibility != "contest" {
		visibility = "public"
		if ownerTeamID > 0 || ownerUserID > 0 {
			visibility = "private"
		} else if req.IsPublic != nil && !*req.IsPublic {
			visibility = "private"
		}
	}
	isPublic := 0
	if visibility == "public" {
		isPublic = 1
	}
	samples, _ := json.Marshal(req.Samples)
	if req.Samples == nil {
		samples = []byte("[]")
	}
	now := store.Now()
	bg := ""
	if req.Background != nil {
		bg = *req.Background
	}
	// 发号看归属：个人题 U、团队题 T、公共题 P
	prefix := "P"
	if ownerTeamID > 0 {
		prefix = "T"
	} else if ownerUserID > 0 {
		prefix = "U"
	}
	res, err := a.db.Exec(`INSERT INTO problems(display_id, title, difficulty, background, description, input_format, output_format, hint,
			samples, time_limit_ms, memory_limit_mb, judge_mode, case_count, submit_count, accept_count, is_public, visibility, owner_team_id, owner_user_id, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,0,0,0,?,?,?,?,?,?)`,
		a.nextDisplayID(prefix), strings.TrimSpace(req.Title), req.Difficulty, bg, req.Description, req.InputFormat, req.OutputFormat,
		req.Hint, string(samples), req.TimeLimitMs, req.MemoryLimitMb, req.JudgeMode, isPublic, visibility, ownerTeamID, ownerUserID, now, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	a.replaceProblemTags(id, req.TagIDs)
	return a.problemByID(id)
}

// teamProblemCopy 把一道（公共或本团队的）题连带标签、测试点复制成团队私有题
func (a *API) teamProblemCopy(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	var req struct {
		ProblemID int64 `json:"problemId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ProblemID == 0 {
		a.fail(c, 400, "请选择要复制的题目")
		return
	}
	src, err := a.problemByID(req.ProblemID)
	if err != nil {
		a.fail(c, 404, "原题不存在")
		return
	}
	if src.OwnerTeamID != 0 && src.OwnerTeamID != teamID {
		a.fail(c, 403, "这道题属于别的团队")
		return
	}
	samples, _ := json.Marshal(src.Samples)
	now := store.Now()
	res, err := a.db.Exec(`INSERT INTO problems(display_id, title, difficulty, background, description, input_format, output_format, hint,
			samples, time_limit_ms, memory_limit_mb, judge_mode, checker_lang, checker_source, case_count, submit_count, accept_count, is_public, visibility, owner_team_id, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,0,0,0,0,'private',?,?,?)`,
		a.nextDisplayID("T"), src.Title, src.Difficulty, src.Background, src.Description, src.InputFormat, src.OutputFormat, src.Hint,
		string(samples), src.TimeLimitMs, src.MemoryLimitMb, src.JudgeMode, src.CheckerLang, src.CheckerSource, teamID, now, now)
	if err != nil {
		a.fail(c, 500, "复制失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	if _, err := a.db.Exec(`INSERT INTO problem_tags(problem_id, tag_id) SELECT ?, tag_id FROM problem_tags WHERE problem_id = ?`, id, src.ID); err != nil {
		_ = err
	}
	// 测试点：把最新一版的用例整份搬过来
	if cases, err := a.latestCases(src.ID); err == nil && len(cases) > 0 {
		_, _ = a.storeTestdata(id, cases)
	}
	p, _ := a.problemByID(id)
	a.ok(c, p)
}

// latestCases 读某题最新一版的测试点，转成可回写的 payload
func (a *API) latestCases(problemID int64) ([]testCasePayload, error) {
	var vid int64
	if err := a.db.QueryRow(`SELECT id FROM testdata_versions WHERE problem_id = ? ORDER BY version DESC LIMIT 1`, problemID).Scan(&vid); err != nil {
		return nil, err
	}
	rows, err := a.db.Query(`SELECT name, input_data, output_data FROM testdata_cases WHERE version_id = ? ORDER BY idx`, vid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]testCasePayload, 0, 8)
	for rows.Next() {
		var c testCasePayload
		if rows.Scan(&c.Name, &c.Input, &c.Output) == nil {
			out = append(out, c)
		}
	}
	return out, nil
}

func (a *API) teamProblemUpdate(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	pid := atoi64(c.Param("pid"))
	var req problemPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	sets := []string{}
	args := []any{}
	if strings.TrimSpace(req.Title) != "" {
		sets = append(sets, "title = ?")
		args = append(args, strings.TrimSpace(req.Title))
	}
	if req.Difficulty > 0 {
		sets = append(sets, "difficulty = ?")
		args = append(args, req.Difficulty)
	}
	sets = append(sets, "description = ?", "input_format = ?", "output_format = ?", "hint = ?")
	args = append(args, req.Description, req.InputFormat, req.OutputFormat, req.Hint)
	if req.Samples != nil {
		b, _ := json.Marshal(req.Samples)
		sets = append(sets, "samples = ?")
		args = append(args, string(b))
	}
	if req.TimeLimitMs > 0 {
		sets = append(sets, "time_limit_ms = ?")
		args = append(args, req.TimeLimitMs)
	}
	if req.MemoryLimitMb > 0 {
		sets = append(sets, "memory_limit_mb = ?")
		args = append(args, req.MemoryLimitMb)
	}
	if req.JudgeMode == "spj" || req.JudgeMode == "normal" {
		sets = append(sets, "judge_mode = ?")
		args = append(args, req.JudgeMode)
	}
	sets = append(sets, "updated_at = ?")
	args = append(args, store.Now(), pid, teamID)
	if _, err := a.db.Exec(`UPDATE problems SET `+strings.Join(sets, ", ")+` WHERE id = ? AND owner_team_id = ?`, args...); err != nil {
		a.fail(c, 500, "保存失败："+err.Error())
		return
	}
	if req.TagIDs != nil {
		a.replaceProblemTags(pid, req.TagIDs)
	}
	p, _ := a.problemByID(pid)
	a.ok(c, p)
}

func (a *API) teamProblemDelete(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	pid := atoi64(c.Param("pid"))
	var subs int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE problem_id = ?`, pid).Scan(&subs)
	if subs > 0 {
		a.fail(c, 400, "这道题已经有提交记录，不能删除（可以把题面改成「已停用」）")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM problems WHERE id = ? AND owner_team_id = ?`, pid, teamID); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, gin.H{"deleted": true})
}

/* --------------------------- 团队题单 --------------------------- */

func (a *API) teamTrainingList(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	u, ok := a.requireTeamMember(c, teamID)
	if !ok {
		return
	}
	rows, err := a.db.Query(`
		SELECT t.id, t.slug, t.title, t.intro, t.accent, t.sort, t.is_public,
		       (SELECT COUNT(*) FROM training_items ti WHERE ti.list_id = t.id) AS total,
		       (SELECT COUNT(*) FROM training_items ti
		          JOIN user_problem_status ups ON ups.problem_id = ti.problem_id AND ups.user_id = ? AND ups.status = 'solved'
		         WHERE ti.list_id = t.id) AS solved,
		       t.owner_team_id, COALESCE(tm.name, '')
		FROM training_lists t LEFT JOIN teams tm ON tm.id = t.owner_team_id
		WHERE t.owner_team_id = ? AND t.kind <> 'assignment'
		ORDER BY t.sort, t.id`, u.ID, teamID)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()
	list := make([]trainingList, 0, 8)
	for rows.Next() {
		var t trainingList
		var pub int
		if rows.Scan(&t.ID, &t.Slug, &t.Title, &t.Intro, &t.Accent, &t.Sort, &pub,
			&t.Total, &t.Solved, &t.OwnerTeamID, &t.TeamName) == nil {
			t.IsPublic = pub == 1
			t.Visibility = listVisibility(t.OwnerTeamID, t.IsPublic)
			list = append(list, t)
		}
	}
	a.ok(c, list)
}

func (a *API) teamTrainingCreate(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	var req trainingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		a.fail(c, 400, "标题不能为空")
		return
	}
	accent := strings.TrimSpace(req.Accent)
	if accent == "" {
		accent = "#0f8a58"
	}
	slug := a.uniqueTrainingSlug(fmt.Sprintf("t%d-%d", teamID, time.Now().Unix()%100000))
	// 默认「仅团队可见」，队长想公开得显式打勾
	pub := 0
	if req.IsPublic != nil && *req.IsPublic {
		pub = 1
	}
	res, err := a.db.Exec(`INSERT INTO training_lists(slug, title, intro, accent, sort, is_public, owner_team_id, kind, created_at)
		VALUES(?,?,?,?,?,?,?, 'normal', ?)`, slug, req.Title, strings.TrimSpace(req.Intro), accent, req.Sort, pub, teamID, nowString())
	if err != nil {
		a.fail(c, 500, "创建失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	t, _ := a.loadTraining(id)
	a.ok(c, t)
}

func (a *API) uniqueTrainingSlug(base string) string {
	slug := base
	for i := 0; i < 50; i++ {
		var n int
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM training_lists WHERE slug = ?`, slug).Scan(&n)
		if n == 0 {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", base, i+2)
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano()%10000)
}

func (a *API) teamTrainingUpdate(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	tid := atoi64(c.Param("tid"))
	var owner int64
	if err := a.db.QueryRow(`SELECT owner_team_id FROM training_lists WHERE id = ?`, tid).Scan(&owner); err != nil || owner != teamID {
		a.fail(c, 404, "题单不存在")
		return
	}
	for i := range c.Params {
		if c.Params[i].Key == "id" {
			c.Params[i].Value = fmt.Sprint(tid)
		}
	}
	a.adminTrainingUpdate(c)
}

func (a *API) teamTrainingDelete(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	tid := atoi64(c.Param("tid"))
	if _, err := a.db.Exec(`DELETE FROM training_lists WHERE id = ? AND owner_team_id = ?`, tid, teamID); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, true)
}

func (a *API) teamTrainingItems(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	tid := atoi64(c.Param("tid"))
	var owner int64
	if err := a.db.QueryRow(`SELECT owner_team_id FROM training_lists WHERE id = ?`, tid).Scan(&owner); err != nil || owner != teamID {
		a.fail(c, 404, "题单不存在")
		return
	}
	for i := range c.Params {
		if c.Params[i].Key == "id" {
			c.Params[i].Value = fmt.Sprint(tid)
		}
	}
	a.adminTrainingItems(c)
}

/* --------------------------- 团队比赛 --------------------------- */

func (a *API) teamContestList(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamMember(c, teamID); !ok {
		return
	}
	rows, err := a.db.Query(`SELECT c.id, c.title, c.description, c.rule, c.start_time, c.end_time, c.freeze_minutes,
		COALESCE((SELECT r.status FROM contest_requests r WHERE r.contest_id = c.id ORDER BY r.id DESC LIMIT 1),'')
		FROM contests c WHERE c.owner_team_id = ? ORDER BY c.start_time DESC`, teamID)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()
	list := make([]model.Contest, 0, 8)
	for rows.Next() {
		ct := model.Contest{}
		if rows.Scan(&ct.ID, &ct.Title, &ct.Description, &ct.Rule, &ct.StartTime, &ct.EndTime, &ct.FreezeMinutes, &ct.ReqStatus) == nil {
			ct.Status = contestStatus(ct.StartTime, ct.EndTime)
			list = append(list, ct)
		}
	}
	rows.Close()
	ids := make([]int64, 0, len(list))
	for _, c := range list {
		ids = append(ids, c.ID)
	}
	if len(ids) > 0 {
		a.attachContestCounts(list)
	}
	a.ok(c, list)
}

// attachContestCounts 补比赛题数与参赛人数
func (a *API) attachContestCounts(list []model.Contest) {
	for i := range list {
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_problems WHERE contest_id = ?`, list[i].ID).Scan(&list[i].ProblemCount)
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_participants WHERE contest_id = ?`, list[i].ID).Scan(&list[i].ParticipantCount)
	}
}

func (a *API) teamContestCreate(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	var req contestPayload
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		a.fail(c, 400, "请填写比赛名称")
		return
	}
	if req.Rule != "OI" {
		req.Rule = "ACM"
	}
	if req.StartTime == "" || req.EndTime == "" {
		a.fail(c, 400, "请填写开始与结束时间")
		return
	}
	if req.FreezeMinutes < 0 {
		req.FreezeMinutes = 0
	}
	// 团队比赛的题只能来自本团队题库（或团长本人的个人题库）
	for _, pid := range req.ProblemIDs {
		var owner int64
		if err := a.db.QueryRow(`SELECT owner_team_id FROM problems WHERE id = ?`, pid).Scan(&owner); err != nil {
			a.fail(c, 400, fmt.Sprintf("题目 %d 不存在", pid))
			return
		}
		if owner != teamID {
			a.fail(c, 400, "团队比赛只能用本团队题库里的题，公共题请先复制进团队题库")
			return
		}
	}
	res, err := a.db.Exec(`INSERT INTO contests(title, description, rule, start_time, end_time, freeze_minutes, rated, div, owner_team_id, created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, strings.TrimSpace(req.Title), req.Description, req.Rule, normTime(req.StartTime), normTime(req.EndTime), req.FreezeMinutes, 0, normDiv(req.Div), teamID, store.Now())
	if err != nil {
		a.fail(c, 500, "创建失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	a.assignContestProblems(id, req.ProblemIDs, req.Scores)
	ct, _ := a.loadContest(id)
	a.ok(c, ct)
}

func (a *API) teamContestUpdate(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	cid := atoi64(c.Param("cid"))
	var owner int64
	if err := a.db.QueryRow(`SELECT owner_team_id FROM contests WHERE id = ?`, cid).Scan(&owner); err != nil || owner != teamID {
		a.fail(c, 404, "比赛不存在")
		return
	}
	for i := range c.Params {
		if c.Params[i].Key == "id" {
			c.Params[i].Value = fmt.Sprint(cid)
		}
	}
	a.adminUpdateContest(c)
}

func (a *API) teamContestDelete(c *gin.Context) {
	teamID := atoi64(c.Param("id"))
	if _, ok := a.requireTeamAdmin(c, teamID); !ok {
		return
	}
	cid := atoi64(c.Param("cid"))
	if _, err := a.db.Exec(`DELETE FROM contests WHERE id = ? AND owner_team_id = ?`, cid, teamID); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, true)
}

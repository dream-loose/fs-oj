package api

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/judge"
	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

/* ----------------------------- 题目管理 ----------------------------- */

func (a *API) adminProblemList(c *gin.Context) {
	page, pageSize, offset := pagination(c, 20)
	where := []string{"1=1"}
	args := []any{}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		where = append(where, "(title LIKE ? OR display_id LIKE ?)")
		args = append(args, "%"+kw+"%", "%"+kw+"%")
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM problems WHERE `+cond, args...).Scan(&total); err != nil {
		a.fail(c, 500, "查询题目失败")
		return
	}

	qargs := append(append([]any{}, args...), pageSize, offset)
	rows, err := a.db.Query(`SELECT `+problemColumns+` FROM problems WHERE `+cond+` ORDER BY id ASC LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		a.fail(c, 500, "查询题目失败")
		return
	}
	defer rows.Close()

	list := make([]model.Problem, 0, pageSize)
	for rows.Next() {
		p, err := scanProblem(rows)
		if err != nil {
			a.fail(c, 500, "读取题目失败")
			return
		}
		a.attachTags(p)
		list = append(list, *p)
	}
	a.paged(c, list, total, page, pageSize)
}

type problemPayload struct {
	Title         string         `json:"title"`
	Difficulty    int            `json:"difficulty"`
	Background    *string        `json:"background"`
	Description   string         `json:"description"`
	InputFormat   string         `json:"inputFormat"`
	OutputFormat  string         `json:"outputFormat"`
	Hint          string         `json:"hint"`
	Samples       []model.Sample `json:"samples"`
	TimeLimitMs   int            `json:"timeLimitMs"`
	MemoryLimitMb int            `json:"memoryLimitMb"`
	JudgeMode     string         `json:"judgeMode"`
	IsPublic      *bool          `json:"isPublic"`
	Visibility    string         `json:"visibility"`
	TagIDs        []int64        `json:"tagIds"`
}

// nextDisplayID 按归属发号：公共题 P10001 起，个人题 U0001 起，团队题 T0001 起，各自独立计数。
// 公共题会先补上删题留下的空号，再往后顺延；个人 / 团队题按当前最大值往后排。
func (a *API) nextDisplayID(prefix string) string {
	used := map[int]bool{}
	rows, err := a.db.Query(`SELECT CAST(SUBSTR(display_id, 2) AS INTEGER) FROM problems WHERE display_id GLOB ?`, prefix+"[0-9]*")
	if err == nil {
		for rows.Next() {
			var n int
			if err := rows.Scan(&n); err == nil {
				used[n] = true
			}
		}
		rows.Close()
	}
	start := 1
	if prefix == "P" {
		start = 10001
	} else {
		max := 0
		for n := range used {
			if n > max {
				max = n
			}
		}
		start = max + 1
	}
	for n := start; ; n++ {
		if !used[n] {
			if prefix == "P" {
				return fmt.Sprintf("P%d", n)
			}
			return fmt.Sprintf("%s%04d", prefix, n)
		}
	}
}

func (a *API) adminCreateProblem(c *gin.Context) {
	var req problemPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		a.fail(c, 400, "请填写题目标题")
		return
	}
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
	vis := req.Visibility
	if vis == "" {
		vis = "public"
		if req.IsPublic != nil && !*req.IsPublic {
			vis = "private"
		}
	}
	p, err := a.insertProblem(req, 0, 0, vis)
	if err != nil {
		a.fail(c, 500, "创建题目失败："+err.Error())
		return
	}
	a.ok(c, p)
}

func (a *API) adminUpdateProblem(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.problemByID(id); err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}

	var req problemPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}

	sets := []string{}
	args := []any{}
	if req.Title != "" {
		sets = append(sets, "title = ?")
		args = append(args, strings.TrimSpace(req.Title))
	}
	if req.Difficulty > 0 {
		sets = append(sets, "difficulty = ?")
		args = append(args, req.Difficulty)
	}
	sets = append(sets, "description = ?", "input_format = ?", "output_format = ?", "hint = ?")
	args = append(args, req.Description, req.InputFormat, req.OutputFormat, req.Hint)
	if req.Background != nil {
		sets = append(sets, "background = ?")
		args = append(args, *req.Background)
	}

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
	if req.Visibility == "public" || req.Visibility == "private" || req.Visibility == "contest" {
		v := 0
		if req.Visibility == "public" {
			v = 1
		}
		sets = append(sets, "visibility = ?", "is_public = ?")
		args = append(args, req.Visibility, v)
	} else if req.IsPublic != nil {
		v, vis := 0, "private"
		if *req.IsPublic {
			v, vis = 1, "public"
		}
		sets = append(sets, "is_public = ?", "visibility = ?")
		args = append(args, v, vis)
	}
	sets = append(sets, "updated_at = ?")
	args = append(args, store.Now())
	args = append(args, id)

	if _, err := a.db.Exec(`UPDATE problems SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		a.fail(c, 500, "保存失败："+err.Error())
		return
	}
	if req.TagIDs != nil {
		a.replaceProblemTags(id, req.TagIDs)
	}

	p, _ := a.problemByID(id)
	a.ok(c, p)
}

// adminDeleteProblem 有提交记录时做软删除（下架），没有则物理删除
func (a *API) adminDeleteProblem(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var subs int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE problem_id = ?`, id).Scan(&subs)
	if subs > 0 {
		_, err := a.db.Exec(`UPDATE problems SET is_public = 0, updated_at = ? WHERE id = ?`, store.Now(), id)
		if err != nil {
			a.fail(c, 500, "下架失败")
			return
		}
		a.ok(c, gin.H{"deleted": false, "archived": true})
		return
	}
	if _, err := a.db.Exec(`DELETE FROM problems WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, gin.H{"deleted": true})
}

func (a *API) replaceProblemTags(problemID int64, tagIDs []int64) {
	_, _ = a.db.Exec(`DELETE FROM problem_tags WHERE problem_id = ?`, problemID)
	for _, tid := range tagIDs {
		_, _ = a.db.Exec(`INSERT OR IGNORE INTO problem_tags(problem_id, tag_id) VALUES(?,?)`, problemID, tid)
	}
}

func (a *API) problemByID(id int64) (*model.Problem, error) {
	row := a.db.QueryRow(`SELECT `+problemColumns+` FROM problems WHERE id = ?`, id)
	p, err := scanProblem(row)
	if err != nil {
		return nil, err
	}
	a.attachTags(p)
	return p, nil
}

/* ----------------------------- 测试数据 ----------------------------- */

func (a *API) adminTestdataList(c *gin.Context) {
	id := atoi64(c.Param("id"))

	rows, err := a.db.Query(`SELECT v.id, v.version, v.case_count, v.checksum, v.created_at, p.checker_lang
		FROM testdata_versions v JOIN problems p ON p.id = v.problem_id
		WHERE v.problem_id = ? ORDER BY v.version DESC`, id)
	if err != nil {
		a.fail(c, 500, "查询测试数据失败")
		return
	}

	type versionRow struct {
		versionID int64
		item      model.TestdataVersion
	}
	collected := make([]versionRow, 0, 4)
	for rows.Next() {
		var vr versionRow
		vr.item.Cases = []model.TestdataCaseInfo{}
		if err := rows.Scan(&vr.versionID, &vr.item.Version, &vr.item.CaseCount, &vr.item.Checksum, &vr.item.CreatedAt, &vr.item.CheckerLang); err == nil {
			collected = append(collected, vr)
		}
	}
	rows.Close()

	list := make([]model.TestdataVersion, 0, len(collected))
	for _, vr := range collected {
		crows, err := a.db.Query(`SELECT name, input_size FROM testdata_cases WHERE version_id = ? ORDER BY idx`, vr.versionID)
		if err == nil {
			for crows.Next() {
				var name string
				var size int
				if err := crows.Scan(&name, &size); err == nil {
					vr.item.Cases = append(vr.item.Cases, model.TestdataCaseInfo{Name: name, SizeKb: (size + 1023) / 1024})
				}
			}
			crows.Close()
		}
		list = append(list, vr.item)
	}
	a.ok(c, list)
}

type testCasePayload struct {
	Name   string `json:"name"`
	Input  string `json:"input"`
	Output string `json:"output"`
}

type testdataPayload struct {
	Cases     []testCasePayload `json:"cases"`
	CaseCount int               `json:"caseCount"`
	Filename  string            `json:"filename"`
}

// adminUploadTestdata 支持三种方式：
//  1. multipart/form-data，字段 file = 包含 1.in/1.out ... 的 zip（推荐）
//  2. JSON {cases:[{name,input,output}]}
//  3. JSON {caseCount, filename}：只登记版本，用于先把界面流程走通（判题会提示无数据）
//
// adminTestdataDetail 返回某个版本的测试点全文，供后台在线编辑
func (a *API) adminTestdataDetail(c *gin.Context) {
	pid := atoi64(c.Param("id"))
	ver := atoi64(c.Param("version"))

	var vid int64
	var caseCount int
	if err := a.db.QueryRow(`SELECT id, case_count FROM testdata_versions WHERE problem_id = ? AND version = ?`,
		pid, ver).Scan(&vid, &caseCount); err != nil {
		a.fail(c, 404, "该版本不存在")
		return
	}

	const maxEditBytes = 256 * 1024
	rows, err := a.db.Query(`SELECT idx, name, input_data, output_data FROM testdata_cases WHERE version_id = ? ORDER BY idx`, vid)
	if err != nil {
		a.fail(c, 500, "查询测试点失败")
		return
	}
	defer rows.Close()

	items := make([]model.TestdataCaseDetail, 0, caseCount)
	for rows.Next() {
		var it model.TestdataCaseDetail
		if err := rows.Scan(&it.Idx, &it.Name, &it.Input, &it.Output); err != nil {
			continue
		}
		it.InputBytes = len(it.Input)
		it.OutputBytes = len(it.Output)
		it.InputLines = countLines(it.Input)
		it.OutputLines = countLines(it.Output)
		if len(it.Input) > maxEditBytes {
			it.Input = it.Input[:maxEditBytes]
			it.Truncated = true
		}
		if len(it.Output) > maxEditBytes {
			it.Output = it.Output[:maxEditBytes]
			it.Truncated = true
		}
		items = append(items, it)
	}

	a.ok(c, gin.H{"version": ver, "caseCount": caseCount, "cases": items})
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			n++
		}
	}
	return n
}

func (a *API) adminUploadTestdata(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.problemByID(id); err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}

	var cases []testCasePayload

	if fh, err := c.FormFile("file"); err == nil {
		if limit := a.uploadLimitBytes(c); limit > 0 && fh.Size > limit {
			a.fail(c, 413, fmt.Sprintf("测试数据包 %.1f MB，超过 %d MB 上限；需要更大额度请到「工单中心」提「上传额度申请」",
				float64(fh.Size)/float64(int64(1)<<20), limit/(int64(1)<<20)))
			return
		}
		f, err := fh.Open()
		if err != nil {
			a.fail(c, 400, "读取上传文件失败")
			return
		}
		defer f.Close()
		parsed, perr := parseZipCases(f, fh.Size)
		if perr != nil {
			a.fail(c, 400, "解析 zip 失败："+perr.Error())
			return
		}
		cases = parsed
	} else {
		var req testdataPayload
		if err := c.ShouldBindJSON(&req); err != nil {
			a.fail(c, 400, "请上传 zip 数据包或提供 cases 数组")
			return
		}
		cases = req.Cases
		if len(cases) == 0 && req.CaseCount > 0 {
			for i := 1; i <= req.CaseCount; i++ {
				cases = append(cases, testCasePayload{Name: fmt.Sprintf("%d.in / %d.out", i, i), Input: "", Output: ""})
			}
		}
	}

	if len(cases) == 0 {
		a.fail(c, 400, "没有解析到测试点")
		return
	}

	version, err := a.storeTestdata(id, cases)
	if err != nil {
		a.fail(c, 500, "保存测试数据失败："+err.Error())
		return
	}
	a.ok(c, gin.H{"version": version, "caseCount": len(cases)})
}

func (a *API) storeTestdata(problemID int64, cases []testCasePayload) (int, error) {
	var version int
	_ = a.db.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM testdata_versions WHERE problem_id = ?`, problemID).Scan(&version)

	var checksumSrc strings.Builder
	for _, c := range cases {
		checksumSrc.WriteString(c.Input)
		checksumSrc.WriteString(c.Output)
	}
	checksum := fmt.Sprintf("len:%d", checksumSrc.Len())

	res, err := a.db.Exec(`INSERT INTO testdata_versions(problem_id, version, case_count, checksum, created_at) VALUES(?,?,?,?,?)`,
		problemID, version, len(cases), checksum, store.Now())
	if err != nil {
		return 0, err
	}
	vid, _ := res.LastInsertId()

	for i, c := range cases {
		name := c.Name
		if strings.TrimSpace(name) == "" {
			name = fmt.Sprintf("%d.in / %d.out", i+1, i+1)
		}
		if _, err := a.db.Exec(`INSERT INTO testdata_cases(version_id, idx, name, input_data, output_data, input_size)
			VALUES(?,?,?,?,?,?)`, vid, i+1, name, c.Input, c.Output, len(c.Input)); err != nil {
			return 0, err
		}
	}

	if _, err := a.db.Exec(`UPDATE problems SET case_count = ?, updated_at = ? WHERE id = ?`, len(cases), store.Now(), problemID); err != nil {
		return 0, err
	}
	return version, nil
}

// parseZipCases 从 zip 里配对 1.in / 1.out（也支持 .ans）
func parseZipCases(r io.ReaderAt, size int64) ([]testCasePayload, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	inputs := map[string]string{}
	outputs := map[string]string{}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		ext := strings.ToLower(path.Ext(f.Name))
		if ext != ".in" && ext != ".out" && ext != ".ans" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		base := strings.TrimSuffix(path.Base(f.Name), ext)
		if ext == ".in" {
			inputs[base] = string(data)
		} else {
			outputs[base] = string(data)
		}
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("zip 里没有找到 .in 文件")
	}

	keys := make([]string, 0, len(inputs))
	for k := range inputs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	cases := make([]testCasePayload, 0, len(keys))
	for _, k := range keys {
		out, ok := outputs[k]
		if !ok {
			return nil, fmt.Errorf("测试点 %s 缺少对应的 .out/.ans 文件", k)
		}
		cases = append(cases, testCasePayload{Name: k + ".in / " + k + ".out", Input: inputs[k], Output: out})
	}
	return cases, nil
}

type checkerPayload struct {
	Source string `json:"source"`
	Lang   string `json:"lang"`
}

func (a *API) adminUploadChecker(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var req checkerPayload
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Source) == "" {
		a.fail(c, 400, "请提供 checker 源码")
		return
	}
	lang := req.Lang
	if lang == "" {
		lang = "cpp17"
	}
	_, err := a.db.Exec(`UPDATE problems SET judge_mode = 'spj', checker_lang = ?, checker_source = ?, updated_at = ? WHERE id = ?`,
		lang, req.Source, store.Now(), id)
	if err != nil {
		a.fail(c, 500, "保存 checker 失败")
		return
	}
	a.ok(c, gin.H{"ok": true})
}

func (a *API) adminRejudgeProblem(c *gin.Context) {
	id := atoi64(c.Param("id"))
	n, err := a.engine.RejudgeProblem(id)
	if err != nil {
		a.fail(c, 500, "重测失败")
		return
	}
	a.ok(c, gin.H{"queued": n})
}

func (a *API) adminRejudgeSubmission(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if err := a.engine.RejudgeSubmission(id); err != nil {
		a.fail(c, 500, "重测失败")
		return
	}
	a.ok(c, true)
}

/* ------------------------------- 标签 ------------------------------- */

func (a *API) adminTagList(c *gin.Context) {
	a.tagList(c)
}

type tagPayload struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Color    string `json:"color"`
}

func (a *API) adminCreateTag(c *gin.Context) {
	var req tagPayload
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		a.fail(c, 400, "标签名不能为空")
		return
	}
	cat := req.Category
	if cat != "algorithm" && cat != "source" && cat != "other" {
		cat = "algorithm"
	}
	res, err := a.db.Exec(`INSERT INTO tags(name, category, color) VALUES(?,?,?)`, strings.TrimSpace(req.Name), cat, req.Color)
	if err != nil {
		a.fail(c, 400, "标签已存在")
		return
	}
	id, _ := res.LastInsertId()
	a.ok(c, model.Tag{ID: id, Name: strings.TrimSpace(req.Name), Category: cat, Color: req.Color})
}

func (a *API) adminUpdateTag(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var req tagPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	sets := []string{}
	args := []any{}
	if req.Name != "" {
		sets = append(sets, "name = ?")
		args = append(args, strings.TrimSpace(req.Name))
	}
	if req.Category != "" {
		sets = append(sets, "category = ?")
		args = append(args, req.Category)
	}
	if len(sets) == 0 {
		a.fail(c, 400, "没有要修改的内容")
		return
	}
	args = append(args, id)
	if _, err := a.db.Exec(`UPDATE tags SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	var t model.Tag
	_ = a.db.QueryRow(`SELECT id, name, category, color FROM tags WHERE id = ?`, id).Scan(&t.ID, &t.Name, &t.Category, &t.Color)
	a.ok(c, t)
}

func (a *API) adminDeleteTag(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.db.Exec(`DELETE FROM tags WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, true)
}

/* ------------------------------- 用户 ------------------------------- */

func (a *API) adminUserList(c *gin.Context) {
	page, pageSize, offset := pagination(c, 20)
	where := []string{"1=1"}
	args := []any{}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		// 支持按 UID 精确找人：填 000002 或 2 都行
		if uid, ok := parseUID(kw); ok {
			where = append(where, "(username LIKE ? OR nickname LIKE ? OR id = ?)")
			args = append(args, "%"+kw+"%", "%"+kw+"%", uid)
		} else {
			where = append(where, "(username LIKE ? OR nickname LIKE ?)")
			args = append(args, "%"+kw+"%", "%"+kw+"%")
		}
	}
	cond := strings.Join(where, " AND ")

	var total int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM users WHERE `+cond, args...).Scan(&total)

	qargs := append(append([]any{}, args...), pageSize, offset)
	rows, err := a.db.Query(`SELECT id, username, nickname, email, avatar_url, bio, role,
			solved_count, submit_count, accept_count, rating, max_rating, is_banned, is_super, created_at, password_hash, cheat_mark
		FROM users WHERE `+cond+` ORDER BY id ASC LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		a.fail(c, 500, "查询用户失败")
		return
	}
	defer rows.Close()

	type userRow struct {
		model.User
		CreditTotal int `json:"creditTotal"`
	}
	list := make([]userRow, 0, pageSize)
	for rows.Next() {
		u, err := scanUser(rows)
		if err == nil {
			row := userRow{User: *u}
			row.CreditTotal = a.creditOf(u).Total
			list = append(list, row)
		}
	}
	a.paged(c, list, total, page, pageSize)
}

// assertNotPeerAdmin 拦住「管理员对管理员动手」：普通管理员只能管普通用户。
// 超级账号不受限——总得留一个能兜底的人，否则一旦有个管理员乱来就没人能处理。
func (a *API) assertNotPeerAdmin(c *gin.Context, targetID int64) bool {
	me := a.currentUser(c)
	if me == nil {
		a.fail(c, 401, "请先登录")
		return false
	}
	if me.IsSuper {
		return true
	}
	var role string
	var isSuper int
	if err := a.db.QueryRow(`SELECT role, is_super FROM users WHERE id = ?`, targetID).Scan(&role, &isSuper); err != nil {
		a.fail(c, 404, "用户不存在")
		return false
	}
	if role == "admin" || isSuper == 1 {
		a.fail(c, 403, "对方也是管理员，管理员之间不能互相封禁、标记作弊")
		return false
	}
	return true
}

func (a *API) adminBanUser(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var req struct {
		Banned bool `json:"banned"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	me := a.currentUser(c)
	if me != nil && me.ID == id && req.Banned {
		a.fail(c, 400, "不能封禁自己")
		return
	}
	if req.Banned && !a.assertNotPeerAdmin(c, id) {
		return
	}
	v := 0
	if req.Banned {
		v = 1
	}
	if _, err := a.db.Exec(`UPDATE users SET is_banned = ? WHERE id = ?`, v, id); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	a.ok(c, true)
}

// adminSetRole 设置/取消管理员。只有超级账号能做——普通管理员互相提权等于没有权限体系。
func (a *API) adminSetRole(c *gin.Context) {
	me := a.currentUser(c)
	if me == nil || !me.IsSuper {
		a.fail(c, 403, "只有超级账号能设置管理员")
		return
	}
	id := atoi64(c.Param("id"))
	var req struct {
		Role string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || (req.Role != "admin" && req.Role != "user") {
		a.fail(c, 400, "角色只能是 admin 或 user")
		return
	}
	var isSuper int
	if err := a.db.QueryRow(`SELECT is_super FROM users WHERE id = ?`, id).Scan(&isSuper); err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}
	if isSuper == 1 {
		a.fail(c, 400, "超级账号的角色不能改")
		return
	}
	if me.ID == id && req.Role == "user" {
		a.fail(c, 400, "不能取消自己的权限")
		return
	}
	if _, err := a.db.Exec(`UPDATE users SET role = ? WHERE id = ?`, req.Role, id); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	if req.Role == "admin" {
		a.createNotification(id, me.ID, "system", "你已被设为管理员", "现在可以进入管理后台，审核题解、管理题目与比赛。", "/admin")
	} else {
		a.createNotification(id, me.ID, "system", "你的管理员权限已被取消", "账号仍可正常使用。", "/")
	}
	a.ok(c, true)
}

// setCheatMark 打 / 撤「棕名」标记（学术不端核实）
func (a *API) setCheatMark(userID int64, on bool) error {
	v := 0
	if on {
		v = 1
	}
	_, err := a.db.Exec(`UPDATE users SET cheat_mark = ? WHERE id = ?`, v, userID)
	return err
}

// adminCheatMark POST /admin/users/:id/cheat-mark {on, reason}
func (a *API) adminCheatMark(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var req struct {
		On     bool   `json:"on"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	u, err := a.userByID(id)
	if err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}
	if req.On && !a.assertNotPeerAdmin(c, u.ID) {
		return
	}
	if err := a.setCheatMark(u.ID, req.On); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	me := a.currentUser(c)
	var opID int64
	if me != nil {
		opID = me.ID
	}
	reason := strings.TrimSpace(req.Reason)
	if req.On {
		body := "经管理员核实你的账号存在学术不端行为，已处以棕名：用户名后面会显示作弊者标记。"
		if reason != "" {
			body += "说明：" + reason
		}
		body += " 有异议可以提申诉工单。"
		a.createNotificationForce(u.ID, opID, "credit", "已处以棕名", body, "/credit/"+u.Username)
	} else {
		a.createNotificationForce(u.ID, opID, "credit", "棕名已撤销", "管理员已撤销你账号上的作弊者标记。", "/u/"+u.Username)
	}
	a.ok(c, gin.H{"cheatMark": req.On})
}

/* ------------------------------- 比赛 ------------------------------- */

func (a *API) adminContestList(c *gin.Context) {
	// 团队内部赛归团队自己管，后台比赛管理只列全站公开赛
	rows, err := a.db.Query(`SELECT id, title, description, rule, start_time, end_time, freeze_minutes, rated, rated_at, div, host_team
		FROM contests WHERE COALESCE(owner_team_id, 0) = 0 ORDER BY id DESC`)
	if err != nil {
		a.fail(c, 500, "查询比赛失败")
		return
	}
	defer rows.Close()

	list := make([]model.Contest, 0, 8)
	for rows.Next() {
		ct := model.Contest{}
		var rated int
		if err := rows.Scan(&ct.ID, &ct.Title, &ct.Description, &ct.Rule, &ct.StartTime, &ct.EndTime, &ct.FreezeMinutes, &rated, &ct.RatedAt, &ct.Div, &ct.HostTeam); err == nil {
			ct.Rated = rated == 1
			ct.Status = contestStatus(ct.StartTime, ct.EndTime)
			list = append(list, ct)
		}
	}
	rows.Close()

	for i := range list {
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_participants WHERE contest_id = ?`, list[i].ID).Scan(&list[i].ParticipantCount)
	}
	a.ok(c, list)
}

type contestPayload struct {
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Rule          string  `json:"rule"`
	StartTime     string  `json:"startTime"`
	EndTime       string  `json:"endTime"`
	FreezeMinutes int     `json:"freezeMinutes"`
	ProblemIDs    []int64 `json:"problemIds"`
	Scores        []int   `json:"scores"`
	Rated         *bool   `json:"rated"`
	Div           int     `json:"div"`
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// normTime 把前端传来的 RFC3339（带/不带毫秒）统一成库内格式（UTC 毫秒 ISO8601），
// 这样 start_time/end_time 跟 store.Now() 才能直接按字符串比较。
func normTime(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return store.FmtTime(t)
		}
	}
	return s
}

func (a *API) adminCreateContest(c *gin.Context) {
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

	if !a.contestPickableList(c, req.ProblemIDs, 0) {
		return
	}
	res, err := a.db.Exec(`INSERT INTO contests(title, description, rule, start_time, end_time, freeze_minutes, rated, div, created_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, strings.TrimSpace(req.Title), req.Description, req.Rule, normTime(req.StartTime), normTime(req.EndTime), req.FreezeMinutes, boolToInt(req.Rated != nil && *req.Rated), normDiv(req.Div), store.Now())
	if err != nil {
		a.fail(c, 500, "创建比赛失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	a.assignContestProblems(id, req.ProblemIDs, req.Scores)

	ct, _ := a.loadContest(id)
	a.ok(c, ct)
}

func (a *API) adminUpdateContest(c *gin.Context) {
	if ct, err := a.loadContest(atoi64(c.Param("id"))); err == nil && ct.OwnerTeamID != 0 {
		a.fail(c, 400, "团队内部赛请在团队页里管理")
		return
	}
	id := atoi64(c.Param("id"))
	if _, err := a.loadContest(id); err != nil {
		a.fail(c, 404, "比赛不存在")
		return
	}
	var req contestPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}

	sets := []string{}
	args := []any{}
	if req.Title != "" {
		sets = append(sets, "title = ?")
		args = append(args, strings.TrimSpace(req.Title))
	}
	sets = append(sets, "description = ?")
	args = append(args, req.Description)
	if req.Rule == "ACM" || req.Rule == "OI" {
		sets = append(sets, "rule = ?")
		args = append(args, req.Rule)
	}
	if req.StartTime != "" {
		sets = append(sets, "start_time = ?")
		args = append(args, normTime(req.StartTime))
	}
	if req.EndTime != "" {
		sets = append(sets, "end_time = ?")
		args = append(args, normTime(req.EndTime))
	}
	if req.FreezeMinutes > 0 {
		sets = append(sets, "freeze_minutes = ?")
		args = append(args, req.FreezeMinutes)
	}
	// 还没结算过才能改「是否计入 rating」和「难度分级」，否则历史对不上
	var ratedAt string
	var ownerTeam int64
	_ = a.db.QueryRow(`SELECT rated_at, owner_team_id FROM contests WHERE id = ?`, id).Scan(&ratedAt, &ownerTeam)
	if ratedAt == "" {
		// 团队比赛一律不计 rating：要计 rating 必须走工单审核，转成公开赛后再由管理员设
		if req.Rated != nil && ownerTeam == 0 {
			sets = append(sets, "rated = ?")
			args = append(args, boolToInt(*req.Rated))
		}
		if req.Div >= 1 && req.Div <= 4 {
			sets = append(sets, "div = ?")
			args = append(args, req.Div)
		}
	}
	args = append(args, id)
	if _, err := a.db.Exec(`UPDATE contests SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	if len(req.ProblemIDs) > 0 {
		if !a.contestPickableList(c, req.ProblemIDs, 0) {
			return
		}
		a.assignContestProblems(id, req.ProblemIDs, req.Scores)
	}
	ct, _ := a.loadContest(id)
	a.ok(c, ct)
}

func (a *API) assignContestProblems(contestID int64, problemIDs []int64, scores []int) {
	if len(problemIDs) == 0 {
		return
	}
	_, _ = a.db.Exec(`DELETE FROM contest_problems WHERE contest_id = ?`, contestID)
	for i, pid := range problemIDs {
		score := 100
		if i < len(scores) && scores[i] > 0 {
			score = scores[i]
		}
		alias := string(rune('A' + i))
		_, _ = a.db.Exec(`INSERT OR IGNORE INTO contest_problems(contest_id, problem_id, alias, score, sort_order) VALUES(?,?,?,?,?)`,
			contestID, pid, alias, score, i)
		// 题目挂进比赛就自动变成赛时可见；赛完由 releaseFinishedContestProblems 放回原处
		_, _ = a.db.Exec(`UPDATE problems SET visibility = 'contest', updated_at = ? WHERE id = ?`, store.Now(), pid)
	}
}

func (a *API) adminDeleteContest(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if ct, err := a.loadContest(id); err == nil && ct.OwnerTeamID != 0 {
		a.fail(c, 400, "团队内部赛请在团队页里删除")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM contests WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, true)
}

func (a *API) adminJudgeHealth(c *gin.Context) {
	a.ok(c, a.engine.Info(c.Request.Context()))
}

// adminJudgeSelfCheck 判题链路自检：编译 + 运行 + 比对全跑一遍，哪步断了一眼能看到
func (a *API) adminJudgeSelfCheck(c *gin.Context) {
	cfg := a.cfg
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	a.ok(c, judge.SelfCheck(ctx, cfg.JudgeMode, cfg.GoJudgeURL, cfg.CPPCompiler, cfg.Sandbox))
}

package api

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// 题目整包导入导出：一个 zip 就是一座小型题库
//
//	manifest.json                         {version, exportedAt, count, problems:[displayId]}
//	problems/P1001/meta.json              题目元信息（题干、样例、限制、标签、SPJ）
//	problems/P1001/statement.md           题面原文（只为人看，导入以 meta.json 为准）
//	problems/P1001/testdata/1.in / 1.out  测试点，按文件名配对
//	problems/P1001/checker.cpp            仅 SPJ 题

type archiveCase struct {
	Name   string `json:"name"`
	Input  string `json:"input"`
	Output string `json:"output"`
}

type archiveMeta struct {
	DisplayID     string         `json:"displayId"`
	Title         string         `json:"title"`
	Difficulty    int            `json:"difficulty"`
	Description   string         `json:"description"`
	InputFormat   string         `json:"inputFormat"`
	OutputFormat  string         `json:"outputFormat"`
	Hint          string         `json:"hint"`
	Samples       []model.Sample `json:"samples"`
	TimeLimitMs   int            `json:"timeLimitMs"`
	MemoryLimitMb int            `json:"memoryLimitMb"`
	JudgeMode     string         `json:"judgeMode"`
	Tags          []string       `json:"tags"`
	IsPublic      bool           `json:"isPublic"`
	CheckerLang   string         `json:"checkerLang"`
	CheckerSource string         `json:"checkerSource,omitempty"`
	Cases         []archiveCase  `json:"cases"`
}

/* ------------------------------ 导出 ------------------------------ */

func (a *API) adminExportProblems(c *gin.Context) {
	var ids []int64
	if raw := strings.TrimSpace(c.Query("ids")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if n, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && n > 0 {
				ids = append(ids, n)
			}
		}
	}

	q := `SELECT id FROM problems`
	args := []any{}
	if len(ids) > 0 {
		ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
		q += ` WHERE id IN (` + ph + `)`
		for _, id := range ids {
			args = append(args, id)
		}
	}
	q += ` ORDER BY id`
	rows, err := a.db.Query(q, args...)
	if err != nil {
		a.fail(c, 500, "查询题目失败")
		return
	}
	var picked []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			picked = append(picked, id)
		}
	}
	rows.Close()
	if len(picked) == 0 {
		a.fail(c, 400, "没有可导出的题目")
		return
	}

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="fs-oj-problems-%s.zip"`, time.Now().Format("20060102-1504")))
	zw := zip.NewWriter(c.Writer)
	defer zw.Close()

	manifest := gin.H{"version": 1, "exportedAt": store.Now(), "count": len(picked), "problems": []string{}}
	names := []string{}

	for _, id := range picked {
		meta, err := a.archiveProblemMeta(id)
		if err != nil {
			continue
		}
		dir := "problems/" + meta.DisplayID
		names = append(names, meta.DisplayID)
		writeZipFile(zw, dir+"/statement.md", "# "+meta.Title+"\n\n"+meta.Description+"\n")
		var checker string
		_ = a.db.QueryRow(`SELECT COALESCE(checker_source, '') FROM problems WHERE id = ?`, id).Scan(&checker)
		if strings.TrimSpace(checker) != "" {
			meta.CheckerSource = checker
			writeZipFile(zw, dir+"/checker.cpp", checker)
		}
		// meta.json 也带上 checker 正文，方便别人只拷 meta 也能还原
		writeZipJSON(zw, dir+"/meta.json", meta)
		cases := a.archiveCases(id)
		for i, cc := range cases {
			writeZipFile(zw, fmt.Sprintf("%s/testdata/%d.in", dir, i+1), cc.Input)
			writeZipFile(zw, fmt.Sprintf("%s/testdata/%d.out", dir, i+1), cc.Output)
		}
	}
	manifest["problems"] = names
	writeZipJSON(zw, "manifest.json", manifest)
}

func (a *API) archiveProblemMeta(id int64) (*archiveMeta, error) {
	var m archiveMeta
	var samplesRaw string
	var judgeMode, checkerLang string
	var isPublic int
	var desc, inF, outF, hint sql.NullString
	err := a.db.QueryRow(`SELECT display_id, title, difficulty, COALESCE(description,''), COALESCE(input_format,''),
			COALESCE(output_format,''), COALESCE(hint,''), COALESCE(samples,'[]'), time_limit_ms, memory_limit_mb,
			judge_mode, COALESCE(checker_lang,''), is_public
		FROM problems WHERE id = ?`, id).
		Scan(&m.DisplayID, &m.Title, &m.Difficulty, &desc, &inF, &outF, &hint, &samplesRaw,
			&m.TimeLimitMs, &m.MemoryLimitMb, &judgeMode, &checkerLang, &isPublic)
	if err != nil {
		return nil, err
	}
	m.Description, m.InputFormat, m.OutputFormat, m.Hint = desc.String, inF.String, outF.String, hint.String
	m.JudgeMode = judgeMode
	m.CheckerLang = checkerLang
	m.IsPublic = isPublic == 1
	_ = json.Unmarshal([]byte(samplesRaw), &m.Samples)
	if m.Samples == nil {
		m.Samples = []model.Sample{}
	}

	tagRows, err := a.db.Query(`SELECT t.name FROM problem_tags pt JOIN tags t ON t.id = pt.tag_id WHERE pt.problem_id = ? ORDER BY t.name`, id)
	if err == nil {
		defer tagRows.Close()
		m.Tags = []string{}
		for tagRows.Next() {
			var n string
			if err := tagRows.Scan(&n); err == nil {
				m.Tags = append(m.Tags, n)
			}
		}
	}
	if m.Cases == nil {
		m.Cases = []archiveCase{}
	}
	return &m, nil
}

func (a *API) archiveCases(problemID int64) []archiveCase {
	var verID int64
	err := a.db.QueryRow(`SELECT id FROM testdata_versions WHERE problem_id = ? ORDER BY version DESC LIMIT 1`, problemID).Scan(&verID)
	if err != nil {
		return nil
	}
	rows, err := a.db.Query(`SELECT name, COALESCE(input_data,''), COALESCE(output_data,'') FROM testdata_cases WHERE version_id = ? ORDER BY idx`, verID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []archiveCase{}
	for rows.Next() {
		var c archiveCase
		if err := rows.Scan(&c.Name, &c.Input, &c.Output); err == nil {
			out = append(out, c)
		}
	}
	return out
}

func writeZipFile(zw *zip.Writer, name, content string) {
	w, err := zw.Create(name)
	if err != nil {
		return
	}
	_, _ = io.WriteString(w, content)
}

func writeZipJSON(zw *zip.Writer, name string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	writeZipFile(zw, name, string(b))
}

/* ------------------------------ 导入 ------------------------------ */

type importResult struct {
	Imported []gin.H `json:"imported"`
	Skipped  []gin.H `json:"skipped"`
	Failed   []gin.H `json:"failed"`
}

func (a *API) adminImportProblems(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		a.fail(c, 400, "请上传 zip 文件（表单字段名 file）")
		return
	}
	if fh.Size > 200<<20 {
		a.fail(c, 400, "zip 太大（上限 200MB）")
		return
	}
	onConflict := c.DefaultQuery("onConflict", "rename")
	if onConflict != "skip" {
		onConflict = "rename"
	}
	f, err := fh.Open()
	if err != nil {
		a.fail(c, 400, "读取文件失败")
		return
	}
	defer f.Close()

	zr, err := zip.NewReader(f, fh.Size)
	if err != nil {
		a.fail(c, 400, "不是有效的 zip："+err.Error())
		return
	}

	// 按目录分组：problems/P1001/{meta.json,testdata,checker.cpp}
	type bundle struct {
		dir     string
		meta    *archiveMeta
		cases   map[string]*archiveCase
		checker string
	}
	bundles := map[string]*bundle{}
	order := []string{}

	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		name := strings.TrimPrefix(path.Clean(zf.Name), "./")
		if strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		dir := path.Dir(name)
		base := path.Base(name)
		// testdata 子目录归到题目目录，这样 .in/.out 能和 meta.json 落到同一个 bundle
		if strings.EqualFold(path.Base(dir), "testdata") {
			dir = path.Dir(dir)
		}
		if base == "meta.json" {
			rc, err := zf.Open()
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(rc)
			rc.Close()
			var m archiveMeta
			if err := json.Unmarshal(data, &m); err != nil {
				continue
			}
			if strings.TrimSpace(m.Title) == "" {
				continue
			}
			if _, ok := bundles[dir]; !ok {
				bundles[dir] = &bundle{dir: dir, cases: map[string]*archiveCase{}}
				order = append(order, dir)
			}
			bundles[dir].meta = &m
			continue
		}
		// 测试点与 checker 可能出现在 meta 之前，先建 bundle 占位
		if !strings.HasPrefix(name, "problems/") && dir == "." {
			continue
		}
		if _, ok := bundles[dir]; !ok {
			bundles[dir] = &bundle{dir: dir, cases: map[string]*archiveCase{}}
			order = append(order, dir)
		}
		b := bundles[dir]
		ext := strings.ToLower(path.Ext(name))
		if ext == ".in" || ext == ".out" || ext == ".ans" {
			key := strings.TrimSuffix(base, path.Ext(base))
			cc, ok := b.cases[key]
			if !ok {
				cc = &archiveCase{Name: key + ".in / " + key + ".out"}
				b.cases[key] = cc
			}
			rc, err := zf.Open()
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(rc)
			rc.Close()
			if ext == ".in" {
				cc.Input = string(data)
			} else {
				cc.Output = string(data)
			}
		} else if base == "checker.cpp" || base == "checker.cc" || base == "checker.cxx" {
			rc, err := zf.Open()
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(rc)
			rc.Close()
			b.checker = string(data)
		}
	}

	res := importResult{Imported: []gin.H{}, Skipped: []gin.H{}, Failed: []gin.H{}}
	if len(order) == 0 {
		a.fail(c, 400, "zip 里没找到题目（需要 problems/<编号>/meta.json）")
		return
	}

	for _, dir := range order {
		b := bundles[dir]
		if b.meta == nil {
			continue
		}
		m := b.meta
		displayID := strings.TrimSpace(m.DisplayID)
		if displayID == "" {
			displayID = a.nextDisplayID("P")
		}

		var exists int
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM problems WHERE display_id = ?`, displayID).Scan(&exists)
		renamed := false
		if exists > 0 {
			if onConflict == "skip" {
				res.Skipped = append(res.Skipped, gin.H{"displayId": displayID, "title": m.Title, "reason": "题号已存在"})
				continue
			}
			displayID = a.nextDisplayID("P")
			renamed = true
		}

		cases := make([]archiveCase, 0, len(b.cases))
		keys := make([]string, 0, len(b.cases))
		for k := range b.cases {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			ni, ei := strconv.Atoi(keys[i])
			nj, ej := strconv.Atoi(keys[j])
			if ei == nil && ej == nil {
				return ni < nj
			}
			return keys[i] < keys[j]
		})
		for _, k := range keys {
			cc := b.cases[k]
			if strings.TrimSpace(cc.Output) == "" && len(cc.Input) > 0 {
				// 允许只给 .in（交互题 / 输出无关），输出留空
			}
			cases = append(cases, *cc)
		}
		if len(cases) == 0 && len(m.Cases) > 0 {
			cases = m.Cases
		}

		if m.TimeLimitMs <= 0 {
			m.TimeLimitMs = 1000
		}
		if m.MemoryLimitMb <= 0 {
			m.MemoryLimitMb = 256
		}
		if m.Difficulty < 1 || m.Difficulty > 7 {
			m.Difficulty = 1
		}
		judgeMode := "normal"
		checkerLang := ""
		checkerSource := strings.TrimSpace(b.checker)
		if checkerSource == "" {
			checkerSource = strings.TrimSpace(m.CheckerSource)
		}
		if m.JudgeMode == "spj" || checkerSource != "" {
			judgeMode = "spj"
			checkerLang = m.CheckerLang
			if checkerLang == "" {
				checkerLang = "cpp17"
			}
		}

		samples, _ := json.Marshal(m.Samples)
		if m.Samples == nil {
			samples = []byte("[]")
		}
		pub := 1
		if !m.IsPublic {
			pub = 0
		}
		now := store.Now()
		r, err := a.db.Exec(`INSERT INTO problems(display_id, title, difficulty, description, input_format, output_format, hint,
				samples, time_limit_ms, memory_limit_mb, judge_mode, checker_lang, checker_source, case_count,
				submit_count, accept_count, is_public, created_at, updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,0,0,?,?,?)`,
			displayID, strings.TrimSpace(m.Title), m.Difficulty, m.Description, m.InputFormat, m.OutputFormat, m.Hint,
			string(samples), m.TimeLimitMs, m.MemoryLimitMb, judgeMode, checkerLang, checkerSource, len(cases), pub, now, now)
		if err != nil {
			res.Failed = append(res.Failed, gin.H{"displayId": displayID, "title": m.Title, "reason": "写库失败：" + err.Error()})
			continue
		}
		pid, _ := r.LastInsertId()

		for _, tagName := range m.Tags {
			tagName = strings.TrimSpace(tagName)
			if tagName == "" {
				continue
			}
			var tid int64
			if err := a.db.QueryRow(`SELECT id FROM tags WHERE name = ?`, tagName).Scan(&tid); err != nil {
				tr, err := a.db.Exec(`INSERT INTO tags(name, category, color) VALUES(?, 'algorithm', '#64748b')`, tagName)
				if err != nil {
					continue
				}
				tid, _ = tr.LastInsertId()
			}
			_, _ = a.db.Exec(`INSERT OR IGNORE INTO problem_tags(problem_id, tag_id) VALUES(?,?)`, pid, tid)
		}

		if len(cases) > 0 {
			if _, err := a.storeTestdata(pid, archiveToTestPayload(cases)); err != nil {
				res.Failed = append(res.Failed, gin.H{"displayId": displayID, "title": m.Title, "reason": "测试点写入失败：" + err.Error()})
				continue
			}
		}

		res.Imported = append(res.Imported, gin.H{
			"id": pid, "displayId": displayID, "title": m.Title, "caseCount": len(cases),
			"renamed": renamed, "judgeMode": judgeMode,
		})
	}

	a.ok(c, gin.H{
		"imported": res.Imported, "skipped": res.Skipped, "failed": res.Failed,
		"summary": gin.H{"imported": len(res.Imported), "skipped": len(res.Skipped), "failed": len(res.Failed)},
	})
}

func archiveToTestPayload(cases []archiveCase) []testCasePayload {
	out := make([]testCasePayload, 0, len(cases))
	for _, c := range cases {
		out = append(out, testCasePayload{Name: c.Name, Input: c.Input, Output: c.Output})
	}
	return out
}

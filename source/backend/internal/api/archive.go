package api

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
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

// caseEntry 只记住测试点在压缩包里的位置，真正的内容等到写库时一个一个读，
// 这样上 GB 的题库包也不会把内存撑爆（容器只有 512Mi）。
type caseEntry struct {
	key  string
	name string
	in   *zip.File
	out  *zip.File
}

type problemBundle struct {
	dir        string
	metaEntry  *zip.File
	checkerZip *zip.File
	cases      []caseEntry
}

func readZipEntry(zf *zip.File) (string, error) {
	rc, err := zf.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (a *API) adminImportProblems(c *gin.Context) {
	onConflict := c.DefaultQuery("onConflict", "rename")
	if onConflict != "skip" {
		onConflict = "rename"
	}
	// 默认按站内规则自动发号（P10001 起顺延、删题补空缺），包里的题号只作参考
	autoID := c.DefaultQuery("autoDisplayId", "1") != "0"

	var zr *zip.Reader
	var cleanup func()
	if p := strings.TrimSpace(c.Query("path")); p != "" {
		// 大包先放到数据目录（kubectl cp 等），再走这个分支，省掉一遍 HTTP 传输
		root := filepath.Clean(filepath.Dir(a.cfg.DBPath))
		clean := filepath.Clean(p)
		if clean != root && !strings.HasPrefix(clean, root+string(os.PathSeparator)) {
			a.fail(c, 400, "path 必须是数据目录（"+root+"）下的文件")
			return
		}
		f, err := os.Open(clean)
		if err != nil {
			a.fail(c, 400, "打开 zip 失败："+err.Error())
			return
		}
		st, err := f.Stat()
		if err != nil || st.IsDir() {
			f.Close()
			a.fail(c, 400, "path 不是文件")
			return
		}
		reader, err := zip.NewReader(f, st.Size())
		if err != nil {
			f.Close()
			a.fail(c, 400, "不是有效的 zip："+err.Error())
			return
		}
		zr = reader
		cleanup = func() { f.Close() }
	} else {
		fh, err := c.FormFile("file")
		if err != nil {
			a.fail(c, 400, "请上传 zip（表单字段 file），或用 ?path= 指定服务器上的包")
			return
		}
		if fh.Size > 512<<20 {
			a.fail(c, 400, "超过 512MB 的包请先放到数据目录，再用 ?path= 导入")
			return
		}
		f, err := fh.Open()
		if err != nil {
			a.fail(c, 400, "读取上传文件失败")
			return
		}
		reader, err := zip.NewReader(f, fh.Size)
		if err != nil {
			f.Close()
			a.fail(c, 400, "不是有效的 zip："+err.Error())
			return
		}
		zr = reader
		cleanup = func() { f.Close() }
	}
	defer cleanup()

	// 第一遍只扫目录：把每道题的 meta / 测试点 / checker 登记下来，不读内容
	bundles := map[string]*problemBundle{}
	order := []string{}
	getBundle := func(dir string) *problemBundle {
		if b, ok := bundles[dir]; ok {
			return b
		}
		b := &problemBundle{dir: dir}
		bundles[dir] = b
		order = append(order, dir)
		return b
	}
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
		if strings.EqualFold(path.Base(dir), "testdata") {
			dir = path.Dir(dir) // .in/.out 归到题目目录
		}
		ext := strings.ToLower(path.Ext(name))
		if base == "meta.json" {
			b := getBundle(dir)
			b.metaEntry = zf
			continue
		}
		switch {
		case ext == ".in" || ext == ".out" || ext == ".ans":
			b := getBundle(dir)
			key := strings.TrimSuffix(base, path.Ext(base))
			idx := -1
			for i := range b.cases {
				if b.cases[i].key == key {
					idx = i
					break
				}
			}
			if idx < 0 {
				b.cases = append(b.cases, caseEntry{key: key, name: key + ".in / " + key + ".out"})
				idx = len(b.cases) - 1
			}
			if ext == ".in" {
				b.cases[idx].in = zf
			} else {
				b.cases[idx].out = zf
			}
		case base == "checker.cpp" || base == "checker.cc" || base == "checker.cxx":
			b := getBundle(dir)
			b.checkerZip = zf
		}
	}

	res := importResult{Imported: []gin.H{}, Skipped: []gin.H{}, Failed: []gin.H{}}
	if len(order) == 0 {
		a.fail(c, 400, "zip 里没找到题目（需要 problems/<编号>/meta.json）")
		return
	}

	for _, dir := range order {
		b := bundles[dir]
		if b.metaEntry == nil {
			continue
		}
		raw, err := readZipEntry(b.metaEntry)
		if err != nil {
			res.Failed = append(res.Failed, gin.H{"dir": dir, "reason": "meta.json 读取失败"})
			continue
		}
		var m archiveMeta
		if err := json.Unmarshal([]byte(raw), &m); err != nil || strings.TrimSpace(m.Title) == "" {
			res.Failed = append(res.Failed, gin.H{"dir": dir, "reason": "meta.json 不合法或没有标题"})
			continue
		}

		originalID := strings.TrimSpace(m.DisplayID)
		displayID := originalID
		renamed := false
		if autoID {
			displayID = a.nextDisplayID("P")
			renamed = originalID != "" && originalID != displayID
		} else {
			if displayID == "" {
				displayID = a.nextDisplayID("P")
			}
			var exists int
			_ = a.db.QueryRow(`SELECT COUNT(*) FROM problems WHERE display_id = ?`, displayID).Scan(&exists)
			if exists > 0 {
				if onConflict == "skip" {
					res.Skipped = append(res.Skipped, gin.H{"displayId": displayID, "title": m.Title, "reason": "题号已存在"})
					continue
				}
				displayID = a.nextDisplayID("P")
				renamed = true
			}
		}

		// 测试点按文件名里的数字排序（1,2,...,10 而不是 1,10,2）
		sort.SliceStable(b.cases, func(i, j int) bool {
			ni, ei := strconv.Atoi(b.cases[i].key)
			nj, ej := strconv.Atoi(b.cases[j].key)
			if ei == nil && ej == nil {
				return ni < nj
			}
			return b.cases[i].key < b.cases[j].key
		})
		caseCount := len(b.cases)
		if caseCount == 0 && len(m.Cases) > 0 {
			caseCount = len(m.Cases)
		}

		if m.TimeLimitMs <= 0 {
			m.TimeLimitMs = 1000
		}
		if m.MemoryLimitMb <= 0 {
			m.MemoryLimitMb = 256
		}
		if m.Difficulty < 1 || m.Difficulty > 8 {
			m.Difficulty = 1
		}
		checkerSource := ""
		if b.checkerZip != nil {
			checkerSource, _ = readZipEntry(b.checkerZip)
		}
		checkerSource = strings.TrimSpace(checkerSource)
		if checkerSource == "" {
			checkerSource = strings.TrimSpace(m.CheckerSource)
		}
		judgeMode := "normal"
		checkerLang := ""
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
			string(samples), m.TimeLimitMs, m.MemoryLimitMb, judgeMode, checkerLang, checkerSource, caseCount, pub, now, now)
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
		a.invalidateTagCache()

		if caseCount > 0 {
			// 逐点写入：一次只把一个测试点读进内存，写完立刻释放
			var version int
			_ = a.db.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM testdata_versions WHERE problem_id = ?`, pid).Scan(&version)
			vr, err := a.db.Exec(`INSERT INTO testdata_versions(problem_id, version, case_count, checksum, created_at) VALUES(?,?,?,?,?)`,
				pid, version, caseCount, fmt.Sprintf("import:%d", caseCount), store.Now())
			if err != nil {
				res.Failed = append(res.Failed, gin.H{"displayId": displayID, "title": m.Title, "reason": "测试点版本写入失败：" + err.Error()})
				continue
			}
			vid, _ := vr.LastInsertId()
			tx, err := a.db.Begin()
			if err != nil {
				res.Failed = append(res.Failed, gin.H{"displayId": displayID, "title": m.Title, "reason": "事务开启失败"})
				continue
			}
			bad := ""
			for i := 0; i < caseCount; i++ {
				var name, in, out string
				if len(b.cases) > 0 {
					ce := b.cases[i]
					name = ce.name
					if ce.in != nil {
						if s, err := readZipEntry(ce.in); err == nil {
							in = s
						} else {
							bad = name + " 读取失败"
						}
					}
					if ce.out != nil {
						if s, err := readZipEntry(ce.out); err == nil {
							out = s
						} else if bad == "" {
							bad = name + " 读取失败"
						}
					}
				} else {
					name = m.Cases[i].Name
					in, out = m.Cases[i].Input, m.Cases[i].Output
				}
				if _, err := tx.Exec(`INSERT INTO testdata_cases(version_id, idx, name, input_data, output_data, input_size)
					VALUES(?,?,?,?,?,?)`, vid, i+1, name, in, out, len(in)); err != nil {
					bad = "测试点写入失败：" + err.Error()
					break
				}
			}
			if bad != "" {
				_ = tx.Rollback()
				res.Failed = append(res.Failed, gin.H{"displayId": displayID, "title": m.Title, "reason": bad})
				continue
			}
			if err := tx.Commit(); err != nil {
				res.Failed = append(res.Failed, gin.H{"displayId": displayID, "title": m.Title, "reason": "提交失败：" + err.Error()})
				continue
			}
		}

		res.Imported = append(res.Imported, gin.H{
			"id": pid, "displayId": displayID, "originalId": originalID, "title": m.Title,
			"caseCount": caseCount, "renamed": renamed, "judgeMode": judgeMode,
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

package api

import (
	"archive/zip"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
)

// 评测详情增强：单点输入/输出/答案对比 + 测试数据下载

type caseDetail struct {
	Index      int    `json:"index"`
	Verdict    string `json:"verdict"`
	TimeMs     int    `json:"timeMs"`
	MemoryKb   int    `json:"memoryKb"`
	Score      int    `json:"score"`
	Message    string `json:"message"`
	DiffHint   string `json:"diffHint"`
	Input      string `json:"input"`
	UserOutput string `json:"userOutput"`
	Expected   string `json:"expected"`
	HasUserOut bool   `json:"hasUserOutput"`
	Truncated  bool   `json:"truncated"`
	// AnswerHidden 表示因为该点没通过，标准答案被隐藏
	AnswerHidden bool `json:"answerHidden"`
	Title      string `json:"problemTitle"`
	DisplayID  string `json:"problemDisplayId"`
}

func (a *API) subOf(id int64) (*model.Submission, error) {
	var s model.Submission
	err := a.db.QueryRow(`SELECT id, user_id, problem_id, language, status, verdict, score, total_cases
		FROM submissions WHERE id = ?`, id).
		Scan(&s.ID, &s.UserID, &s.ProblemID, &s.Language, &s.Status, &s.Verdict, &s.Score, &s.TotalCases)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// canSeeCaseIO 提交者本人、管理员、或已经 AC 过这道题的人可以看测试点数据
func (a *API) canSeeCaseIO(sub *model.Submission, me *model.User) bool {
	if me == nil {
		return false
	}
	if me.ID == sub.UserID || me.Role == "admin" {
		return true
	}
	var n int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM user_problem_status WHERE user_id = ? AND problem_id = ? AND status = 'solved'`,
		me.ID, sub.ProblemID).Scan(&n)
	return n > 0
}

func clampText(s string, limit int) (string, bool) {
	if len(s) <= limit {
		return s, false
	}
	return s[:limit] + "\n…（已截断，完整内容请下载数据包）", true
}

func (a *API) submissionCaseDetail(c *gin.Context) {
	id := atoi64(c.Param("id"))
	idx := int(atoi64(c.Param("idx")))
	sub, err := a.subOf(id)
	if err != nil {
		a.fail(c, 404, "提交不存在")
		return
	}
	me := a.currentUser(c)
	if !a.canSeeCaseIO(sub, me) {
		a.fail(c, 403, "只有提交者本人、管理员或已通过该题的人能看测试点数据")
		return
	}
	var d caseDetail
	var input, out, exp string
	err = a.db.QueryRow(`SELECT idx, verdict, time_ms, memory_kb, score, message, diff_hint,
			COALESCE(input_data,''), COALESCE(user_output,''), COALESCE(expected_output,'')
		FROM submission_cases WHERE submission_id = ? AND idx = ?`, id, idx).
		Scan(&d.Index, &d.Verdict, &d.TimeMs, &d.MemoryKb, &d.Score, &d.Message, &d.DiffHint, &input, &out, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		a.fail(c, 404, "这个测试点还没有结果")
		return
	}
	if err != nil {
		a.fail(c, 500, "读取失败")
		return
	}
	// 输入给 8KB 预览，输出/答案给 16KB
	var t1, t2, t3 bool
	d.Input, t1 = clampText(input, 8<<10)
	d.UserOutput, t2 = clampText(out, 16<<10)
	d.Expected, t3 = clampText(exp, 16<<10)
	d.Truncated = t1 || t2 || t3
	d.HasUserOut = strings.TrimSpace(out) != ""

	// 未通过的测试点不再回标准答案，防止直接抄答案；管理员保留完整视野
	if (me == nil || me.Role != "admin") && d.Verdict != "AC" {
		d.Expected = ""
		d.AnswerHidden = true
		d.Truncated = t1 || t2
	}

	var title, did string
	_ = a.db.QueryRow(`SELECT title, display_id FROM problems WHERE id = ?`, sub.ProblemID).Scan(&title, &did)
	d.Title, d.DisplayID = title, did
	a.ok(c, d)
}

// submissionCaseDownload 打包下载某测试点：input.txt / output.txt（你的输出）/ answer.txt
func (a *API) submissionCaseDownload(c *gin.Context) {
	id := atoi64(c.Param("id"))
	idx := int(atoi64(c.Param("idx")))
	sub, err := a.subOf(id)
	if err != nil {
		a.fail(c, 404, "提交不存在")
		return
	}
	me := a.currentUser(c)
	if !a.canSeeCaseIO(sub, me) {
		a.fail(c, 403, "没有权限下载这个测试点的数据")
		return
	}
	var did string
	_ = a.db.QueryRow(`SELECT display_id FROM problems WHERE id = ?`, sub.ProblemID).Scan(&did)
	var input, out, exp, verdict string
	err = a.db.QueryRow(`SELECT COALESCE(input_data,''), COALESCE(user_output,''), COALESCE(expected_output,''), verdict
		FROM submission_cases WHERE submission_id = ? AND idx = ?`, id, idx).Scan(&input, &out, &exp, &verdict)
	if err != nil {
		a.fail(c, 404, "这个测试点还没有数据")
		return
	}
	// 和详情页保持一致：非管理员看未通过的点，不给标准答案
	hideAnswer := (me == nil || me.Role != "admin") && verdict != "AC"

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-sub%d-case%d.zip"`, did, id, idx))
	zw := zip.NewWriter(c.Writer)
	defer zw.Close()
	writeZipFile(zw, fmt.Sprintf("%s_%d_%d.in", did, id, idx), input)
	writeZipFile(zw, fmt.Sprintf("%s_%d_%d.out", did, id, idx), out)
	if !hideAnswer {
		writeZipFile(zw, fmt.Sprintf("%s_%d_%d.ans", did, id, idx), exp)
	}
	writeZipFile(zw, "readme.txt", fmt.Sprintf(`FS OJ 测试点数据
题目：%s
提交：#%d
测试点：#%d

.in   测试输入
.out  你这次提交的输出
.ans  标准答案
命令：./your_program < %s_%d_%d.in
`, did, id, idx, did, id, idx))
}

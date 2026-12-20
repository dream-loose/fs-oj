package judge

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// 客户端判题模式（OJ_JUDGE_MODE=client）
// ------------------------------------------------
// 服务端自己不编译、不运行任何提交代码，而是把「提交源码 + 测试点输入」交给
// 校内机器上的判题节点；节点跑完只回传「程序输出 + 实测用时/内存」。
// 标准答案始终留在服务器上做比对，所以节点被改也拿不到答案，最多伪造自己的用时。
//
// 任务用租约（judge_leases）管理：节点领走后台账是 judging，
// 节点失联超过租约时长就回收成 pending，不会永远卡在「评测中」。

// NodeCase 下发给节点的一个测试点：只有输入，没有标准答案
type NodeCase struct {
	Index int    `json:"index"`
	Input string `json:"input"`
}

// NodeTask 一次判题任务
type NodeTask struct {
	SubmissionID  int64      `json:"submissionId"`
	ProblemID     int64      `json:"problemId"`
	Language      string     `json:"language"`
	Code          string     `json:"code"`
	TimeLimitMs   int        `json:"timeLimitMs"`
	MemoryLimitMb int        `json:"memoryLimitMb"`
	Cases         []NodeCase `json:"cases"`
	LeaseSec      int        `json:"leaseSec"`
}

// NodeCaseResult 节点回传的单点结果
type NodeCaseResult struct {
	Index    int    `json:"index"`
	Status   string `json:"status"` // ok | tle | mle | re | se
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	TimeMs   int    `json:"timeMs"`
	MemoryKb int    `json:"memoryKb"`
}

// NodeReport 节点回传的整次评测结果
type NodeReport struct {
	SubmissionID int64            `json:"submissionId"`
	Node         string           `json:"node"`
	CompileError string           `json:"compileError"`
	Cases        []NodeCaseResult `json:"cases"`
}

// ClaimTask 给判题节点取一条待评测提交。没有任务时返回 (nil, nil)。
func (e *Engine) ClaimTask(node string) (*NodeTask, error) {
	if e.cfg.JudgeMode != "client" {
		return nil, errors.New("当前服务端不是客户端判题模式")
	}
	if strings.TrimSpace(node) == "" {
		node = "unknown"
	}
	e.reapExpiredLeases()
	e.nodeSeen.Store(time.Now().Unix())

	tx, err := e.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var subID int64
	err = tx.QueryRow(`UPDATE submissions SET status='judging'
		WHERE id = (SELECT id FROM submissions WHERE status='pending' ORDER BY id LIMIT 1)
		RETURNING id`).Scan(&subID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(`INSERT INTO judge_leases(submission_id, node, claimed_at) VALUES(?,?,?)
		ON CONFLICT(submission_id) DO UPDATE SET node=excluded.node, claimed_at=excluded.claimed_at`,
		subID, node, store.Now()); err != nil {
		return nil, err
	}

	task := &NodeTask{SubmissionID: subID, LeaseSec: int(e.cfg.NodeLease.Seconds())}
	var judgeMode, checkerSource string
	if err := tx.QueryRow(`SELECT s.problem_id, s.language, s.source_code,
			p.time_limit_ms, p.memory_limit_mb, p.judge_mode, COALESCE(p.checker_source,'')
		FROM submissions s JOIN problems p ON p.id = s.problem_id WHERE s.id = ?`, subID).
		Scan(&task.ProblemID, &task.Language, &task.Code, &task.TimeLimitMs, &task.MemoryLimitMb,
			&judgeMode, &checkerSource); err != nil {
		return nil, err
	}

	// SPJ 的校验程序是服务端机密，客户端判题模式下没法下发，只能明确报错
	if judgeMode == "spj" && strings.TrimSpace(checkerSource) != "" {
		_ = tx.Rollback()
		e.finish(subID, "SE", 0, 0, 0, "", "该题使用自定义校验（SPJ），客户端判题暂不支持", 0)
		return nil, nil
	}

	rows, err := tx.Query(`SELECT c.idx, c.input_data
		FROM testdata_cases c
		JOIN (SELECT id FROM testdata_versions WHERE problem_id = ? ORDER BY version DESC LIMIT 1) v
		  ON c.version_id = v.id
		ORDER BY c.idx`, task.ProblemID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var c NodeCase
		if err := rows.Scan(&c.Index, &c.Input); err != nil {
			rows.Close()
			return nil, err
		}
		task.Cases = append(task.Cases, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(task.Cases) == 0 {
		_ = tx.Rollback()
		e.finish(subID, "SE", 0, 0, 0, "", "该题目还没有上传测试数据", 0)
		return nil, nil
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return task, nil
}

// SubmitNodeReport 收下节点回传的输出，在服务端和隐藏答案比对后落库。
func (e *Engine) SubmitNodeReport(rep NodeReport) error {
	if e.cfg.JudgeMode != "client" {
		return errors.New("当前服务端不是客户端判题模式")
	}
	e.nodeSeen.Store(time.Now().Unix())

	var leaseNode string
	if err := e.db.QueryRow(`SELECT node FROM judge_leases WHERE submission_id=?`, rep.SubmissionID).
		Scan(&leaseNode); err != nil {
		return errors.New("任务租约不存在或已过期，本次结果未被采纳")
	}
	_, _ = e.db.Exec(`DELETE FROM judge_leases WHERE submission_id=?`, rep.SubmissionID)

	var userID, problemID int64
	var lang string
	if err := e.db.QueryRow(`SELECT user_id, problem_id, language FROM submissions WHERE id=? AND status='judging'`,
		rep.SubmissionID).Scan(&userID, &problemID, &lang); err != nil {
		return errors.New("该提交已不在评测中，结果未被采纳")
	}

	cases, err := e.loadCases(problemID)
	if err != nil {
		e.finish(rep.SubmissionID, "SE", 0, 0, 0, "", "测试数据读取失败", 0)
		return err
	}
	if len(cases) == 0 {
		e.finish(rep.SubmissionID, "SE", 0, 0, 0, "", "该题目还没有上传测试数据", 0)
		return nil
	}

	// 编译错误：节点直接把编译器输出带回来
	if strings.TrimSpace(rep.CompileError) != "" {
		e.finish(rep.SubmissionID, "CE", 0, len(cases), 0, rep.CompileError, "", 0)
		e.refreshCounters(problemID, userID)
		return nil
	}

	byIdx := make(map[int]NodeCaseResult, len(rep.Cases))
	for _, r := range rep.Cases {
		byIdx[r.Index] = r
	}

	base := 100 / len(cases)
	extra := 100 - base*len(cases) // 100 除不尽时，前 extra 个点各多 1 分
	total, maxTime, maxMem := 0, 0, 0
	final := "AC"

	for caseIdx, c := range cases {
		caseBase := base
		if caseIdx < extra {
			caseBase = base + 1
		}

		run, ok := byIdx[c.idx]
		if !ok {
			cr := model.CaseResult{Index: c.idx, Verdict: "SE", Message: "判题节点没有返回这个测试点"}
			e.saveCase(rep.SubmissionID, caseIdx+1, cr, c.input, "", c.expected)
			if final == "AC" {
				final = "SE"
			}
			break
		}

		verdict := nodeVerdict(run)
		message := ""
		caseScore := 0

		// 只有程序正常跑完才比对输出，TLE/MLE/RE 不比对
		if verdict == "AC" {
			verdict = Compare(run.Stdout, c.expected)
		}
		if verdict == "AC" {
			caseScore = caseBase
		}
		if verdict != "AC" && verdict != "PE" {
			if final == "AC" {
				final = verdict
			}
			message = firstLine(run.Stderr)
			if message == "" {
				message = nodeStatusNote(run.Status)
			}
		}
		if verdict == "PE" && final == "AC" {
			final = "PE"
		}

		cr := model.CaseResult{
			Index: c.idx, Verdict: verdict, TimeMs: run.TimeMs, MemoryKb: run.MemoryKb,
			Score: caseScore, Message: message,
		}
		if verdict != "AC" && verdict != "PE" {
			cr.DiffHint = DiffHint(run.Stdout, c.expected)
		}
		e.saveCase(rep.SubmissionID, caseIdx+1, cr, c.input, run.Stdout, c.expected)

		total += caseScore
		if run.TimeMs > maxTime {
			maxTime = run.TimeMs
		}
		if run.MemoryKb > maxMem {
			maxMem = run.MemoryKb
		}
		_, _ = e.db.Exec(`UPDATE submissions SET score=?, time_used_ms=?, memory_used_kb=?, total_cases=? WHERE id=?`,
			total, maxTime, maxMem, len(cases), rep.SubmissionID)
	}

	if final == "AC" {
		total = 100
	}
	e.finish(rep.SubmissionID, final, total, len(cases), maxTime, "", "", maxMem)
	e.refreshCounters(problemID, userID)
	return nil
}

// NodeOnline 最近 90 秒内有节点来领过任务，就算节点在线
func (e *Engine) NodeOnline() bool {
	last := e.nodeSeen.Load()
	return last > 0 && time.Since(time.Unix(last, 0)) < 90*time.Second
}

// reapExpiredLeases 回收超时租约：提交退回 pending，等下一个节点重新领
func (e *Engine) reapExpiredLeases() {
	ttl := e.cfg.NodeLease
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	deadline := store.FmtTime(time.Now().Add(-ttl))

	rows, err := e.db.Query(`SELECT submission_id FROM judge_leases WHERE claimed_at < ?`, deadline)
	if err != nil {
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if len(ids) == 0 {
		return
	}

	for _, id := range ids {
		_, _ = e.db.Exec(`DELETE FROM judge_leases WHERE submission_id=?`, id)
		_, _ = e.db.Exec(`UPDATE submissions SET status='pending' WHERE id=? AND status='judging'`, id)
	}
	log.Printf("[judge] 回收 %d 条超时未回传的节点任务", len(ids))
}

func nodeVerdict(r NodeCaseResult) string {
	switch strings.ToLower(strings.TrimSpace(r.Status)) {
	case "ok", "accepted", "":
		return "AC"
	case "tle":
		return "TLE"
	case "mle":
		return "MLE"
	case "se":
		return "SE"
	default:
		return "RE"
	}
}

func nodeStatusNote(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "tle":
		return "超过时间限制"
	case "mle":
		return "超过内存限制"
	case "re":
		return "运行错误"
	case "se":
		return "评测节点内部错误"
	default:
		return ""
	}
}

// nodeStubClient 客户端判题模式下引擎不自己判题，这里只给健康检查一个占位实现
type nodeStubClient struct{}

func (nodeStubClient) Compile(context.Context, string, string) (string, string, error) {
	return "", "客户端判题模式：服务端不编译代码", nil
}

func (nodeStubClient) RunCase(context.Context, string, string, string, int, int) (CaseRun, error) {
	return CaseRun{Status: "Internal Error"}, errors.New("客户端判题模式：服务端不运行代码")
}

func (nodeStubClient) Checker(context.Context, string, string) (string, string, error) {
	return "", "客户端判题模式不支持 SPJ", nil
}

func (nodeStubClient) RunChecker(context.Context, string, string, string, string) (CaseRun, error) {
	return CaseRun{Status: "Internal Error"}, errors.New("客户端判题模式不支持 SPJ")
}

func (nodeStubClient) Release(context.Context, string) {}

func (nodeStubClient) Health(context.Context) (bool, string) {
	return true, fmt.Sprintf("客户端判题节点（%s）", "等待节点领取任务")
}

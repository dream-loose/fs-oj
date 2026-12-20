package judge

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fs-oj/backend/internal/config"
	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// Engine 判题队列：submissions.status='pending' 的行就是队列，worker 轮询认领。
// 不引入 Redis/MQ，单机自用足够，重启不丢任务（pending 会被重新捡起）。
type Engine struct {
	db     *sql.DB
	cfg    *config.Config
	client Client

	wg        sync.WaitGroup
	startedAt time.Time
	busy      int32
	wake      chan struct{}

	healthMu      sync.Mutex
	healthOn      bool
	healthVersion string
	healthAt      time.Time

	cpuMu     sync.Mutex
	cpuLast   float64
	cpuSample time.Time

	// 客户端判题模式：最近一次有节点来领任务的时间（秒级 unix 时间戳）
	nodeSeen atomic.Int64
}

func New(db *sql.DB, cfg *config.Config) *Engine {
	return &Engine{
		db:        db,
		cfg:       cfg,
		client:    NewClient(context.Background(), cfg.JudgeMode, cfg.GoJudgeURL, cfg.CPPCompiler, cfg.Sandbox),
		startedAt: time.Now(),
		wake:      make(chan struct{}, 1),
	}
}

func (e *Engine) Start(ctx context.Context) {
	if e.cfg.JudgeMode == "client" {
		// 客户端判题：本机不跑 worker，任务由学生机器上的 judge-node 领走
		log.Println("[judge] 客户端判题模式：等学生机器上的判题节点来领任务")
		return
	}
	// 上次进程退出时还在 judging 的，重置回 pending
	if res, err := e.db.Exec(`UPDATE submissions SET status='pending' WHERE status='judging'`); err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			log.Printf("[judge] 重置 %d 条中断的评测任务", n)
		}
	}
	for i := 0; i < e.cfg.Workers; i++ {
		e.wg.Add(1)
		go e.worker(ctx, i)
	}
}

func (e *Engine) Wait() { e.wg.Wait() }

// Notify 有新提交时叫醒一个空闲 worker，省掉 400ms 轮询间隔
func (e *Engine) Notify() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) worker(ctx context.Context, idx int) {
	defer e.wg.Done()
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-e.wake:
		case <-ticker.C:
			for {
				id, ok := e.claim()
				if !ok {
					break
				}
				e.process(ctx, id)
			}
		}
	}
}

// claim 原子地把最早的一条 pending 改成 judging
func (e *Engine) claim() (int64, bool) {
	var id int64
	err := e.db.QueryRow(`UPDATE submissions SET status='judging'
		WHERE id = (SELECT id FROM submissions WHERE status='pending' ORDER BY id LIMIT 1)
		RETURNING id`).Scan(&id)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("[judge] 认领任务失败: %v", err)
		}
		return 0, false
	}
	return id, true
}

type judgeCase struct {
	idx      int
	input    string
	expected string
}

func (e *Engine) process(ctx context.Context, subID int64) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[judge] 任务 %d panic: %v", subID, r)
			e.finish(subID, "SE", 0, 0, 0, "", "判题进程内部错误", 0)
		}
	}()

	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	atomic.AddInt32(&e.busy, 1)
	defer atomic.AddInt32(&e.busy, -1)

	var (
		userID, problemID                     int64
		lang, code, oldVerdict                string
		tlMs, mlMb                            int
		judgeMode, checkerLang, checkerSource string
	)
	err := e.db.QueryRow(`SELECT s.user_id, s.problem_id, s.language, s.source_code, s.verdict,
			p.time_limit_ms, p.memory_limit_mb, p.judge_mode, p.checker_lang, p.checker_source
		FROM submissions s JOIN problems p ON p.id = s.problem_id WHERE s.id = ?`, subID).
		Scan(&userID, &problemID, &lang, &code, &oldVerdict, &tlMs, &mlMb, &judgeMode, &checkerLang, &checkerSource)
	if err != nil {
		log.Printf("[judge] 读取提交 %d 失败: %v", subID, err)
		e.finish(subID, "SE", 0, 0, 0, "", "提交记录读取失败", 0)
		return
	}

	cases, err := e.loadCases(problemID)
	if err != nil {
		log.Printf("[judge] 读取测试数据失败: %v", err)
		e.finish(subID, "SE", 0, 0, 0, "", "测试数据读取失败", 0)
		return
	}
	if len(cases) == 0 {
		e.finish(subID, "SE", 0, 0, 0, "", "该题目还没有上传测试数据", 0)
		return
	}

	// 1. 编译
	artifact, compileMsg, err := e.client.Compile(ctx, lang, code)
	if err != nil {
		e.finish(subID, "SE", 0, len(cases), 0, "", err.Error(), 0)
		return
	}
	if compileMsg != "" {
		e.finish(subID, "CE", 0, len(cases), 0, compileMsg, "", 0)
		return
	}
	defer e.client.Release(context.Background(), artifact)

	// 2. SPJ
	checkerArtifact := ""
	if judgeMode == "spj" && strings.TrimSpace(checkerSource) != "" {
		ca, msg, cerr := e.client.Checker(ctx, checkerLangOrDefault(checkerLang), checkerSource)
		if cerr != nil {
			e.finish(subID, "SE", 0, len(cases), 0, "", "checker 启动失败: "+cerr.Error(), 0)
			return
		}
		if msg != "" {
			e.finish(subID, "SE", 0, len(cases), 0, "", "checker 编译失败: "+msg, 0)
			return
		}
		checkerArtifact = ca
		if ca != "" {
			defer e.client.Release(context.Background(), ca)
		}
	}

	// 3. 逐点评测
	base := 100 / len(cases)
	extra := 100 - base*len(cases) // 100 除不尽时，前 extra 个点各多 1 分
	results := make([]model.CaseResult, 0, len(cases))
	total, maxTime, maxMem := 0, 0, 0
	final := "AC"

	for caseIdx, c := range cases {
		caseBase := base
		if caseIdx < extra {
			caseBase = base + 1
		}
		run, rerr := e.client.RunCase(ctx, artifact, lang, c.input, tlMs, mlMb)
		if rerr != nil {
			final = "SE"
			results = append(results, model.CaseResult{Index: c.idx, Verdict: "SE", Message: rerr.Error()})
			e.saveCase(subID, len(results), results[len(results)-1], c.input, "", c.expected)
			break
		}

		verdict := mapStatus(run.Status)
		message := ""
		caseScore := 0

		if verdict == "AC" {
			switch {
			case checkerArtifact != "":
				cr, cerr := e.client.RunChecker(ctx, checkerArtifact, c.input, run.Stdout, c.expected)
				if cerr != nil {
					verdict, message = "SE", "checker 运行失败: "+cerr.Error()
				} else {
					switch cr.ExitCode {
					case 0:
						verdict = "AC"
					case 2:
						verdict = "PE"
					default:
						verdict = "WA"
						message = strings.TrimSpace(cr.Stderr)
					}
					if s, ok := parseScore(cr.Stdout); ok && cr.ExitCode == 0 {
						caseScore = s * caseBase / 100
					} else if cr.ExitCode == 0 {
						caseScore = caseBase
					}
				}
			case e.cfg.JudgeMode != "mock":
				verdict = Compare(run.Stdout, c.expected)
			default:
				// mock 模式不做文本比对，只验证链路
				verdict = "AC"
			}
			if verdict == "AC" && caseScore == 0 {
				caseScore = caseBase
			}
		}

		if verdict != "AC" && verdict != "PE" {
			caseScore = 0
			if final == "AC" {
				final = verdict
			}
			if message == "" {
				message = firstLine(run.Stderr)
			}
		}
		if verdict == "PE" && final == "AC" {
			final = "PE"
		}

		cr := model.CaseResult{Index: c.idx, Verdict: verdict, TimeMs: run.TimeMs, MemoryKb: run.MemoryKb, Score: caseScore, Message: message}
		diffHint := ""
		if verdict != "AC" && verdict != "PE" && checkerArtifact == "" {
			diffHint = DiffHint(run.Stdout, c.expected)
			cr.DiffHint = diffHint
		}
		results = append(results, cr)
		e.saveCase(subID, len(results), cr, c.input, run.Stdout, c.expected)

		total += caseScore
		if run.TimeMs > maxTime {
			maxTime = run.TimeMs
		}
		if run.MemoryKb > maxMem {
			maxMem = run.MemoryKb
		}
		// 每点都刷新一次，前端轮询就能看到进度
		_, _ = e.db.Exec(`UPDATE submissions SET score=?, time_used_ms=?, memory_used_kb=?, total_cases=? WHERE id=?`,
			total, maxTime, maxMem, len(cases), subID)
	}

	if final == "AC" {
		total = 100
	}
	e.finish(subID, final, total, len(cases), maxTime, "", "", maxMem)
	e.refreshCounters(problemID, userID)
}

func (e *Engine) loadCases(problemID int64) ([]judgeCase, error) {
	rows, err := e.db.Query(`SELECT c.idx, c.input_data, c.output_data
		FROM testdata_cases c
		JOIN (SELECT id FROM testdata_versions WHERE problem_id = ? ORDER BY version DESC LIMIT 1) v
		  ON c.version_id = v.id
		ORDER BY c.idx`, problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []judgeCase
	for rows.Next() {
		var c judgeCase
		if err := rows.Scan(&c.idx, &c.input, &c.expected); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (e *Engine) saveCase(subID int64, idx int, cr model.CaseResult, input, stdout, expected string) {
	// AC 的测试点也留一份输入，方便事后下载复现；输出只在没通过时保存，省空间
	userOut, expOut := "", ""
	if cr.Verdict != "AC" && cr.Verdict != "PE" {
		userOut = Clip(stdout)
		expOut = Clip(expected)
	}
	if _, err := e.db.Exec(`INSERT INTO submission_cases(submission_id, idx, verdict, time_ms, memory_kb, score, message,
			input_data, user_output, expected_output, diff_hint)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, subID, idx, cr.Verdict, cr.TimeMs, cr.MemoryKb, cr.Score, cr.Message,
		Clip(input), userOut, expOut, cr.DiffHint); err != nil {
		log.Printf("[judge] 写入测试点结果失败: %v", err)
	}
}

func (e *Engine) finish(subID int64, verdict string, score, totalCases, timeMs int, compileMsg, note string, memoryKb int) {
	if note != "" && compileMsg == "" {
		compileMsg = note
	}
	_, err := e.db.Exec(`UPDATE submissions
		SET status='finished', verdict=?, score=?, total_cases=?, time_used_ms=?, memory_used_kb=?,
		    compile_message=?, judged_at=?
		WHERE id=?`,
		verdict, score, totalCases, timeMs, memoryKb, compileMsg, store.Now(), subID)
	if err != nil {
		log.Printf("[judge] 收尾更新失败: %v", err)
	}
}

// refreshCounters 用聚合查询重算统计，重复判题/重测也不会把数字算歪
func (e *Engine) refreshCounters(problemID, userID int64) {
	_, _ = e.db.Exec(`UPDATE problems SET
			submit_count = (SELECT COUNT(*) FROM submissions WHERE problem_id = ?),
			accept_count = (SELECT COUNT(*) FROM submissions WHERE problem_id = ? AND verdict = 'AC')
		WHERE id = ?`, problemID, problemID, problemID)

	_, _ = e.db.Exec(`UPDATE users SET
			submit_count = (SELECT COUNT(*) FROM submissions WHERE user_id = ?),
			accept_count = (SELECT COUNT(*) FROM submissions WHERE user_id = ? AND verdict = 'AC'),
			solved_count = (SELECT COUNT(DISTINCT problem_id) FROM submissions WHERE user_id = ? AND verdict = 'AC')
		WHERE id = ?`, userID, userID, userID, userID)

	var attempts int
	var firstAC sql.NullString
	_ = e.db.QueryRow(`SELECT COUNT(*), MIN(CASE WHEN verdict='AC' THEN created_at END) FROM submissions WHERE user_id=? AND problem_id=?`,
		userID, problemID).Scan(&attempts, &firstAC)

	status := "attempted"
	if firstAC.Valid {
		status = "solved"
	}
	_, _ = e.db.Exec(`INSERT INTO user_problem_status(user_id, problem_id, status, attempts, first_ac_at, updated_at)
		VALUES(?,?,?,?,?,?)
		ON CONFLICT(user_id, problem_id) DO UPDATE SET
			status=excluded.status, attempts=excluded.attempts, first_ac_at=excluded.first_ac_at, updated_at=excluded.updated_at`,
		userID, problemID, status, attempts, firstAC, store.Now())
}

// RejudgeSubmission 重新排队单条提交
func (e *Engine) RejudgeSubmission(subID int64) error {
	if _, err := e.db.Exec(`DELETE FROM submission_cases WHERE submission_id=?`, subID); err != nil {
		return err
	}
	_, err := e.db.Exec(`UPDATE submissions SET status='pending', verdict='PENDING', score=0, time_used_ms=0,
		memory_used_kb=0, compile_message='', judged_at=NULL WHERE id=?`, subID)
	return err
}

// RejudgeProblem 重测某题全部提交，返回排队条数
func (e *Engine) RejudgeProblem(problemID int64) (int64, error) {
	if _, err := e.db.Exec(`DELETE FROM submission_cases WHERE submission_id IN (SELECT id FROM submissions WHERE problem_id=?)`, problemID); err != nil {
		return 0, err
	}
	res, err := e.db.Exec(`UPDATE submissions SET status='pending', verdict='PENDING', score=0, time_used_ms=0,
		memory_used_kb=0, compile_message='', judged_at=NULL WHERE problem_id=?`, problemID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// RejudgeContest 重测某场比赛的全部提交
func (e *Engine) RejudgeContest(contestID int64) (int64, error) {
	res, err := e.db.Exec(`UPDATE submissions SET status='pending', verdict='PENDING' WHERE contest_id=?`, contestID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (e *Engine) Health(ctx context.Context) (bool, string) {
	if e.cfg.JudgeMode == "client" {
		if e.NodeOnline() {
			return true, "client"
		}
		return false, "client"
	}
	e.healthMu.Lock()
	defer e.healthMu.Unlock()
	if !e.healthAt.IsZero() && time.Since(e.healthAt) < 10*time.Second {
		return e.healthOn, e.healthVersion
	}
	online, version := e.client.Health(ctx)
	e.healthOn, e.healthVersion, e.healthAt = online, version, time.Now()
	return online, version
}

func (e *Engine) Info(ctx context.Context) model.JudgeHealth {
	online, version := e.Health(ctx)

	var queue, running int
	_ = e.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE status='pending'`).Scan(&queue)
	_ = e.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE status='judging'`).Scan(&running)

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	return model.JudgeHealth{
		Online:      online,
		Mode:        e.cfg.JudgeMode,
		Version:     version,
		Workers:     e.cfg.Workers,
		Running:     int(atomic.LoadInt32(&e.busy)),
		QueueLength: queue,
		Uptime:      humanDuration(time.Since(e.startedAt)),
		CPUUsage:    e.cpuPercent(),
		MemoryUsage: float64(mem.Alloc) / (1 << 20),
	}
}

// cpuPercent 用两次采样之间的进程 CPU 时间差估算占用，首次调用返回 0
func (e *Engine) cpuPercent() float64 {
	e.cpuMu.Lock()
	defer e.cpuMu.Unlock()
	now := time.Now()
	used := procCPUSeconds()
	if !e.cpuSample.IsZero() {
		gap := now.Sub(e.cpuSample).Seconds()
		if gap > 0.2 {
			pct := (used - e.cpuLast) / gap * 100
			if pct < 0 {
				pct = 0
			}
			if pct > 100 {
				pct = 100
			}
			e.cpuLast, e.cpuSample = used, now
			return float64(int(pct*10)) / 10
		}
		return 0
	}
	e.cpuLast, e.cpuSample = used, now
	return 0
}

func mapStatus(status string) string {
	switch status {
	case "Accepted":
		return "AC"
	case "Time Limit Exceeded":
		return "TLE"
	case "Memory Limit Exceeded":
		return "MLE"
	case "Output Limit Exceeded":
		return "OLE"
	case "Nonzero Exit Status", "Signalled", "Runtime Error", "Dangerous Syscall", "Killed":
		return "RE"
	case "Internal Error", "File Error":
		return "SE"
	default:
		return "RE"
	}
}

func parseScore(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	line := strings.SplitN(s, "\n", 2)[0]
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 0 || n > 100 {
		return 0, false
	}
	return n, true
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return strings.SplitN(s, "\n", 2)[0]
}

func checkerLangOrDefault(lang string) string {
	if strings.TrimSpace(lang) == "" {
		return "cpp17"
	}
	return lang
}

func humanDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d 秒", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d 分钟", int(d.Minutes()))
	}
	return fmt.Sprintf("%d 小时 %d 分", int(d.Hours()), int(d.Minutes())%60)
}

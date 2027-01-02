package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// SSE 推送：提交判题进度 & 比赛榜单。
// 前端用 fetch + ReadableStream 读（这样可以带 Authorization 头，比 EventSource 干净），
// 断线会自动重连，重连失败再退回轮询。

const (
	sseCasePoll = 250 * time.Millisecond // 判题进度轮询数据库的间隔（只查本地 SQLite，很便宜）
	sseBoardGap = 2 * time.Second        // 榜单重算间隔
	sseMaxLife  = 20 * time.Minute       // 单条连接最长存活，防止浏览器忘了关
	ssePingGap  = 15 * time.Second       // 心跳注释，防止被中间层掐断
)

// sseStart 写好响应头并返回一个发送函数，返回 false 表示连接已经断了。
func sseStart(c *gin.Context) (func(v any) bool, func() bool) {
	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache, no-transform")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no") // nginx 之类不要缓冲
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Flush()

	send := func(v any) bool {
		b, err := json.Marshal(v)
		if err != nil {
			return true
		}
		if _, err := fmt.Fprintf(c.Writer, "data: %s\n\n", b); err != nil {
			return false
		}
		c.Writer.Flush()
		return true
	}
	ping := func() bool {
		if _, err := fmt.Fprint(c.Writer, ": ping\n\n"); err != nil {
			return false
		}
		c.Writer.Flush()
		return true
	}
	return send, ping
}

/* ------------------------------------------------------------------ */
/* 1) 提交判题进度                                                     */
/* ------------------------------------------------------------------ */

type sseCase struct {
	Index    int    `json:"index"`
	Verdict  string `json:"verdict"`
	TimeMs   int    `json:"timeMs"`
	MemoryKb int    `json:"memoryKb"`
	Score    int    `json:"score"`
}

type sseSubmission struct {
	ID             int64     `json:"id"`
	Status         string    `json:"status"`
	Verdict        string    `json:"verdict"`
	Score          int       `json:"score"`
	TimeUsedMs     int       `json:"timeUsedMs"`
	MemoryUsedKb   int       `json:"memoryUsedKb"`
	FinishedCases  int       `json:"finishedCases"`
	TotalCases     int       `json:"totalCases"`
	QueueAhead     int       `json:"queueAhead"`
	CompileMessage string    `json:"compileMessage"`
	Cases          []sseCase `json:"cases"`
	UpdatedAt      string    `json:"updatedAt"`
}

func (a *API) submissionSnapshot(id int64) (sseSubmission, bool) {
	var s sseSubmission
	var compileMsg string
	err := a.db.QueryRow(`SELECT status, verdict, score, time_used_ms, memory_used_kb, total_cases, COALESCE(compile_message,'')
		FROM submissions WHERE id = ?`, id).
		Scan(&s.Status, &s.Verdict, &s.Score, &s.TimeUsedMs, &s.MemoryUsedKb, &s.TotalCases, &compileMsg)
	if err != nil {
		return s, false
	}
	s.ID = id
	s.CompileMessage = compileMsg
	s.Cases = []sseCase{}
	if rows, err := a.db.Query(`SELECT idx, verdict, time_ms, memory_kb, score FROM submission_cases
		WHERE submission_id = ? ORDER BY idx`, id); err == nil {
		for rows.Next() {
			var cs sseCase
			if rows.Scan(&cs.Index, &cs.Verdict, &cs.TimeMs, &cs.MemoryKb, &cs.Score) == nil {
				s.Cases = append(s.Cases, cs)
			}
		}
		rows.Close()
	}
	s.FinishedCases = len(s.Cases)
	if s.Status == "pending" {
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE status IN ('pending','judging') AND id < ?`, id).Scan(&s.QueueAhead)
	}
	s.UpdatedAt = time.Now().Format("15:04:05")
	return s, true
}

// submissionStream GET /submissions/:id/stream
func (a *API) submissionStream(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, ok := a.submissionSnapshot(id); !ok {
		a.fail(c, 404, "提交不存在")
		return
	}
	send, ping := sseStart(c)
	defer func() { _ = recover() }()

	last := ""
	lastPing := time.Now()
	deadline := time.Now().Add(sseMaxLife)
	ticker := time.NewTicker(sseCasePoll)
	defer ticker.Stop()

	for {
		snap, ok := a.submissionSnapshot(id)
		if !ok {
			return
		}
		fp := fmt.Sprintf("%s|%s|%d|%d|%d|%s", snap.Status, snap.Verdict, snap.Score, snap.FinishedCases, snap.QueueAhead, snap.CompileMessage)
		if fp != last {
			last = fp
			if !send(snap) {
				return
			}
		}
		if snap.Status == "finished" {
			// 终态后再多推一次并结束，前端收到就断开
			return
		}
		select {
		case <-c.Request.Context().Done():
			return
		case <-ticker.C:
		}
		if time.Now().After(deadline) {
			return
		}
		if time.Since(lastPing) > ssePingGap {
			if !ping() {
				return
			}
			lastPing = time.Now()
		}
	}
}

/* ------------------------------------------------------------------ */
/* 2) 比赛榜单                                                         */
/* ------------------------------------------------------------------ */

// contestBoardStream GET /contests/:id/scoreboard/stream
func (a *API) contestBoardStream(c *gin.Context) {
	id := atoi64(c.Param("id"))
	ct, err := a.loadContest(id)
	if err != nil || !a.canSeeContest(ct, a.currentUser(c)) {
		a.fail(c, 404, "比赛不存在")
		return
	}
	send, _ := sseStart(c)

	last := ""
	deadline := time.Now().Add(sseMaxLife)
	ticker := time.NewTicker(sseBoardGap)
	defer ticker.Stop()

	for {
		// 比赛状态随时间变化：每次重算，不能沿用开连接时的旧状态
		ct.Status = contestStatus(ct.StartTime, ct.EndTime)
		board, err := a.buildScoreboard(c, id, ct)
		if err == nil {
			payload := gin.H{
				"board":     board,
				"status":    ct.Status,
				"frozen":    board.Frozen,
				"updatedAt": time.Now().Format("15:04:05"),
			}
			// 指纹只算「榜单内容」，不含时间戳，这样没变化就不重复推
			fpRaw, _ := json.Marshal(gin.H{"board": board, "frozen": board.Frozen, "status": ct.Status})
			if string(fpRaw) != last {
				last = string(fpRaw)
				if !send(payload) {
					return
				}
			}
		}
		// 比赛结束且已解封 → 再推一次就收尾
		if ct.Status == "ended" {
			return
		}
		select {
		case <-c.Request.Context().Done():
			return
		case <-ticker.C:
		}
		if time.Now().After(deadline) {
			return
		}
	}
}

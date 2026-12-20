// oj-judge-node：校园判题节点
//
// 流程：从服务端领任务（只拿测试点输入）→ 本机 g++ 编译运行 → 只回传程序输出和实测数字。
// 标准答案始终留在服务端，节点即使被改也拿不到答案。
//
// 用法：
//
//	oj-judge-node.exe -server http://10.0.0.5:8080 -token <服务端 data/judge_token.txt 里的值>
//
// 可选参数：-name 节点名  -compiler g++ 路径  -poll 空闲轮询秒数
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"fs-oj/backend/internal/judge"
)

type nodeClient struct {
	base  string
	token string
	name  string
	c     *http.Client
}

func main() {
	server := flag.String("server", "http://127.0.0.1:8080", "OJ 服务端地址")
	token := flag.String("token", "", "判题节点令牌（服务端 data/judge_token.txt）")
	name := flag.String("name", defaultNodeName(), "节点名称")
	compiler := flag.String("compiler", "g++", "C++ 编译器路径或命令名")
	poll := flag.Int("poll", 2, "空闲时轮询间隔（秒）")
	flag.Parse()

	if strings.TrimSpace(*token) == "" {
		fmt.Fprintln(os.Stderr, "[错误] 必须用 -token 指定判题节点令牌（服务端 data/judge_token.txt 里的那一串）")
		os.Exit(2)
	}

	if p, from := judge.ResolveCompiler(*compiler); p != "" {
		log.Printf("[节点] 编译器 %s（来自：%s）", p, from)
	} else {
		log.Printf("[节点] 警告：找不到编译器 %s，提交会全部编译失败", *compiler)
		log.Printf("[节点]       装好 MinGW-w64 后把 bin 加进 PATH，或用 -compiler 指定完整路径")
	}

	nc := judge.NewNative(*compiler, "auto")
	cl := &nodeClient{
		base:  strings.TrimRight(*server, "/"),
		token: *token,
		name:  *name,
		c:     &http.Client{Timeout: 90 * time.Second},
	}

	if err := cl.ping(); err != nil {
		log.Printf("[节点] 连不上服务端 %s：%v", *server, err)
		os.Exit(1)
	}
	log.Printf("[节点] %s 已连接 %s，开始等待任务", *name, *server)

	idle := time.Duration(*poll) * time.Second
	for {
		task, err := cl.claim()
		if err != nil {
			log.Printf("[节点] 领任务失败：%v（%s 后重试）", err, idle)
			time.Sleep(idle)
			continue
		}
		if task == nil {
			time.Sleep(idle)
			continue
		}

		log.Printf("[节点] 收到提交 #%d（题目 %d，%d 个测试点）", task.SubmissionID, task.ProblemID, len(task.Cases))
		start := time.Now()
		rep := runTask(nc, task)
		rep.Node = *name

		if err := cl.report(rep); err != nil {
			log.Printf("[节点] 提交 #%d 回传失败：%v", task.SubmissionID, err)
			continue
		}
		log.Printf("[节点] 提交 #%d 已回传（耗时 %s，有编译错误=%v）",
			task.SubmissionID, time.Since(start).Round(time.Millisecond), strings.TrimSpace(rep.CompileError) != "")
	}
}

func runTask(nc *judge.NativeClient, task *judge.NodeTask) judge.NodeReport {
	rep := judge.NodeReport{SubmissionID: task.SubmissionID}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()

	artifact, msg, err := nc.Compile(ctx, task.Language, task.Code)
	if err != nil {
		rep.CompileError = "编译启动失败：" + err.Error()
		return rep
	}
	if strings.TrimSpace(msg) != "" {
		rep.CompileError = msg
		return rep
	}
	defer nc.Release(context.Background(), artifact)

	for _, c := range task.Cases {
		run, err := nc.RunCase(ctx, artifact, task.Language, c.Input, task.TimeLimitMs, task.MemoryLimitMb)
		if err != nil {
			rep.Cases = append(rep.Cases, judge.NodeCaseResult{Index: c.Index, Status: "se", Stderr: err.Error()})
			continue
		}
		rep.Cases = append(rep.Cases, judge.NodeCaseResult{
			Index:    c.Index,
			Status:   statusOf(run.Status),
			Stdout:   judge.Clip(run.Stdout),
			Stderr:   clipSmall(run.Stderr),
			TimeMs:   run.TimeMs,
			MemoryKb: run.MemoryKb,
		})
	}
	return rep
}

func statusOf(status string) string {
	switch status {
	case "Accepted":
		return "ok"
	case "Time Limit Exceeded":
		return "tle"
	case "Memory Limit Exceeded":
		return "mle"
	case "Internal Error", "File Error":
		return "se"
	default:
		return "re"
	}
}

func clipSmall(s string) string {
	const max = 8192
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n…（已截断）"
}

func (h *nodeClient) do(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, h.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-Judge-Token", h.token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &e)
		if e.Message != "" {
			return fmt.Errorf("%s（HTTP %d）", e.Message, resp.StatusCode)
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func (h *nodeClient) ping() error {
	var r struct {
		OK   bool   `json:"ok"`
		Mode string `json:"mode"`
	}
	return h.do(http.MethodGet, "/api/v1/judge-node/ping", nil, &r)
}

func (h *nodeClient) claim() (*judge.NodeTask, error) {
	var r struct {
		Task *judge.NodeTask `json:"task"`
	}
	if err := h.do(http.MethodPost, "/api/v1/judge-node/claim", map[string]string{"node": h.name}, &r); err != nil {
		return nil, err
	}
	return r.Task, nil
}

func (h *nodeClient) report(rep judge.NodeReport) error {
	return h.do(http.MethodPost, "/api/v1/judge-node/report", rep, nil)
}

func defaultNodeName() string {
	h, err := os.Hostname()
	if err != nil || strings.TrimSpace(h) == "" {
		return "judge-node"
	}
	return h
}

package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// GoJudge 是 go-judge 的 HTTP 客户端（https://github.com/criyle/go-judge）。
// 只用到两个接口：POST /run 执行、DELETE /file/{id} 释放缓存产物。
type GoJudge struct {
	BaseURL  string
	Compiler string
	http     *http.Client
}

func NewGoJudge(baseURL, compiler string) *GoJudge {
	return &GoJudge{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		Compiler: compiler,
		http:     &http.Client{Timeout: 60 * time.Second},
	}
}

type gjFile struct {
	Content *string `json:"content,omitempty"`
	Name    string  `json:"name,omitempty"`
	Max     int64   `json:"max,omitempty"`
}

type gjCopyInFile struct {
	Content *string `json:"content,omitempty"`
	FileID  string  `json:"fileId,omitempty"`
}

type gjCmd struct {
	Args          []string                `json:"args"`
	Env           []string                `json:"env,omitempty"`
	Files         []gjFile                `json:"files,omitempty"`
	CPULimit      int64                   `json:"cpuLimit,omitempty"`    // ns
	ClockLimit    int64                   `json:"clockLimit,omitempty"`  // ns
	MemoryLimit   int64                   `json:"memoryLimit,omitempty"` // byte
	StackLimit    int64                   `json:"stackLimit,omitempty"`
	ProcLimit     int64                   `json:"procLimit,omitempty"`
	CopyIn        map[string]gjCopyInFile `json:"copyIn,omitempty"`
	CopyOut       []string                `json:"copyOut,omitempty"`
	CopyOutCached []string                `json:"copyOutCached,omitempty"`
}

type gjRequest struct {
	Cmd []gjCmd `json:"cmd"`
}

type gjResult struct {
	Status     string   `json:"status"`
	ExitStatus int      `json:"exitStatus"`
	Time       int64    `json:"time"`    // ns，CPU 时间
	RunTime    int64    `json:"runTime"` // ns，墙钟时间
	Memory     int64    `json:"memory"`  // KB
	Files      []string `json:"files"`
	FileIDs    []string `json:"fileIds"`
	Error      string   `json:"error"`
}

type gjResponse struct {
	Results []gjResult `json:"results"`
	Error   string     `json:"error"`
}

func (g *GoJudge) post(ctx context.Context, path string, payload any) (*gjResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 go-judge 失败: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("go-judge 返回 %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out gjResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("解析 go-judge 响应失败: %w", err)
	}
	if out.Error != "" {
		return nil, fmt.Errorf("go-judge 内部错误: %s", out.Error)
	}
	if len(out.Results) == 0 {
		return nil, fmt.Errorf("go-judge 未返回结果")
	}
	return &out, nil
}

func (g *GoJudge) Compile(ctx context.Context, lang, code string) (string, string, error) {
	std, ok := cppStdFlag(lang)
	if !ok {
		return "", "当前支持 C++14 / C++17 / C++20", nil
	}
	args := []string{g.Compiler, "main.cpp", "-Ofast", "-funroll-loops", "-fno-stack-protector",
		"-std=" + std, "-static", "-o", "main"}
	req := gjRequest{Cmd: []gjCmd{{
		Args: args,
		Env:  []string{"PATH=/usr/bin:/bin:/usr/local/bin", "LANG=C"},
		Files: []gjFile{
			{Content: strPtr("")},
			{Name: "stdout", Max: 1 << 16},
			{Name: "stderr", Max: 1 << 16},
		},
		CPULimit:      10 * int64(time.Second),
		ClockLimit:    20 * int64(time.Second),
		MemoryLimit:   1024 << 20,
		StackLimit:    256 << 20,
		ProcLimit:     64,
		CopyIn:        map[string]gjCopyInFile{"main.cpp": {Content: &code}},
		CopyOutCached: []string{"main"},
	}}}

	resp, err := g.post(ctx, "/run", req)
	if err != nil {
		return "", "", err
	}
	r := resp.Results[0]
	stderr := ""
	if len(r.Files) > 2 {
		stderr = r.Files[2]
	}
	ok = r.Status == "Accepted" && r.ExitStatus == 0 && len(r.FileIDs) > 0
	if !ok {
		msg := stderr
		if msg == "" {
			msg = fmt.Sprintf("编译失败（%s，退出码 %d）", r.Status, r.ExitStatus)
		}
		return "", msg, nil
	}
	return r.FileIDs[0], "", nil
}

func (g *GoJudge) RunCase(ctx context.Context, artifact, lang, stdin string, timeLimitMs, memoryLimitMb int) (CaseRun, error) {
	if artifact == "" {
		return CaseRun{}, fmt.Errorf("编译产物为空")
	}
	outLimit := int64(64 << 20)
	req := gjRequest{Cmd: []gjCmd{{
		Args: []string{"main"},
		Env:  []string{"PATH=/usr/bin:/bin", "LANG=C"},
		Files: []gjFile{
			{Content: &stdin},
			{Name: "stdout", Max: outLimit},
			{Name: "stderr", Max: 8192},
		},
		CPULimit:    int64(timeLimitMs) * int64(time.Millisecond),
		ClockLimit:  int64(timeLimitMs) * int64(time.Millisecond) * 2,
		MemoryLimit: int64(memoryLimitMb) << 20,
		StackLimit:  256 << 20,
		ProcLimit:   64,
		CopyIn:      map[string]gjCopyInFile{"main": {FileID: artifact}},
		CopyOut:     []string{"stdout", "stderr"},
	}}}

	resp, err := g.post(ctx, "/run", req)
	if err != nil {
		return CaseRun{}, err
	}
	return toCaseRun(resp.Results[0]), nil
}

func (g *GoJudge) Checker(ctx context.Context, lang, source string) (string, string, error) {
	if source == "" {
		return "", "checker 源码为空", nil
	}
	args := []string{g.Compiler, "checker.cpp", "-O2", "-std=gnu++17", "-static", "-o", "checker"}
	req := gjRequest{Cmd: []gjCmd{{
		Args: args,
		Env:  []string{"PATH=/usr/bin:/bin:/usr/local/bin", "LANG=C"},
		Files: []gjFile{
			{Content: strPtr("")},
			{Name: "stdout", Max: 1 << 16},
			{Name: "stderr", Max: 1 << 16},
		},
		CPULimit:      10 * int64(time.Second),
		ClockLimit:    20 * int64(time.Second),
		MemoryLimit:   1024 << 20,
		ProcLimit:     64,
		CopyIn:        map[string]gjCopyInFile{"checker.cpp": {Content: &source}},
		CopyOutCached: []string{"checker"},
	}}}
	resp, err := g.post(ctx, "/run", req)
	if err != nil {
		return "", "", err
	}
	r := resp.Results[0]
	if r.Status != "Accepted" || r.ExitStatus != 0 || len(r.FileIDs) == 0 {
		msg := ""
		if len(r.Files) > 2 {
			msg = r.Files[2]
		}
		if msg == "" {
			msg = fmt.Sprintf("checker 编译失败（%s）", r.Status)
		}
		return "", msg, nil
	}
	return r.FileIDs[0], "", nil
}

func (g *GoJudge) RunChecker(ctx context.Context, artifact, input, output, answer string) (CaseRun, error) {
	if artifact == "" {
		return CaseRun{}, fmt.Errorf("checker 未编译")
	}
	req := gjRequest{Cmd: []gjCmd{{
		Args: []string{"checker", "input.txt", "output.txt", "answer.txt"},
		Env:  []string{"PATH=/usr/bin:/bin"},
		Files: []gjFile{
			{Content: strPtr("")},
			{Name: "stdout", Max: 1 << 16},
			{Name: "stderr", Max: 8192},
		},
		CPULimit:    int64(5 * time.Second),
		ClockLimit:  int64(10 * time.Second),
		MemoryLimit: 512 << 20,
		ProcLimit:   32,
		CopyIn: map[string]gjCopyInFile{
			"checker":    {FileID: artifact},
			"input.txt":  {Content: &input},
			"output.txt": {Content: &output},
			"answer.txt": {Content: &answer},
		},
		CopyOut: []string{"stdout", "stderr"},
	}}}
	resp, err := g.post(ctx, "/run", req)
	if err != nil {
		return CaseRun{}, err
	}
	return toCaseRun(resp.Results[0]), nil
}

func (g *GoJudge) Release(ctx context.Context, artifact string) {
	if artifact == "" {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, g.BaseURL+"/file/"+artifact, nil)
	if err != nil {
		return
	}
	resp, err := g.http.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

func (g *GoJudge) Health(ctx context.Context) (bool, string) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	probe := "ok"
	req := gjRequest{Cmd: []gjCmd{{
		Args:    []string{"/bin/echo", "ok"},
		Files:   []gjFile{{Content: strPtr("")}, {Name: "stdout", Max: 1024}},
		CopyOut: []string{"stdout"},
	}}}
	resp, err := g.post(ctx, "/run", req)
	if err != nil {
		return false, "go-judge 未连接"
	}
	if resp.Results[0].Status == "Accepted" {
		return true, "go-judge (" + g.BaseURL + ")"
	}
	_ = probe
	return false, "go-judge 状态异常"
}

func toCaseRun(r gjResult) CaseRun {
	out := CaseRun{Status: r.Status, ExitCode: r.ExitStatus}
	if len(r.Files) > 0 {
		out.Stdout = r.Files[0]
	}
	if len(r.Files) > 1 {
		out.Stderr = r.Files[1]
	}
	ns := r.RunTime
	if ns == 0 {
		ns = r.Time
	}
	out.TimeMs = int((ns + int64(time.Millisecond) - 1) / int64(time.Millisecond))
	out.MemoryKb = int(r.Memory)
	return out
}

func strPtr(s string) *string { return &s }

package judge

import "context"

// CaseRun 一次单点运行的原始结果（status 用 go-judge 的原始状态名）
type CaseRun struct {
	Status   string
	ExitCode int
	TimeMs   int
	MemoryKb int
	Stdout   string
	Stderr   string
}

// Client 抽象的判题后端：mock 用于本地无沙箱时跑通流程，gojudge 走真实沙箱。
type Client interface {
	// Compile 编译源码；message 非空表示编译错误（CE），artifact 是后续运行用的产物标识
	Compile(ctx context.Context, lang, code string) (artifact string, message string, err error)
	// RunCase 用给定的 stdin 跑一次程序
	RunCase(ctx context.Context, artifact, lang, stdin string, timeLimitMs, memoryLimitMb int) (CaseRun, error)
	// Checker 编译 SPJ（返回产物标识）；message 非空表示编译失败
	Checker(ctx context.Context, lang, source string) (artifact string, message string, err error)
	// RunChecker 用标准 SPJ 协议判定一次：argv = input, output, answer
	RunChecker(ctx context.Context, artifact, input, output, answer string) (CaseRun, error)
	// Release 释放编译产物（远端缓存）
	Release(ctx context.Context, artifact string)
	// Health 探测判题机是否可用
	Health(ctx context.Context) (online bool, version string)
}

func NewClient(ctx context.Context, mode, baseURL, compiler, sandboxMode string) Client {
	if mode == "client" {
		// 客户端判题：编译运行都在学生机器上，服务端只占位，永远报“在线”由节点心跳决定
		return nodeStubClient{}
	}
	if mode == "native" {
		return NewNative(compiler, sandboxMode)
	}
	if mode == "gojudge" {
		c := NewGoJudge(baseURL, compiler)
		if online, _ := c.Health(ctx); !online {
			// 连不上也不退出，页面上的"评测机离线"会体现出来，恢复后自动可用
			return c
		}
		return c
	}
	return &MockClient{}
}

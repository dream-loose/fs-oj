package judge

import (
	"context"
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"
)

// MockClient 在没有 go-judge（比如 Windows 本机）时使用：
// 不真正执行代码，只按源码里的特征给出确定性的结果，用来验证"提交 -> 判题 -> 展示"整条链路。
// 真实评测请把 OJ_JUDGE_MODE 设为 gojudge。
type MockClient struct{}

var mainFuncRe = regexp.MustCompile(`(?m)\b(int\s+main|main\s*\()`)

func (m *MockClient) Compile(_ context.Context, lang, code string) (string, string, error) {
	if lang != "cpp17" && lang != "cpp" {
		return "", "当前只支持 C++（cpp17）", nil
	}
	needsHeader := strings.Contains(code, "cout") || strings.Contains(code, "cin") ||
		strings.Contains(code, "printf") || strings.Contains(code, "scanf")
	if needsHeader && !strings.Contains(code, "#include") {
		return "", "main.cpp:1:1: error: 'cout' was not declared in this scope\n   1 | int main(){ cout << 1 }\n     |             ^~~~\n", nil
	}
	if !mainFuncRe.MatchString(code) {
		line := 1
		for i, l := range strings.Split(code, "\n") {
			if strings.Contains(l, "cout") || strings.Contains(l, "printf") {
				line = i + 1
				break
			}
		}
		return "", fmt.Sprintf("main.cpp:%d:1: error: expected ';' before 'cout'\n   %d |     cout << a + b;\n", line, line), nil
	}
	return fmt.Sprintf("mock-%d", hashOf(code)), "", nil
}

func (m *MockClient) RunCase(_ context.Context, artifact, _ string, stdin string, timeLimitMs, _ int) (CaseRun, error) {
	// mock 不执行代码：合法代码一律 AC，耗时/内存用输入长度做确定性抖动，
	// 保证界面上的数字稳定可复现。真实结果把 OJ_JUDGE_MODE 换成 gojudge。
	res := CaseRun{
		Status:   "Accepted",
		ExitCode: 0,
		TimeMs:   6 + int(hashOf(artifact)%40),
		MemoryKb: 2048 + int(hashOf(stdin+artifact)%3072),
	}
	return res, nil
}

func (m *MockClient) Checker(_ context.Context, _ string, source string) (string, string, error) {
	if strings.TrimSpace(source) == "" {
		return "", "checker 源码为空", nil
	}
	if !mainFuncRe.MatchString(source) {
		return "", "checker.cpp:1:1: error: expected 'int main'", nil
	}
	return "mock-checker", "", nil
}

func (m *MockClient) RunChecker(_ context.Context, _, _, _, _ string) (CaseRun, error) {
	return CaseRun{Status: "Accepted", ExitCode: 0, Stdout: "100", TimeMs: 1, MemoryKb: 512}, nil
}

func (m *MockClient) Release(context.Context, string) {}

func (m *MockClient) Health(context.Context) (bool, string) {
	return true, "mock-judge（未接入 go-judge）"
}

func hashOf(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

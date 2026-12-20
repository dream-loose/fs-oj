//go:build !linux

package judge

// 非 Linux 平台没有 unshare，直接返回不可用，native 模式退回无隔离执行。
type sandboxRunner struct {
	ok     bool
	reason string
}

func detectSandbox() *sandboxRunner {
	return &sandboxRunner{reason: "当前系统不是 Linux，native 模式无隔离"}
}

func (r *sandboxRunner) String() string {
	if r == nil || !r.ok {
		return "无沙箱"
	}
	return ""
}

func (r *sandboxRunner) prepare(bin, workDir string) (string, []string, func(), error) {
	return "", nil, func() {}, nil
}

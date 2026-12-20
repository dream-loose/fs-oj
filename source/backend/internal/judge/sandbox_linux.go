//go:build linux

package judge

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// sandboxRunner 是 native 模式的轻量沙箱：用非特权 user namespace + mount namespace
// 拼一个最小 rootfs（只读挂 /lib /lib64 /usr/lib），chroot 进去跑选手程序，
// 同时 unshare --net 断网、--pid 隔离进程、--kill-child 退出时带走子进程。
//
// 它挡得住：读宿主任意文件、写宿主文件、联网、fork 炸弹的父进程残留。
// 挡不住：CPU/内存的硬限制（靠外层 prlimit）、内核漏洞逃逸。
// 真要跑陌生人的代码，还是得上 go-judge / Docker。
type sandboxRunner struct {
	unshare string // /usr/bin/unshare
	bash    string // /bin/bash
	ok      bool
	reason  string
}

func detectSandbox() *sandboxRunner {
	r := &sandboxRunner{}
	if u, err := exec.LookPath("unshare"); err == nil {
		r.unshare = u
	}
	if b, err := exec.LookPath("bash"); err == nil {
		r.bash = b
	}
	if r.unshare == "" || r.bash == "" {
		r.reason = "系统里没有 unshare/bash，退回无隔离执行"
		return r
	}
	// 自测：能不能起 user+mount+pid+net 命名空间
	probe, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(probe, r.unshare,
		"--user", "--map-root-user", "--mount", "--pid", "--fork", "--net", "true").CombinedOutput()
	if err != nil {
		r.reason = "unshare 不可用（" + strings.TrimSpace(string(out)) + "），退回无隔离执行"
		return r
	}
	r.ok = true
	r.reason = "unshare user+mount+pid+net 隔离"
	return r
}

// String 给 /admin/judge 展示用
func (r *sandboxRunner) String() string {
	if r == nil || !r.ok {
		if r != nil && r.reason != "" {
			return "无沙箱（" + r.reason + "）"
		}
		return "无沙箱"
	}
	return "unshare 轻量沙箱（只读库 + chroot + 断网）"
}

// prepare 把可执行文件塞进一个最小 rootfs，返回要执行的命令前缀与清理函数
func (r *sandboxRunner) prepare(bin, workDir string) (cmdName string, cmdArgs []string, cleanup func(), err error) {
	box, err := os.MkdirTemp("", "fs-oj-box-")
	if err != nil {
		return "", nil, nil, err
	}
	cleanup = func() { os.RemoveAll(box) }

	for _, d := range []string{"lib", "lib64", "usr/lib", "tmp", "dev", "work"} {
		if err := os.MkdirAll(filepath.Join(box, d), 0o755); err != nil {
			cleanup()
			return "", nil, nil, err
		}
	}
	// 拷贝可执行文件（比 bind 更简单，体积只有几十 KB）
	prog := filepath.Join(box, "work", "prog")
	if err := copyFile(bin, prog, 0o755); err != nil {
		cleanup()
		return "", nil, nil, err
	}
	// 输入输出留在宿主 workDir，通过 fd 直接继承，不用进 box

	script := fmt.Sprintf(`set -e
B=%[1]q
mount --bind /lib "$B/lib"
mount -o remount,bind,ro "$B/lib" 2>/dev/null || true
mount --bind /lib64 "$B/lib64"
mount -o remount,bind,ro "$B/lib64" 2>/dev/null || true
mount --bind /usr/lib "$B/usr/lib"
mount -o remount,bind,ro "$B/usr/lib" 2>/dev/null || true
mount -t tmpfs tmpfs "$B/tmp"
: > "$B/dev/null" && mount --bind /dev/null "$B/dev/null"
: > "$B/dev/urandom" && mount --bind /dev/urandom "$B/dev/urandom"
exec chroot "$B" /work/prog
`, box)
	scriptPath := filepath.Join(box, "run.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		cleanup()
		return "", nil, nil, err
	}

	args := []string{
		"--user", "--map-root-user",
		"--mount", "--pid", "--fork", "--net", "--kill-child",
		"--", r.bash, scriptPath,
	}
	return r.unshare, args, cleanup, nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, mode)
}

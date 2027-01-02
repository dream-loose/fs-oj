package judge

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// NativeClient 直接在宿主机上编译运行：不需要 go-judge / Docker，
// 但**没有沙箱隔离**，只适合自己一个人的机器（OJ_JUDGE_MODE=native 才启用）。
// 用 prlimit（存在时）限制地址空间与 CPU 秒数，用墙钟超时兜底。
type NativeClient struct {
	compiler   string
	prlimit    string
	sandbox    *sandboxRunner
	useSandbox bool
}

// sandboxMode: auto（能隔离就隔离）| on（强制，隔离不了就报错）| off（关掉）
func NewNative(compiler, sandboxMode string) *NativeClient {
	if compiler == "" {
		compiler = "g++"
	}
	p, _ := exec.LookPath("prlimit")
	n := &NativeClient{compiler: compiler, prlimit: p, sandbox: detectSandbox()}
	switch sandboxMode {
	case "off":
		n.useSandbox = false
	case "on":
		n.useSandbox = true
	default:
		n.useSandbox = n.sandbox.ok
	}
	return n
}

// SandboxDesc 给评测机状态页显示
func (n *NativeClient) SandboxDesc() string {
	if !n.useSandbox {
		return "off"
	}
	if n.sandbox == nil || !n.sandbox.ok {
		return "unavailable"
	}
	return "unshare"
}

const nativeOutLimit = 64 << 20 // 单个输出最多留 64MB，防刷屏

// Windows 上可执行文件必须带 .exe：g++ -o main 产出的是 main.exe，
// 若还按 "main" 去 os.Stat 就会「找不到可执行文件」，每条提交都变成 SE。
var exeSuffix = func() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}()

// cppStdFlag 语言写法 → -std 参数；三个 C++ 标准都固定带 -O2 优化
func cppStdFlag(lang string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "", "cpp", "cpp17", "c++17", "gnu++17":
		return "gnu++17", true
	case "cpp14", "c++14", "gnu++14":
		return "gnu++14", true
	case "cpp20", "c++20", "gnu++20":
		return "gnu++20", true
	}
	return "", false
}

// compileArgs 选手程序的编译参数。
// 把「手写几十行 #pragma GCC optimize / target」那套直接下沉到编译器：
// 等价于默认带上 O3/Ofast、展开循环、指令集自适应，让弱一点的机器也能顶住。
func (n *NativeClient) compileArgs(lang, source, output string) []string {
	std, ok := cppStdFlag(lang)
	if !ok {
		std = "gnu++17"
	}
	args := []string{
		source,
		"-Ofast",              // = O3 + 快速数学 + 不保护浮点语义
		"-funroll-loops",      // 循环展开
		"-fno-stack-protector",
		"-march=native", // 按本机 CPU 出指令（AVX/AVX2 等），编完就地跑
		"-std=" + std,
		"-pipe",
		"-o", output,
	}
	if runtime.GOOS == "windows" {
		// MinGW 默认动态链接 libstdc++/libgcc，拷贝到别的机器或缺 DLL 会 0xc0000135；
		// 静态链接后单文件就能跑，代价是产物大几 MB。
		args = append([]string{"-static"}, args...)
	}
	return args
}

// checkerArgs 特殊评测程序的编译参数：这里绝不能吃 -ffast-math，
// 判浮点答案时会被优化改错，所以保持 O2、不动数学语义。
func (n *NativeClient) checkerArgs(lang, source, output string) []string {
	std, ok := cppStdFlag(lang)
	if !ok {
		std = "gnu++17"
	}
	args := []string{source, "-O2", "-std=" + std, "-pipe", "-o", output}
	if runtime.GOOS == "windows" {
		args = append([]string{"-static"}, args...)
	}
	return args
}

// Compile 编译到临时目录，artifact 就是该目录路径
func (n *NativeClient) Compile(ctx context.Context, lang, code string) (string, string, error) {
	if _, ok := cppStdFlag(lang); !ok {
		return "", "当前支持 C++14 / C++17 / C++20", nil
	}
	// 编译器本身没了，别让用户对着 "exec: g++: file not found" 猜
	if _, statErr := os.Stat(n.compiler); statErr != nil {
		if _, lookErr := exec.LookPath(n.compiler); lookErr != nil {
			return "", "这台机器上找不到 C++ 编译器（" + n.compiler + "），所以没法真判题。\n" +
				"Windows：双击 FS-OJ 目录下的「安装编译器.cmd」，它会下载 w64devkit 到 toolchain；\n" +
				"Linux：sudo apt install g++；\n" +
				"也可以设置环境变量 OJ_CPP_COMPILER 指向 g++.exe 的完整路径。", nil
		}
	}
	dir, err := os.MkdirTemp("", "fs-oj-build-")
	if err != nil {
		return "", "", fmt.Errorf("创建编译目录失败: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.cpp"), []byte(code), 0o644); err != nil {
		os.RemoveAll(dir)
		return "", "", fmt.Errorf("写入源码失败: %w", err)
	}

	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	args := n.compileArgs(lang, "main.cpp", "main"+exeSuffix)
	// 老 MinGW（<9）的 <filesystem> 有 bug，塞一份兼容 bits/stdc++.h 挡在前面
	if inc := n.shimInclude(dir, code); inc != "" {
		args = append([]string{"-I" + inc}, args...)
	}
	cmd := exec.CommandContext(cctx, n.compiler, args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err = cmd.Run()
	msg := strings.TrimSpace(out.String())
	if len(msg) > 4000 {
		msg = msg[:4000]
	}
	if cctx.Err() == context.DeadlineExceeded {
		os.RemoveAll(dir)
		return "", "编译超时（20s）", nil
	}
	if err != nil {
		os.RemoveAll(dir)
		if msg == "" {
			msg = "编译失败：" + err.Error()
		}
		if strings.Contains(msg, "fs_path.h") || strings.Contains(msg, "operator!= (operand types are 'std::filesystem") {
			msg += "\n\n—— 提示：这是 GCC 8.x 自带的 <filesystem> 头文件 bug，不是你的代码写错了。" +
				"\n   OJ 已经自动帮你绕开（默认不会把 <filesystem> 塞进来）；" +
				"\n   你在代码里显式写了 #include <filesystem>，所以绕不过去。" +
				"\n   竞赛题用不到文件系统，删掉那行就能过；想彻底解决就换个 WinLibs GCC 13 以上。"
		}
		return "", msg, nil
	}
	// 预热一次：Windows 上新生成的 exe 首次执行会被杀软/索引扫描拖住好几秒，
	// 那几秒不该算进测点时间，所以编译完先空跑一次（结果直接丢掉）。
	n.warmup(dir)
	return dir, "", nil
}

// warmup 编译产物空跑一次，吃掉首次执行的开销（杀软扫描、磁盘缓存等）
func (n *NativeClient) warmup(dir string) {
	bin := filepath.Join(dir, "main"+exeSuffix)
	if _, err := os.Stat(bin); err != nil {
		return
	}
	cctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("")
	var sink bytes.Buffer
	cmd.Stdout = &sink
	cmd.Stderr = &sink
	_ = cmd.Run()
}

// RunCase 用标准输入跑一次，返回 go-judge 风格的状态名
func (n *NativeClient) RunCase(ctx context.Context, artifact, lang, stdin string, timeLimitMs, memoryLimitMb int) (CaseRun, error) {
	return n.runBinary(ctx, filepath.Join(artifact, "main"+exeSuffix), artifact, stdin, timeLimitMs, memoryLimitMb)
}

func (n *NativeClient) runBinary(ctx context.Context, bin, dir, stdin string, timeLimitMs, memoryLimitMb int) (CaseRun, error) {
	if bin == "" {
		return CaseRun{}, fmt.Errorf("编译产物为空")
	}
	if _, err := os.Stat(bin); err != nil {
		return CaseRun{}, fmt.Errorf("找不到可执行文件 %s（编译没产出？）", filepath.Base(bin))
	}
	if timeLimitMs <= 0 {
		timeLimitMs = 1000
	}
	if memoryLimitMb <= 0 {
		memoryLimitMb = 256
	}

	// 墙钟超时给 2 倍时限 + 500ms，避免把读取输入的时间算进 TLE
	// 墙钟只当兜底：校园机器上杀毒扫描能让进程启动卡好几秒，真正的超时按 CPU 时间判
	wall := time.Duration(timeLimitMs)*2*time.Millisecond + 12000*time.Millisecond
	cctx, cancel := context.WithTimeout(ctx, wall)
	defer cancel()

	target, targs := bin, []string(nil)
	cleanup := func() {}
	if n.useSandbox && n.sandbox != nil && n.sandbox.ok {
		if sname, sargs, scl, serr := n.sandbox.prepare(bin, dir); serr == nil {
			target, targs, cleanup = sname, sargs, scl
		}
	}
	defer cleanup()

	name, args := target, targs
	if n.prlimit != "" {
		// --as：地址空间（留一点余量给运行时），--cpu：CPU 秒数（超了会被 SIGKILL）
		as := int64(memoryLimitMb+64) << 20
		cpu := (timeLimitMs + 999) / 1000
		name = n.prlimit
		args = []string{
			fmt.Sprintf("--as=%d", as),
			fmt.Sprintf("--cpu=%d", cpu),
			"--stack=268435456",
			"--nofile=256",
			"--",
			target,
		}
		args = append(args, targs...)
	}

	cmd := exec.CommandContext(cctx, name, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedWriter{buf: &stdout, limit: nativeOutLimit}
	cmd.Stderr = &limitedWriter{buf: &stderr, limit: 8192}

	start := time.Now()
	err := cmd.Run()
	elapsed := int(time.Since(start).Milliseconds())

	// 计时用 CPU 时间：墙钟里混着杀毒扫描、系统调度抖动，算到选手头上就是冤判 TLE
	cpuMs, exitCode := 0, 0
	if cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
		cpuMs = int(cmd.ProcessState.UserTime().Milliseconds() + cmd.ProcessState.SystemTime().Milliseconds())
	}
	if cpuMs <= 0 && exitCode != 0 {
		// 读不到 CPU 时间只在「进程异常结束」时才拿墙钟兜底；正常结束就是几乎不耗 CPU，
		// 这时若用墙钟，杀软卡住几秒也会被冤判成 TLE
		cpuMs = elapsed
	}
	if cpuMs <= 0 {
		cpuMs = 1
	}

	run := CaseRun{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		TimeMs: cpuMs,
	}
	if cmd.ProcessState != nil {
		run.ExitCode = cmd.ProcessState.ExitCode()
		run.MemoryKb = procMaxRSSKB(cmd.ProcessState)
	}

	// prlimit --cpu 到点会直接 SIGKILL，所以「被信号杀 + 用时到上限」要判成 TLE 而不是 RE
	if cctx.Err() == context.DeadlineExceeded || cpuMs > timeLimitMs {
		run.Status = "Time Limit Exceeded"
		run.TimeMs = timeLimitMs
		run.Stderr = ""
		return run, nil
	}
	if run.MemoryKb > memoryLimitMb*1024 {
		run.Status = "Memory Limit Exceeded"
		return run, nil
	}
	// 地址空间超限时 C++ 会抛 bad_alloc 直接 abort，这种要报 MLE 而不是 RE
	if run.ExitCode < 0 || run.ExitCode == 134 || strings.Contains(run.Stderr, "bad_alloc") || strings.Contains(run.Stderr, "Out of memory") {
		if strings.Contains(run.Stderr, "bad_alloc") || strings.Contains(run.Stderr, "Out of memory") {
			run.Status = "Memory Limit Exceeded"
			return run, nil
		}
	}
	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			run.Status = "Nonzero Exit Status"
			if run.Stderr == "" && run.ExitCode < 0 {
				run.Status = "Signalled"
				run.Stderr = fmt.Sprintf("进程被信号终止（%d），通常是内存超限或崩溃", -run.ExitCode)
			}
			return run, nil
		}
		return CaseRun{}, err
	}
	run.Status = "Accepted"
	return run, nil
}

func (n *NativeClient) Checker(ctx context.Context, lang, source string) (string, string, error) {
	if strings.TrimSpace(source) == "" {
		return "", "checker 源码为空", nil
	}
	dir, err := os.MkdirTemp("", "fs-oj-checker-")
	if err != nil {
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "checker.cpp"), []byte(source), 0o644); err != nil {
		os.RemoveAll(dir)
		return "", "", err
	}
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, n.compiler, n.checkerArgs(lang, "checker.cpp", "checker"+exeSuffix)...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(out.String())
		os.RemoveAll(dir)
		if msg == "" {
			msg = "checker 编译失败：" + err.Error()
		}
		return "", msg, nil
	}
	return dir, "", nil
}

// RunChecker 按传统 SPJ 协议：argv = input, output, answer；0=AC 2=PE 其它=WA
func (n *NativeClient) RunChecker(ctx context.Context, artifact, input, output, answer string) (CaseRun, error) {
	if artifact == "" {
		return CaseRun{}, fmt.Errorf("checker 未编译")
	}
	work, err := os.MkdirTemp("", "fs-oj-spj-")
	if err != nil {
		return CaseRun{}, err
	}
	defer os.RemoveAll(work)
	for name, content := range map[string]string{"input.txt": input, "output.txt": output, "answer.txt": answer} {
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), 0o644); err != nil {
			return CaseRun{}, err
		}
	}
	bin := filepath.Join(artifact, "checker"+exeSuffix)
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin, "input.txt", "output.txt", "answer.txt")
	cmd.Dir = work
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	run := CaseRun{Stdout: stdout.String(), Stderr: stderr.String()}
	err = cmd.Run()
	if cmd.ProcessState != nil {
		run.ExitCode = cmd.ProcessState.ExitCode()
	}
	run.Stdout = stdout.String()
	run.Stderr = stderr.String()
	if cctx.Err() == context.DeadlineExceeded {
		run.Status = "Time Limit Exceeded"
		return run, nil
	}
	run.Status = "Accepted"
	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return run, nil
		}
		return CaseRun{}, err
	}
	return run, nil
}

func (n *NativeClient) Release(ctx context.Context, artifact string) {
	if artifact != "" {
		os.RemoveAll(artifact)
	}
}

func (n *NativeClient) Health(ctx context.Context) (bool, string) {
	path, err := exec.LookPath(n.compiler)
	if err != nil {
		return false, "本机 PATH 里找不到 " + n.compiler + "（Windows 装 MinGW-w64，Linux 装 g++）"
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, path, "--version").Output()
	ver := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if err != nil || ver == "" {
		return true, "native (" + path + ")"
	}
	// "g++ (Ubuntu 11.4.0-1ubuntu1~22.04.3) 11.4.0" -> 保留首行关键信息
	if len(ver) > 60 {
		ver = ver[:60]
	}
	tag := "native " + ver
	if n.useSandbox && n.sandbox != nil && n.sandbox.ok {
		tag += " · sandbox: unshare"
	} else {
		tag += " · sandbox: off"
	}
	return true, tag
}

// limitedWriter 只保留前 limit 字节，避免输出刷爆内存
type limitedWriter struct {
	buf   *bytes.Buffer
	limit int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.buf.Len() < w.limit {
		remain := w.limit - w.buf.Len()
		if len(p) > remain {
			w.buf.Write(p[:remain])
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil
}

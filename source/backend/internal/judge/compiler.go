package judge

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// compilerCandidate 一个可能的编译器位置，from 用于在日志/自检里说明来源
type compilerCandidate struct {
	Path string
	From string
}

// ResolveCompiler 找 C++ 编译器，按「显式配置 → PATH → 包内 toolchain → 各平台常见安装位置」的顺序。
// 返回空字符串表示一个都没找到（native 模式下提交会全部编译失败）。
//
// 为什么要在包内找：Windows 用户经常装了 MinGW 但没加进 PATH，
// 或者把 w64devkit 解压到 OJ 目录里，这时没必要再让他改环境变量。
func ResolveCompiler(configured string) (path string, from string) {
	configured = strings.TrimSpace(configured)

	// 1) 配置了完整路径：存在就用，不存在继续往下找（不因为路径写错就整站判不了）
	if configured != "" && (strings.ContainsAny(configured, `/\`)) {
		if st, err := os.Stat(configured); err == nil && !st.IsDir() {
			return configured, "OJ_CPP_COMPILER 配置的路径"
		}
	}

	// 2) 包内 toolchain：FS-OJ/toolchain/<任意名字>/bin/g++
	//    自带编译器优先于 PATH：系统里那个老 g++（比如 8.x）不认 -std=gnu++20，会让 C++20 提交全 CE
	for _, c := range packagedCompilers() {
		if st, err := os.Stat(c.Path); err == nil && !st.IsDir() {
			return c.Path, c.From
		}
	}

	// 3) 名字进 PATH（g++ / g++.exe）
	name := configured
	if name == "" || strings.ContainsAny(name, `/\`) {
		name = "g++"
	}
	if p, err := exec.LookPath(name); err == nil {
		return p, "PATH"
	}

	// 4) 各平台常见安装位置
	for _, c := range platformCompilers() {
		if st, err := os.Stat(c.Path); err == nil && !st.IsDir() {
			return c.Path, c.From
		}
	}
	return "", ""
}

// packagedCompilers 包目录下可能被用户塞进来的编译器（toolchain 优先，根目录兜底）
func packagedCompilers() []compilerCandidate {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	var roots []string
	exeDir := filepath.Dir(exe) // .../server
	roots = append(roots,
		filepath.Join(filepath.Dir(exeDir), "toolchain"), // .../FS-OJ/toolchain
		filepath.Join(exeDir, "toolchain"),               // .../server/toolchain
		filepath.Dir(exeDir),                             // .../FS-OJ（直接解压到根目录的情况）
	)

	out := make([]compilerCandidate, 0, 8)
	for _, root := range roots {
		// toolchain/w64devkit/bin/g++.exe、toolchain/bin/g++.exe
		matches, _ := filepath.Glob(filepath.Join(root, "*", "bin", "g++"+exeSuffix))
		for _, m := range matches {
			out = append(out, compilerCandidate{Path: m, From: "包内 toolchain"})
		}
		for _, m := range matches {
			_ = m
		}
		direct := filepath.Join(root, "bin", "g++"+exeSuffix)
		out = append(out, compilerCandidate{Path: direct, From: "包内 toolchain"})
	}
	return out
}

// platformCompilers 常见安装路径（主要照顾 Windows 上「装了但没进 PATH」）
func platformCompilers() []compilerCandidate {
	var out []compilerCandidate
	if runtime.GOOS == "windows" {
		fixed := []string{
			`C:\w64devkit\bin\g++.exe`,
			`C:\msys64\mingw64\bin\g++.exe`,
			`C:\msys64\ucrt64\bin\g++.exe`,
			`C:\mingw64\bin\g++.exe`,
			`C:\MinGW\bin\g++.exe`,
			`C:\TDM-GCC-64\bin\g++.exe`,
			`C:\Program Files\Dev-Cpp\MinGW64\bin\g++.exe`,
			`C:\Program Files (x86)\Dev-Cpp\MinGW64\bin\g++.exe`,
			`C:\Program Files\CodeBlocks\MinGW\bin\g++.exe`,
			`C:\Program Files\mingw-w64\mingw64\bin\g++.exe`,
		}
		for _, p := range fixed {
			out = append(out, compilerCandidate{Path: p, From: "常见安装位置"})
		}
		if lad := os.Getenv("LOCALAPPDATA"); lad != "" {
			out = append(out,
				compilerCandidate{Path: filepath.Join(lad, `Programs\mingw64\bin\g++.exe`), From: "常见安装位置"},
				compilerCandidate{Path: filepath.Join(lad, `Microsoft\WinGet\Links\g++.exe`), From: "winget 安装"},
			)
		}
		if up := os.Getenv("USERPROFILE"); up != "" {
			out = append(out,
				compilerCandidate{Path: filepath.Join(up, `scoop\apps\gcc\current\bin\g++.exe`), From: "scoop 安装"},
				compilerCandidate{Path: filepath.Join(up, `w64devkit\bin\g++.exe`), From: "常见安装位置"},
			)
		}
		return out
	}
	// Linux / macOS：PATH 之外常见的位置
	for _, p := range []string{
		"/usr/bin/g++", "/usr/local/bin/g++", "/opt/homebrew/bin/g++",
		"/opt/local/bin/g++", "/usr/bin/g++-13", "/usr/bin/g++-12",
	} {
		out = append(out, compilerCandidate{Path: p, From: "常见安装位置"})
	}
	return out
}

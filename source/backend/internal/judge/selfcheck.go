package judge

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// SelfCheckStep 一步自检的结果。"status" 取 ok / fail / skip / info
type SelfCheckStep struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

// SelfCheckResult 判题链路自检：从「找编译器」一路走到「跑出一个 AC」，
// 哪一步断了就直接告诉你，省得对着一条 SE 猜。
type SelfCheckResult struct {
	Mode  string          `json:"mode"`
	OK    bool            `json:"ok"`
	Steps []SelfCheckStep `json:"steps"`
	Spent int             `json:"spentMs"`
	At    string          `json:"at"`
}

const selfCheckSource = `#include <iostream>
int main(){ long long a,b; if(!(std::cin>>a>>b)) return 0; std::cout<<a+b<<std::endl; return 0; }
`

func step(name, status, detail string) SelfCheckStep {
	return SelfCheckStep{Name: name, Status: status, Detail: detail}
}

// SelfCheck 用和正式判题完全相同的 Client 走一遍最小闭环。
func SelfCheck(ctx context.Context, mode, gojudgeURL, compiler, sandbox string) SelfCheckResult {
	begin := time.Now()
	res := SelfCheckResult{Mode: mode, At: time.Now().Format(time.RFC3339)}
	add := func(s SelfCheckStep) { res.Steps = append(res.Steps, s) }

	add(step("判题模式", "info", fmt.Sprintf("%s（%s/%s）", mode, runtime.GOOS, runtime.GOARCH)))

	if mode == "mock" {
		add(step("编译与运行", "skip", "mock 模式是假判题：不编译、不跑测试点，直接给结果。想真判题请用 start-oj.cmd（native）"))
		res.OK = true
		res.Spent = int(time.Since(begin).Milliseconds())
		return res
	}

	// 1) 编译器本身：先看能不能找到，再看能不能跑出版本号
	if mode == "native" {
		cc := compiler
		if cc == "" {
			cc = "g++"
		}
		path, err := exec.LookPath(cc)
		if err != nil {
			hint := "PATH 里找不到 " + cc
			if strings.ContainsAny(cc, `/\`) {
				hint = "编译器路径不存在：" + cc
			}
			add(step("找到编译器", "fail", hint+"\nWindows：装 MinGW-w64 或 w64devkit，把它的 bin 目录加进 PATH；\n然后在 _run.cmd 里设置 set OJ_CPP_COMPILER=D:\\mingw64\\bin\\g++.exe\nLinux：sudo apt install g++"))
			res.Spent = int(time.Since(begin).Milliseconds())
			return res
		}
		add(step("找到编译器", "ok", path))

		vctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		out, verr := exec.CommandContext(vctx, path, "--version").CombinedOutput()
		cancel()
		first := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
		if verr != nil || first == "" {
			add(step("编译器能运行", "fail", fmt.Sprintf("%v\n%s", verr, strings.TrimSpace(string(out)))))
			res.Spent = int(time.Since(begin).Milliseconds())
			return res
		}
		add(step("编译器能运行", "ok", first))
		add(step("可执行文件后缀", "info", fmt.Sprintf("本平台用 %q（Windows 上是 .exe，缺了会全部 SE）", exeSuffix)))
	} else {
		add(step("判题服务", "info", "评测转发到 "+gojudgeURL))
	}

	client := NewClient(ctx, mode, gojudgeURL, compiler, sandbox)

	// 2) 真编译一段 A+B
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	artifact, msg, err := client.Compile(cctx, "cpp17", selfCheckSource)
	if err != nil {
		add(step("编译 A+B", "fail", err.Error()))
		res.Spent = int(time.Since(begin).Milliseconds())
		return res
	}
	if msg != "" {
		add(step("编译 A+B", "fail", "编译器报错：\n"+msg))
		res.Spent = int(time.Since(begin).Milliseconds())
		return res
	}
	if artifact == "" {
		add(step("编译 A+B", "fail", "编译器没有任何输出，但也没产出可执行文件（是否装成了只有 gcc 没有 g++？）"))
		res.Spent = int(time.Since(begin).Milliseconds())
		return res
	}
	defer client.Release(context.Background(), artifact)
	add(step("编译 A+B", "ok", "编译通过"))

	// 3) 真跑一次
	run, rerr := client.RunCase(cctx, artifact, "cpp17", "1 2\n", 1000, 256)
	if rerr != nil {
		add(step("运行程序", "fail", rerr.Error()))
		res.Spent = int(time.Since(begin).Milliseconds())
		return res
	}
	if run.Status != "Accepted" {
		detail := "退出状态：" + run.Status
		if run.Stderr != "" {
			detail += "\nstderr：" + strings.TrimSpace(run.Stderr)
		}
		if run.Stdout != "" {
			detail += "\nstdout：" + strings.TrimSpace(run.Stdout)
		}
		add(step("运行程序", "fail", detail))
		res.Spent = int(time.Since(begin).Milliseconds())
		return res
	}
	add(step("运行程序", "ok", fmt.Sprintf("退出码 0，用时 %d ms", run.TimeMs)))

	// 4) 输出对不对
	got := strings.TrimSpace(run.Stdout)
	if got != "3" {
		add(step("输出比对", "fail", fmt.Sprintf("输入 1 2，期望 3，实际 %q", got)))
		res.Spent = int(time.Since(begin).Milliseconds())
		return res
	}
	add(step("输出比对", "ok", "输入 1 2 → 3，正确"))

	res.OK = true
	res.Spent = int(time.Since(begin).Milliseconds())
	return res
}

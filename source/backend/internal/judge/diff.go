package judge

import (
	"fmt"
	"strings"
)

const (
	maxStoredIO = 64 << 10 // 单段文本最多存 64KB，超出截断（自用题目足够）
	clipKeep    = 160      // 提示里引用片段的最大宽度
)

// Clip 把过长文本截断，并标明截断位置
func Clip(s string) string {
	if len(s) <= maxStoredIO {
		return s
	}
	return s[:maxStoredIO] + "\n…（超过 64KB，已截断）"
}

// DiffHint 找第一处不同，生成类似洛谷 "On line 2, column 3, read 5, expected 4" 的提示
func DiffHint(stdout, expected string) string {
	a := strings.Split(normalize(stdout), "\n")
	b := strings.Split(normalize(expected), "\n")

	line := -1
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			line = i
			break
		}
	}
	if line < 0 {
		if len(a) == len(b) {
			return "输出与答案逐行一致（差异只在行末空格或末尾空行）"
		}
		line = min(len(a), len(b))
		if len(a) < len(b) {
			return fmt.Sprintf("输出比答案少 %d 行：第 %d 行开始缺失，期望 `%s`",
				len(b)-len(a), line+1, quote(b[line]))
		}
		return fmt.Sprintf("输出比答案多 %d 行：第 %d 行开始多出 `%s`",
			len(a)-len(b), line+1, quote(a[line]))
	}

	got, want := a[line], b[line]
	col := 0
	for col < len(got) && col < len(want) && got[col] == want[col] {
		col++
	}
	var gotCh, wantCh string
	if col < len(got) {
		gotCh = string([]rune(got[col:])[0])
	} else {
		gotCh = "（行结束）"
	}
	if col < len(want) {
		wantCh = string([]rune(want[col:])[0])
	} else {
		wantCh = "（行结束）"
	}
	return fmt.Sprintf("第 %d 行第 %d 列：读到 `%s`，期望 `%s`（该行实际 `%s`，答案 `%s`）",
		line+1, col+1, gotCh, wantCh, quote(got), quote(want))
}

func quote(s string) string {
	s = strings.TrimRight(s, " \t")
	r := []rune(s)
	if len(r) <= clipKeep {
		return s
	}
	return string(r[:clipKeep]) + "…"
}

// VerdictText 给前端展示用的英文短语（对齐洛谷风格）
func VerdictText(v string) string {
	switch v {
	case "WA":
		return "Wrong Answer"
	case "TLE":
		return "Time Limit Exceeded"
	case "MLE":
		return "Memory Limit Exceeded"
	case "RE":
		return "Runtime Error"
	case "CE":
		return "Compile Error"
	case "PE":
		return "Presentation Error"
	case "SE":
		return "System Error"
	case "AC":
		return "Accepted"
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

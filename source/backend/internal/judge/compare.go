package judge

import "strings"

// Compare 普通比对：忽略行末空格、CRLF 差异和文件末尾多余空行。
// 返回 AC / PE（格式错误，内容对）/ WA。
func Compare(stdout, answer string) string {
	a := normalize(stdout)
	b := normalize(answer)
	if a == b {
		return "AC"
	}
	if strings.Join(strings.Fields(a), " ") == strings.Join(strings.Fields(b), " ") {
		return "PE"
	}
	return "WA"
}

func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	out := strings.Join(lines, "\n")
	out = strings.TrimRight(out, "\n")
	return out
}

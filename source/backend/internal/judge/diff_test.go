package judge

import (
	"strings"
	"testing"
)

func TestDiffHintEqual(t *testing.T) {
	// 归一化之后内容一致：只给一句兜底说明，不能报出假的「第几行第几列」
	for _, pair := range [][2]string{{"3\n", "3\n"}, {"3   \n\n", "3\n"}} {
		got := DiffHint(pair[0], pair[1])
		if strings.Contains(got, "第 1 行第") {
			t.Fatalf("内容一致时不应指到具体行列，得到 %q", got)
		}
		if got == "" {
			t.Fatalf("兜底情况下也应有一句说明，得到空字符串")
		}
	}
}

func TestCompareVerdicts(t *testing.T) {
	if v := Compare("3\n", "3\n"); v != "AC" {
		t.Fatalf("一致应为 AC，得到 %s", v)
	}
	// 行末空格、CRLF、末尾空行都算 AC
	if v := Compare("3  \r\n\r\n", "3\n"); v != "AC" {
		t.Fatalf("行末空格与 CRLF 应算 AC，得到 %s", v)
	}
	// 行内空格数量不同：内容一样但格式不同 → PE
	if v := Compare("1 2 3\n", "1  2 3\n"); v != "PE" {
		t.Fatalf("行内多余空格应为 PE，得到 %s", v)
	}
	if v := Compare("3\n", "4\n"); v != "WA" {
		t.Fatalf("内容不同应为 WA，得到 %s", v)
	}
}

func TestDiffHintColumn(t *testing.T) {
	got := DiffHint("51\n", "50\n")
	if !strings.Contains(got, "第 1 行") {
		t.Fatalf("应指出第 1 行，得到 %q", got)
	}
	if !strings.Contains(got, "读到 `1`") {
		t.Fatalf("应指出读到的字符 1，得到 %q", got)
	}
	if !strings.Contains(got, "期望 `0`") {
		t.Fatalf("应指出期望的字符 0，得到 %q", got)
	}
}

func TestDiffHintMissingLine(t *testing.T) {
	got := DiffHint("3\n", "3\n4\n")
	if !strings.Contains(got, "少") {
		t.Fatalf("输出比答案少一行时应提示缺失，得到 %q", got)
	}
}

func TestDiffHintExtraLine(t *testing.T) {
	got := DiffHint("3\n5\n", "3\n")
	if !strings.Contains(got, "多") {
		t.Fatalf("输出比答案多一行时应提示多出，得到 %q", got)
	}
}

func TestClip(t *testing.T) {
	short := strings.Repeat("a", 100)
	if Clip(short) != short {
		t.Fatal("短文本不应被改动")
	}
	long := strings.Repeat("b", maxStoredIO+1000)
	out := Clip(long)
	if !strings.Contains(out, "已截断") {
		t.Fatal("超长文本应带截断说明")
	}
	if len(out) > maxStoredIO+64 {
		t.Fatalf("截断后长度异常: %d", len(out))
	}
}

func TestVerdictText(t *testing.T) {
	cases := map[string]string{
		"AC":  "Accepted",
		"WA":  "Wrong Answer",
		"TLE": "Time Limit Exceeded",
	}
	for v, want := range cases {
		if got := VerdictText(v); got != want {
			t.Fatalf("%s 的文案应为 %q，得到 %q", v, want, got)
		}
	}
}

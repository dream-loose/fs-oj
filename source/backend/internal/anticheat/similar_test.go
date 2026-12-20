package anticheat

import (
	"strings"
	"testing"
)

const codeA = `#include <bits/stdc++.h>
using namespace std;
int main() {
    long long a, b;
    cin >> a >> b;
    cout << a + b << "\n";
    return 0;
}`

// 只改了变量名、注释、缩进：应该判成 renamed，且相似度很高
const codeRenamed = `#include <bits/stdc++.h>
using namespace std;
// 我自己的写法，绝对不是抄的
int main(){
    long long x , y ;
    cin>>x>>y;
    cout<<x+y<<"\n";
    return 0;
}`

// 完全无关的代码：相似度必须低
const codeDifferent = `#include <bits/stdc++.h>
using namespace std;
int main(){
    int n; vector<int> v; cin >> n;
    for (int i = 0; i < n; i++) { int t; cin >> t; v.push_back(t); }
    sort(v.begin(), v.end());
    for (int i = 0; i < n; i++) cout << v[i] << " ";
    return 0;
}`

func TestCompareIdentical(t *testing.T) {
	score, kind, shared := Compare(Build(codeA), Build(codeA))
	if score < 0.999 {
		t.Fatalf("同一份代码相似度应为 1，得到 %.3f", score)
	}
	if kind != KindIdentical {
		t.Fatalf("同一份代码应判 identical，得到 %s", kind)
	}
	if shared <= 0 {
		t.Fatalf("共同指纹数应大于 0，得到 %d", shared)
	}
}

func TestCompareRenamed(t *testing.T) {
	score, kind, _ := Compare(Build(codeA), Build(codeRenamed))
	if score < 0.8 {
		t.Fatalf("改名后的代码相似度应仍然很高，得到 %.3f", score)
	}
	if kind != KindRenamed {
		t.Fatalf("只改名的代码应判 renamed，得到 %s", kind)
	}
}

func TestCompareDifferent(t *testing.T) {
	score, _, _ := Compare(Build(codeA), Build(codeDifferent))
	if score >= 0.6 {
		t.Fatalf("两段无关代码的相似度应低于 0.6，得到 %.3f", score)
	}
}

func TestStripRemovesCommentsAndStrings(t *testing.T) {
	src := `// 注释
int main(){ /* 块注释 */ cout << "hello"; }`
	out := Strip(src)
	if strings.Contains(out, "注释") || strings.Contains(out, "hello") {
		t.Fatalf("注释与字符串内容应被去掉，实际: %q", out)
	}
	if !strings.Contains(out, "int") || !strings.Contains(out, "main") {
		t.Fatalf("正常代码不应被破坏，实际: %q", out)
	}
}

func TestTokensAndRename(t *testing.T) {
	toks := Tokens(`int a = b + 1;`)
	// int / a / = / b / + / 1 / ;
	if len(toks) != 7 {
		t.Fatalf("分词结果数量不对: %v", toks)
	}
	ren := Rename(Tokens(`int a = b + 1; int c = d;`))
	joined := strings.Join(ren, " ")
	// 第一个自定义标识符映射成 v1，第二个 v2，第三个 v3…
	if !strings.Contains(joined, "v1") || !strings.Contains(joined, "v2") {
		t.Fatalf("自定义标识符应被重命名为 vN，实际: %s", joined)
	}
	if !strings.Contains(joined, "int") {
		t.Fatalf("关键字应保留，实际: %s", joined)
	}
}

func TestShortCodeDoesNotPanic(t *testing.T) {
	score, kind := Similarity("int main(){}", "int main(){}")
	if score <= 0 {
		t.Fatalf("短代码也应该有相似度，得到 %.3f (%s)", score, kind)
	}
}

func TestTopShared(t *testing.T) {
	segs := TopShared(codeA, codeRenamed, 3)
	if len(segs) == 0 {
		t.Fatal("两段改名代码应有公共片段")
	}
	if !strings.Contains(strings.Join(segs, " "), "main") {
		t.Fatalf("公共片段里应该能看到 main，实际: %v", segs)
	}
}

package store

import (
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"fs-oj/backend/internal/config"
)

// Seed 只在 users 表为空时执行一次，方便第一次跑起来就能登录、就能交题。
func Seed(db *sql.DB, cfg *config.Config) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("[db] 首次启动，写入初始数据（含唯一的超级管理员账号，口令见部署说明）")

	now := Now()
	// 只留一个超级管理员：FSOJ / FSOJ2026（首次登录后请在账号设置里改掉）
	adminID, err := insertUser(db, "FSOJ", "FSOJ2026", "平台管理员", "fs-oj@local.oj", "admin", now)
	if err != nil {
		return err
	}
	// FSOJ 是超级账号：能设置/取消管理员
	if _, err := db.Exec(`UPDATE users SET is_super = 1 WHERE id = ?`, adminID); err != nil {
		return err
	}
	// 演示用的普通账号不再创建；历史库里的会在 EnsureSoleAdmin 里清掉
	demoID := adminID

	tagIDs := map[string]int64{}
	tags := [][3]string{
		{"入门", "algorithm", "#22c55e"},
		{"模拟", "algorithm", "#3b82f6"},
		{"动态规划", "algorithm", "#8b5cf6"},
		{"高精度", "algorithm", "#f59e0b"},
		{"字符串", "algorithm", "#06b6d4"},
		{"图论", "algorithm", "#ef4444"},
		{"数据结构", "algorithm", "#a855f7"},
		{"洛谷", "source", "#64748b"},
		{"自编", "source", "#0ea5e9"},
	}
	for _, t := range tags {
		res, err := db.Exec(`INSERT INTO tags(name, category, color) VALUES(?,?,?)`, t[0], t[1], t[2])
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		tagIDs[t[0]] = id
	}

	// P10001 A+B
	aplusb := []casePair{
		{"1 2\n", "3\n"},
		{"100 -50\n", "50\n"},
		{"0 0\n", "0\n"},
		{"-7 -8\n", "-15\n"},
		{"123456789 987654321\n", "1111111110\n"},
		{"2147483647 -2147483647\n", "0\n"},
	}
	if err := createProblem(db, adminID, problemSeed{
		DisplayID: "P10001", Title: "A+B Problem", Difficulty: 1,
		Description:  "输入两个整数 $a, b$，输出它们的和。\n\n这是本站的入门题，用来验证判题链路是否通畅。",
		InputFormat:  "一行两个整数 $a, b$，用空格分隔，$|a|,|b| \\le 2^{31}-1$。",
		OutputFormat: "一行一个整数，表示 $a+b$。",
		Hint:         "注意读入用 `cin >> a >> b` 即可，不需要处理多组数据。",
		Samples:      []struct{ In, Out, Exp string }{{"1 2\n", "3\n", "最简单的测试，1+2=3。"}},
		TimeLimitMs:  1000, MemoryLimitMb: 128,
		Tags:  []int64{tagIDs["入门"], tagIDs["模拟"]},
		Cases: aplusb,
		Now:   now,
	}); err != nil {
		return err
	}

	// P10002 数字三角形（DP，10 个测试点自动生成）
	triCases := make([]casePair, 0, 10)
	rnd := rand.New(rand.NewSource(20261217))
	for i := 0; i < 10; i++ {
		n := 5 + i*2
		g := make([][]int, n)
		var b strings.Builder
		fmt.Fprintf(&b, "%d\n", n)
		for r := 0; r < n; r++ {
			g[r] = make([]int, r+1)
			for c := 0; c <= r; c++ {
				g[r][c] = rnd.Intn(100)
				if c > 0 {
					b.WriteByte(' ')
				}
				fmt.Fprintf(&b, "%d", g[r][c])
			}
			b.WriteByte('\n')
		}
		// 自底向上 DP 求最大路径和
		dp := make([]int, n)
		copy(dp, g[n-1])
		for r := n - 2; r >= 0; r-- {
			for c := 0; c <= r; c++ {
				if dp[c] > dp[c+1] {
					dp[c] = g[r][c] + dp[c]
				} else {
					dp[c] = g[r][c] + dp[c+1]
				}
			}
		}
		triCases = append(triCases, casePair{in: b.String(), out: fmt.Sprintf("%d\n", dp[0])})
	}
	if err := createProblem(db, adminID, problemSeed{
		DisplayID: "P10002", Title: "数字三角形", Difficulty: 3,
		Description:  "给定一个 $n$ 行的数字三角形，从顶部出发，每次只能走向下一行的相邻位置，求走到最底层的路径上数字之和的最大值。\n\n例如 $n=3$ 时：\n\n```\n7\n3 8\n8 1 0\n```\n\n最大路径为 $7 \\to 3 \\to 8$，和为 $18$。",
		InputFormat:  "第一行一个整数 $n$（$1 \\le n \\le 1000$）。\n\n接下来 $n$ 行，第 $i$ 行有 $i$ 个整数。",
		OutputFormat: "一行一个整数，表示最大路径和。",
		Hint:         "经典自底向上 DP：`dp[i][j] = a[i][j] + max(dp[i+1][j], dp[i+1][j+1])`，可以把空间压到一维。",
		Samples: []struct{ In, Out, Exp string }{
			{"3\n7\n3 8\n8 1 0\n", "18\n", "路径 $7 \\to 3 \\to 8$，和为 18。"},
		},
		TimeLimitMs: 1000, MemoryLimitMb: 256,
		Tags:  []int64{tagIDs["动态规划"], tagIDs["洛谷"]},
		Cases: triCases,
		Now:   now,
	}); err != nil {
		return err
	}

	// P10003 高精度加法（8 个测试点）
	bigCases := make([]casePair, 0, 8)
	for i := 0; i < 8; i++ {
		digits := 30 + i*40
		x := randomBig(rnd, digits)
		y := randomBig(rnd, digits-5)
		sum := new(big.Int).Add(x, y)
		bigCases = append(bigCases, casePair{
			in:  fmt.Sprintf("%s %s\n", x.String(), y.String()),
			out: sum.String() + "\n",
		})
	}
	if err := createProblem(db, adminID, problemSeed{
		DisplayID: "P10003", Title: "高精度加法", Difficulty: 2,
		Description:  "输入两个很大的正整数，输出它们的和。\n\n数字长度可能达到 $10^5$ 位，`long long` 存不下。",
		InputFormat:  "一行两个正整数 $a, b$，用空格分隔。",
		OutputFormat: "一行一个整数，表示 $a+b$。",
		Hint:         "用字符串模拟竖式加法，注意进位。",
		Samples: []struct{ In, Out, Exp string }{
			{"123456789123456789 987654321\n", "123457776777777110\n", ""},
		},
		TimeLimitMs: 1000, MemoryLimitMb: 256,
		Tags:  []int64{tagIDs["高精度"], tagIDs["模拟"]},
		Cases: bigCases,
		Now:   now,
	}); err != nil {
		return err
	}

	// P10004 SPJ 示例：a+b 的另一种答案（答案不唯一，用 checker 判定）
	spjChecker := `#include <bits/stdc++.h>
using namespace std;
int main(int argc, char** argv) {
    // 传统 SPJ 协议：argv = input, output, answer；return 0=AC 2=PE 其它=WA
    ifstream in(argv[1]);
    long long a, b;
    if (!(in >> a >> b)) return 1;
    ifstream out(argv[2]);
    long long x, y;
    if (!(out >> x)) return 1;
    if (!(out >> y)) return 1;
    string extra;
    if (out >> extra) return 1;      // 多输出
    if (x + y != a + b) return 1;    // 和不对
    if (x == y) return 1;            // 两数不能相等
    return 0;
}
`
	spjPairs := [][2]int64{{1, 2}, {0, 0}, {5, 5}, {1000000000, -1000000000}, {-3, 8}}
	spjCases := make([]casePair, 0, len(spjPairs))
	for _, pr := range spjPairs {
		spjCases = append(spjCases, casePair{
			in:  fmt.Sprintf("%d %d\n", pr[0], pr[1]),
			out: "0 0\n", // SPJ 题 answer 只作占位，真正判定交给 checker
		})
	}
	if err := createProblem(db, adminID, problemSeed{
		DisplayID: "P10004", Title: "A+B 的另一种答案", Difficulty: 2,
		Description:  "给定两个整数 $a,b$，输出**两个整数** $x,y$，满足 $x+y=a+b$ 且 $x \\neq y$。\n\n答案不唯一，输出任意一组即可。本题使用 Special Judge 判定。",
		InputFormat:  "一行两个整数 $a,b$（$|a|,|b| \\le 10^9$）。",
		OutputFormat: "一行两个整数 $x,y$，用空格隔开。",
		Hint:         "比如 $a=1,b=2$ 时，`1 2` 或 `0 3` 都可以；但只输出 `3`、或输出 `1.5 1.5` 都不行。",
		Samples: []struct{ In, Out, Exp string }{
			{"1 2\n", "1 2\n", "x=1,y=2，和为 3 且不相等。"},
		},
		TimeLimitMs: 1000, MemoryLimitMb: 128,
		Tags:          []int64{tagIDs["入门"], tagIDs["模拟"]},
		Cases:         spjCases,
		Now:           now,
		CheckerLang:   "cpp17",
		CheckerSource: spjChecker,
	}); err != nil {
		return err
	}

	// 讨论区：四篇题解（都当作已过审）+ 一条提问。
	// 题解按"人真做过这道题"的口吻写：先说卡在哪、为什么那样想、再给做法和代码。
	solutions := []struct {
		problemID int64
		title     string
		content   string
		likes     int
		views     int
	}{
		{
			problemID: 1,
			title:     "A+B：能过和「稳过」的区别",
			content: strings.Join([]string{
				"这题交一次就懂，但交十次以后你会发现它其实在考三件事。",
				"",
				"第一件是类型。$a,b$ 在 int 范围内，$a+b$ 不一定——两个 2e9 相加直接溢出成负数，判题机给你一个 WA，你盯着「1 2 → 3」的样例看不出任何问题。所以中间结果用 `long long` 存，或者一开始就读成 `long long`。",
				"",
				"第二件是读入方式。`cin >> a >> b` 会自动跳过空白，换行、空格、制表符都行；`scanf` 的 `%d%d` 同理。真正容易踩的是混用 `cin` 和 `scanf` 又关了同步——本地过、评测炸，我第一次遇到这种问题时对着代码看了半小时。",
				"",
				"```cpp",
				"#include <iostream>",
				"using namespace std;",
				"",
				"int main() {",
				"    long long a, b;",
				"    if (!(cin >> a >> b)) return 0;   // 没数据就直接退出，别输出垃圾",
				"    cout << a + b << '\\n';",
				"    return 0;",
				"}",
				"```",
				"",
				"第三件是输出。只输出结果，别加「答案是」这种话；行末换行加上，有些题下一组数据接着读，没换行会粘在一起。",
				"",
				"复杂度 $O(1)$，纯 IO 题，真正的门槛只有一个：**想清楚数据范围再选题型**。",
			}, "\n"),
			likes: 6, views: 138,
		},
		{
			problemID: 2,
			title:     "数字三角形：从记忆化到一维滚动（附我踩过的三个坑）",
			content: strings.Join([]string{
				"第一次写这题我用的是「从上往下递推」，$f[i][j]$ 表示从顶点走到 $(i,j)$ 的最大和，答案是最后一行取 max。写出来 20 行，过了。",
				"",
				"后来发现更顺的想法是反过来：**从下往上**。$f[i][j] = a[i][j] + \\max(f[i+1][j], f[i+1][j+1])$，答案直接就是 $f[1][1]$，连最后一行取 max 都省了。原因是每个格子只依赖它下面两个格子，自底向上时依赖都已经算好，不需要判边界。",
				"",
				"再往下压一维：因为第 $i$ 行只用到第 $i+1$ 行，把行号去掉，$f[j]$ 复用同一片空间。**注意内层要从左往右还是从右往左**——这里是从下往上按行推，同一行内 $f[j]$ 只依赖下一行的 $f[j]$ 和 $f[j+1]$，而这两个在更新 $f[j]$ 时还是「下一行」的值，所以正序就够了；如果哪天改成从上往下压维，就必须倒序，否则 $f[j-1]$ 已经被本行覆盖。这是我第一个坑。",
				"",
				"```cpp",
				"for (int i = n; i >= 1; --i)",
				"    for (int j = 1; j <= i; ++j)",
				"        f[j] = a[i][j] + (i == n ? 0 : max(f[j], f[j + 1]));",
				"```",
				"",
				"第二个坑：读入是三角形的，别按 $n \\times n$ 去读，第 $i$ 行只有 $i$ 个数，多读一个就把下一行吞了。",
				"",
				"第三个坑：这题数字可能是负的。把 $f$ 初始化成 0 会得到「一个都不选」的假最优，尤其当整条路径全负时答案会变成 0。要么初始化成 $-\\infty$，要么就像上面那样用 `i == n ? 0 : ...` 把底行单独处理。",
				"",
				"时间复杂度 $O(n^2)$，空间 $O(n)$。$n \\le 1000$ 时跑 1e6 次加法，几毫秒的事。",
			}, "\n"),
			likes: 11, views: 264,
		},
		{
			problemID: 3,
			title:     "高精度加法：进位到底该在哪一位处理",
			content: strings.Join([]string{
				"手算 1234 + 987 的时候，我们从个位开始加，满十进一。写代码最容易错的地方不是加法本身，而是**进位的时机**和**长度对齐**。",
				"",
				"我的习惯是把两个数都倒着存：`a[0]` 是个位。这样下标天然对齐，短的数高位补 0。",
				"",
				"```cpp",
				"string s, t; cin >> s >> t;",
				"vector<int> a, b;",
				"for (int i = s.size() - 1; i >= 0; --i) a.push_back(s[i] - '0');",
				"for (int i = t.size() - 1; i >= 0; --i) b.push_back(t[i] - '0');",
				"int n = max(a.size(), b.size());",
				"vector<int> c(n + 1, 0);",
				"for (int i = 0; i < n; ++i) {",
				"    c[i] += (i < (int)a.size() ? a[i] : 0) + (i < (int)b.size() ? b[i] : 0);",
				"    c[i + 1] += c[i] / 10;   // 进位先给下一位，别急着改 c[i]",
				"    c[i] %= 10;",
				"}",
				"```",
				"",
				"关键就是这两行：先把进位加到 `c[i+1]`，再对本位取模。如果写成 `c[i] = (c[i] + carry) % 10; carry = ...` 也不会错，但要保证 carry 变量在整个循环外初始化、并且在最高位之后还要再补一次——很多人就是漏了最后那次进位，`999 + 1` 输出 `000`。",
				"",
				"输出时从高位往低位找第一个非 0 的位置，特判全 0（答案是 `0`）。",
				"",
				"这道题位数到 $10^5$，$O(n)$ 扫一遍，别用 Python 的大整数，也别逐位转 `int` 再拼字符串——那是 $O(n^2)$。",
			}, "\n"),
			likes: 8, views: 191,
		},
		{
			problemID: 4,
			title:     "SPJ 题怎么对自己：读懂 checker 的判定条件",
			content: strings.Join([]string{
				"这道题不是唯一解，所以评测用的是 special judge。很多人第一次遇到 SPJ 题会懵：本地测样例过，提交 WA 或者「格式错误」。",
				"",
				"SPJ 的本质是：评测机拿你的输出和标准答案**都交给一个 checker 程序**，由 checker 判断你的输出是否合法。所以你需要读的是 checker 的逻辑，而不是标准输出长什么样。",
				"",
				"以这题为例，checker 大致做这几件事：",
				"",
				"1. 从你的输出里读两个整数 $x, y$（多一个字符都可能被判格式错误）；",
				"2. 检查 $x + y$ 是否等于输入的和；",
				"3. 检查 $x \\ne y$（题目要求两个数不相等）。",
				"",
				"于是「输出标准答案」反而可能 WA——因为标准答案里 $x = y$ 的样例，你自己编一组不相等的分解才是对的。我第一次就是这么挂的。",
				"",
				"```cpp",
				"long long s, a, b;",
				"cin >> a >> b; s = a + b;",
				"cout << s - 1 << ' ' << 1 << '\\n';   // 只要 s-1 != 1 就合法",
				"```",
				"",
				"注意 $s = 2$ 时 $s-1 = 1$，和第二个数相等，会挂第 3 条。边界永远是最先该想的地方。",
				"",
				"顺带说一句：自己写 checker 的时候，输出错误信息尽量带上「读到什么、期望什么」，不然选手和你都会很难受。",
			}, "\n"),
			likes: 9, views: 205,
		},
	}
	for _, so := range solutions {
		if _, err := db.Exec(`INSERT INTO discussions(problem_id, type, title, content, author_id, status, like_count, comment_count, view_count, created_at)
			VALUES(?, 'solution', ?, ?, ?, 'approved', ?, 0, ?, ?)`,
			so.problemID, so.title, so.content, adminID, so.likes, so.views, now); err != nil {
			return err
		}
	}

	discussContent := "把二维数组压成一维之后，为什么内层循环要从左到右遍历？\n\n我自己推了一下，感觉和 $dp[j]$ 的含义有关。"
	if _, err := db.Exec(`INSERT INTO discussions(problem_id, type, title, content, author_id, like_count, comment_count, view_count, created_at)
		VALUES(2, 'discussion', ?, ?, ?, 1, 0, 7, ?)`,
		"数字三角形一维 DP 怎么理解？", discussContent, demoID, now); err != nil {
		return err
	}

	// 一场进行中的比赛（ACM，封榜 30 分钟前生效）
	start := time.Now().Add(-90 * time.Minute)
	end := time.Now().Add(150 * time.Minute)
	res, err := db.Exec(`INSERT INTO contests(title, description, rule, start_time, end_time, freeze_minutes, created_at) VALUES(?,?,?,?,?,?,?)`,
		"新生赛 Round 1", "面向刚入门的同学，两题，ACM 赛制。", "ACM",
		FmtTime(start), FmtTime(end), 30, now)
	if err != nil {
		return err
	}
	contestID, _ := res.LastInsertId()
	for i, pid := range []int64{1, 2} {
		alias := string(rune('A' + i))
		if _, err := db.Exec(`INSERT INTO contest_problems(contest_id, problem_id, alias, score, sort_order) VALUES(?,?,?,?,?)`,
			contestID, pid, alias, 100, i); err != nil {
			return err
		}
	}
	// 报名只放超级管理员自己（以前是 admin + demo 两个人）
	if _, err := db.Exec(`INSERT INTO contest_participants(contest_id, user_id, registered_at) VALUES(?,?,?)`,
		contestID, adminID, now); err != nil {
		return err
	}

	// 首页右栏公告（后台可增删改）
	announcements := []struct {
		title   string
		content string
		level   string
		pinned  int
	}{
		{"欢迎来到 FS OJ", "题库、评测、比赛、讨论、训练题单都能直接用了。提交后到「评测记录」可以看每个测试点的结果。", "info", 1},
		{"初始数据说明", "首次启动会写入几道入门题、1 场比赛，以及唯一的超级管理员账号 FSOJ。数据只有 data/oj.db 一个文件，删掉即重置。", "tip", 0},
		{"外观可以自己换", "头像 → 账号设置 → 外观：8 个预设主色 + 任意取色，还能上传自己的背景图，只存在本机浏览器里。", "info", 0},
		{"判题目前是演示模式", "未接 go-judge 时用 mock 判题跑通全链路；接好 go-judge 后设 OJ_JUDGE=gojudge 即为真实评测。", "warn", 0},
	}
	for _, x := range announcements {
		if _, err := db.Exec(`INSERT INTO announcements(title, content, level, is_pinned, is_visible, author_id, created_at, updated_at)
			VALUES(?,?,?,?,1,?,?,?)`, x.title, x.content, x.level, x.pinned, adminID,
			Now(), Now()); err != nil {
			return err
		}
	}

	// 训练题单：后台「题单管理」可增删题目、排序、改备注
	trainings := []struct {
		slug, title, intro, accent string
		problems                   []string
	}{
		{"beginner", "入门练习", "A+B 起步，先把提交、评测、看逐点结果这条链走顺，再往下刷。", "#0f8a58",
			[]string{"P10001", "P10004"}},
		{"dp", "动态规划专项", "从数字三角形的线性 DP 起步，体会状态怎么定义、转移怎么写。", "#2563eb",
			[]string{"P10002"}},
		{"bignum", "高精度专项", "大整数加减乘，用数组模拟进位与借位。", "#7c3aed",
			[]string{"P10003"}},
		{"mixed", "综合自测", "四道题混着来一遍，检验读题和调试的手感。", "#d97706",
			[]string{"P10001", "P10002", "P10003", "P10004"}},
	}
	for i, tr := range trainings {
		res, err := db.Exec(`INSERT INTO training_lists(slug, title, intro, accent, sort, is_public, created_at)
			VALUES(?,?,?,?,?,1,?)`, tr.slug, tr.title, tr.intro, tr.accent, i, now)
		if err != nil {
			return err
		}
		lid, _ := res.LastInsertId()
		for j, did := range tr.problems {
			var pid int64
			if err := db.QueryRow(`SELECT id FROM problems WHERE display_id = ?`, did).Scan(&pid); err != nil {
				continue
			}
			if _, err := db.Exec(`INSERT INTO training_items(list_id, problem_id, idx, note) VALUES(?,?,?,'')`,
				lid, pid, j); err != nil {
				return err
			}
		}
	}

	return nil
}

func insertUser(db *sql.DB, username, password, nickname, email, role, now string) (int64, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	res, err := db.Exec(`INSERT INTO users(username, password_hash, nickname, email, role, rating, max_rating, created_at) VALUES(?,?,?,?,?,0,0,?)`,
		username, string(hash), nickname, email, role, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

type casePair struct {
	in  string
	out string
}

type problemSeed struct {
	DisplayID     string
	Title         string
	Difficulty    int
	Description   string
	InputFormat   string
	OutputFormat  string
	Hint          string
	Samples       []struct{ In, Out, Exp string }
	TimeLimitMs   int
	MemoryLimitMb int
	Tags          []int64
	Cases         []casePair
	Now           string
	// SPJ：填了 CheckerSource 就写成 spj 模式
	CheckerLang   string
	CheckerSource string
}

func createProblem(db *sql.DB, _ int64, p problemSeed) error {
	var sb strings.Builder
	sb.WriteString("[")
	for i, s := range p.Samples {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"input":%q,"output":%q,"explanation":%q}`, s.In, s.Out, s.Exp)
	}
	sb.WriteString("]")

	judgeMode := "normal"
	checkerLang, checkerSource := "", ""
	if strings.TrimSpace(p.CheckerSource) != "" {
		judgeMode = "spj"
		checkerLang = p.CheckerLang
		if checkerLang == "" {
			checkerLang = "cpp17"
		}
		checkerSource = p.CheckerSource
	}

	res, err := db.Exec(`INSERT INTO problems(display_id, title, difficulty, description, input_format, output_format, hint,
		samples, time_limit_ms, memory_limit_mb, judge_mode, checker_lang, checker_source, case_count, is_public, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,1,?,?)`,
		p.DisplayID, p.Title, p.Difficulty, p.Description, p.InputFormat, p.OutputFormat, p.Hint,
		sb.String(), p.TimeLimitMs, p.MemoryLimitMb, judgeMode, checkerLang, checkerSource, len(p.Cases), p.Now, p.Now)
	if err != nil {
		return err
	}
	pid, _ := res.LastInsertId()

	for _, tid := range p.Tags {
		if _, err := db.Exec(`INSERT OR IGNORE INTO problem_tags(problem_id, tag_id) VALUES(?,?)`, pid, tid); err != nil {
			return err
		}
	}

	vres, err := db.Exec(`INSERT INTO testdata_versions(problem_id, version, case_count, checksum, created_at) VALUES(?,?,?,?,?)`,
		pid, 1, len(p.Cases), "seed", p.Now)
	if err != nil {
		return err
	}
	vid, _ := vres.LastInsertId()
	for i, c := range p.Cases {
		if _, err := db.Exec(`INSERT INTO testdata_cases(version_id, idx, name, input_data, output_data, input_size) VALUES(?,?,?,?,?,?)`,
			vid, i+1, fmt.Sprintf("%d.in / %d.out", i+1, i+1), c.in, c.out, len(c.in)); err != nil {
			return err
		}
	}
	return nil
}

func randomBig(rnd *rand.Rand, digits int) *big.Int {
	var sb strings.Builder
	sb.WriteByte(byte('1' + rnd.Intn(9)))
	for i := 1; i < digits; i++ {
		sb.WriteByte(byte('0' + rnd.Intn(10)))
	}
	n := new(big.Int)
	n.SetString(sb.String(), 10)
	return n
}

// legacyDemoUsers 是早期版本种子写进去的演示账号。现在只保留一个超级管理员，
// 这些账号连同它们产生的数据在启动时清掉。
var legacyDemoUsers = []string{"demo", "rtest1", "rtest2"}

// EnsureSoleAdmin 把库收口成「只有一个超级管理员 FSOJ」：
//   - 没有 FSOJ 时：早期库里的 admin 直接改名沿用（id 不变，历史引用不断），密码重置为 FSOJ2026；
//     新库没有 admin 的话就新建一个；
//   - 删掉 demo / rtest1 / rtest2 这些演示账号，以及挂在它们名下的提交、帖子、评论、咕值流水、
//     rating、报名、通知等数据（避免留下作者为空的孤儿行）。
//
// 幂等：重复启动不会重复动手，也不会覆盖你已经改过的 FSOJ 密码。
func EnsureSoleAdmin(db *sql.DB) error {
	const username = "FSOJ"
	const password = "FSOJ2026"

	var id int64
	err := db.QueryRow(`SELECT id FROM users WHERE username = ?`, username).Scan(&id)
	switch {
	case err == sql.ErrNoRows:
		// 早期库：把 admin 改名上来，保住它名下的题目、题解、公告
		var adminID int64
		if e := db.QueryRow(`SELECT id FROM users WHERE username = 'admin'`).Scan(&adminID); e == nil {
			hash, herr := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if herr != nil {
				return herr
			}
			if _, uerr := db.Exec(`UPDATE users SET username = ?, password_hash = ?, role = 'admin', is_super = 1 WHERE id = ?`,
				username, string(hash), adminID); uerr != nil {
				return uerr
			}
			id = adminID
			log.Printf("[db] 内置管理员已改名为 %s，密码重置为 %s", username, password)
		} else {
			newID, ierr := insertUser(db, username, password, "平台管理员", "fs-oj@local.oj", "admin", Now())
			if ierr != nil {
				return ierr
			}
			if _, uerr := db.Exec(`UPDATE users SET is_super = 1 WHERE id = ?`, newID); uerr != nil {
				return uerr
			}
			id = newID
		}
	case err != nil:
		return err
	default:
		// FSOJ 已经在了：只保证它还是超级管理员，密码不动
		if _, uerr := db.Exec(`UPDATE users SET is_super = 1, role = 'admin' WHERE id = ?`, id); uerr != nil {
			return uerr
		}
	}

	// 清演示账号
	for _, name := range legacyDemoUsers {
		var uid int64
		if e := db.QueryRow(`SELECT id FROM users WHERE username = ?`, name).Scan(&uid); e != nil {
			continue
		}
		if err := purgeUserData(db, uid); err != nil {
			return err
		}
		if _, err := db.Exec(`DELETE FROM users WHERE id = ?`, uid); err != nil {
			return err
		}
		log.Printf("[db] 已删除演示账号 %s 及其数据", name)
	}
	// 删完演示号后把自增游标归位到当前最大 id，保证下一个注册的人拿到 000002 这种紧凑编号
	if _, err := db.Exec(`UPDATE sqlite_sequence SET seq = (SELECT COALESCE(MAX(id),0) FROM users) WHERE name = 'users'`); err != nil {
		// 空库可能还没有这条记录，忽略即可
		_, _ = db.Exec(`INSERT INTO sqlite_sequence(name, seq) SELECT 'users', COALESCE(MAX(id),0) FROM users
			WHERE NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'users')`)
	}
	return nil
}

// purgeUserData 删除某个用户产生的数据（按列名猜），表或列不存在就跳过。
func purgeUserData(db *sql.DB, uid int64) error {
	targets := []struct{ table, col string }{
		{"submissions", "user_id"},
		{"submission_cases", ""}, // 跟着 submissions 走，单独处理
		{"comments", "author_id"},
		{"discussions", "author_id"},
		{"favorites", "user_id"},
		{"likes", "user_id"},
		{"credit_events", "user_id"},
		{"rating_history", "user_id"},
		{"contest_participants", "user_id"},
		{"notifications", "user_id"},
		{"notifications", "actor_id"},
		{"user_problem_status", "user_id"},
		{"tickets", "reporter_id"},
		{"password_resets", "user_id"},
		{"plagiarism_runs", "user_id"},
	}
	// 先删这个人的提交明细，再删提交
	_, _ = db.Exec(`DELETE FROM submission_cases WHERE submission_id IN (SELECT id FROM submissions WHERE user_id = ?)`, uid)
	for _, t := range targets {
		if t.col == "" {
			continue
		}
		if !hasColumn(db, t.table, t.col) {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf(`DELETE FROM %s WHERE %s = ?`, t.table, t.col), uid); err != nil {
			return err
		}
	}
	return nil
}

func hasColumn(db *sql.DB, table, col string) bool {
	rows, err := db.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err == nil && name == col {
			return true
		}
	}
	return false
}

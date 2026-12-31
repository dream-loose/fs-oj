import type { Comment, Contest, Discussion, Problem, Submission, Tag, User } from '@/types'

const NOW = Date.now()
const MIN = 60 * 1000
export const ago = (minutes: number) => new Date(NOW - minutes * MIN).toISOString()
export const later = (minutes: number) => new Date(NOW + minutes * MIN).toISOString()

export interface MockUser extends User {
  password: string
}

export interface MockSubmission extends Omit<Submission, 'username' | 'nickname' | 'problemDisplayId' | 'problemTitle'> {
  code: string
}

/* ------------------------------- 用户 ------------------------------- */
export const users: MockUser[] = [
  {
    id: 1,
    username: 'FSOJ',
    password: 'FSOJ2026',
    nickname: '平台管理员',
    email: 'fs-oj@local.oj',
    role: 'admin',
    solvedCount: 128,
    submitCount: 260,
    acceptCount: 140,
    rating: 2100,
    bio: '本地 OJ 维护者，出题 / 造数据 / 修锅。',
    createdAt: ago(60 * 24 * 200)
  },
  {
    id: 2,
    username: 'solver',
    password: 'solver123',
    nickname: '本地使用者',
    email: 'demo@local.oj',
    role: 'user',
    solvedCount: 32,
    submitCount: 88,
    acceptCount: 36,
    rating: 1465,
    bio: '目标：把题库刷穿。',
    createdAt: ago(60 * 24 * 90)
  },
  {
    id: 3,
    username: 'chen_qi',
    password: '123456',
    nickname: '陈柒',
    role: 'user',
    solvedCount: 76,
    submitCount: 190,
    acceptCount: 82,
    rating: 1780,
    bio: '图论爱好者。',
    createdAt: ago(60 * 24 * 160)
  },
  { id: 4, username: 'lin_shu', password: '123456', nickname: '林埙', role: 'user', solvedCount: 51, submitCount: 130, acceptCount: 55, rating: 1620, bio: '', createdAt: ago(60 * 24 * 120) },
  { id: 5, username: 'yao_zi', password: '123456', nickname: '瑶子', role: 'user', solvedCount: 24, submitCount: 61, acceptCount: 25, rating: 1380, bio: '正在补基础。', createdAt: ago(60 * 24 * 60) },
  { id: 6, username: 'mo_ran', password: '123456', nickname: '墨染', role: 'user', solvedCount: 93, submitCount: 210, acceptCount: 100, rating: 1930, bio: '数据结构苦手。', createdAt: ago(60 * 24 * 180) },
  { id: 7, username: 'he_yu', password: '123456', nickname: '何与', role: 'user', solvedCount: 12, submitCount: 30, acceptCount: 12, rating: 1210, bio: '', createdAt: ago(60 * 24 * 20) },
  { id: 8, username: 'tester', password: '123456', nickname: '测试号', role: 'user', solvedCount: 4, submitCount: 9, acceptCount: 4, rating: 0, bio: '封禁演示账号。', isBanned: true, createdAt: ago(60 * 24 * 10) }
]

/* ------------------------------- 标签 ------------------------------- */
export const tags: Tag[] = [
  { id: 1, name: '模拟', category: 'algorithm' },
  { id: 2, name: '高精度', category: 'algorithm' },
  { id: 3, name: '字符串', category: 'algorithm' },
  { id: 4, name: '排序', category: 'algorithm' },
  { id: 5, name: '贪心', category: 'algorithm' },
  { id: 6, name: '动态规划', category: 'algorithm' },
  { id: 7, name: '背包', category: 'algorithm' },
  { id: 8, name: '图论', category: 'algorithm' },
  { id: 9, name: '最短路', category: 'algorithm' },
  { id: 10, name: '树', category: 'algorithm' },
  { id: 11, name: '并查集', category: 'algorithm' },
  { id: 12, name: '线段树', category: 'algorithm' },
  { id: 13, name: '哈希', category: 'algorithm' },
  { id: 14, name: '网络流', category: 'algorithm' },
  { id: 15, name: '洛谷题库', category: 'source' }
]

const tag = (id: number) => tags.find((t) => t.id === id)!

/* ------------------------------- 题目 ------------------------------- */
export const problems: Problem[] = [
  {
    id: 1,
    displayId: 'P1001',
    title: 'A+B Problem',
    difficulty: 1,
    description: `输入两个整数 $a$ 和 $b$，输出它们的和。

这是本地 OJ 的第一道题，用来验证判题链路是否通畅：从 Monaco 编辑器提交、编译、运行到逐点比对。

## 样例说明

$1 + 2 = 3$，因此输出 \`3\`。`,
    inputFormat: '一行两个整数 $a, b$，用空格分隔，满足 $-10^9 \\le a, b \\le 10^9$。',
    outputFormat: '一行一个整数，表示 $a + b$ 的值。',
    hint: '注意使用 `long long`，两个 $10^9$ 相加会超出 `int`。',
    samples: [{ input: '1 2', output: '3' }],
    timeLimitMs: 1000,
    memoryLimitMb: 128,
    judgeMode: 'normal',
    caseCount: 6,
    tags: [tag(1)],
    submitCount: 1240,
    acceptCount: 1105,
    isPublic: true,
    createdAt: ago(60 * 24 * 190)
  },
  {
    id: 2,
    displayId: 'P1002',
    title: '高精度加法',
    difficulty: 2,
    description: `求两个非负整数之和，它们的位数可能远远超过 \`unsigned long long\` 的范围。

## 数据范围

- 对于 $30\\%$ 的数据，位数不超过 $9$；
- 对于 $100\\%$ 的数据，位数不超过 $1000$。

## 提示

按位从低位向高位相加，处理进位，最后去掉前导零。`,
    inputFormat: '两行，每行一个非负整数，不含前导零（`0` 除外），位数不超过 $1000$。',
    outputFormat: '一行，表示两数之和。',
    samples: [
      { input: '123\n456', output: '579' },
      { input: '999\n1', output: '1000', explanation: '最高位进位后需要多输出一位。' }
    ],
    timeLimitMs: 1000,
    memoryLimitMb: 128,
    judgeMode: 'normal',
    caseCount: 8,
    tags: [tag(2), tag(3)],
    submitCount: 860,
    acceptCount: 512,
    isPublic: true,
    createdAt: ago(60 * 24 * 170)
  },
  {
    id: 3,
    displayId: 'P1003',
    title: '数字三角形',
    difficulty: 3,
    description: `给定一个 $n$ 行的数字三角形，从顶部出发，每次可以移动到左下方或右下方的相邻数字，求一条路径使经过的数字之和最大。

## 数据范围

$1 \\le n \\le 1000$，三角形中的数字绝对值不超过 $10^4$。

设 $f_{i,j}$ 表示从顶部走到第 $i$ 行第 $j$ 列的最大和，则

$$f_{i,j} = \\max(f_{i-1,j-1}, f_{i-1,j}) + a_{i,j}$$

最终答案为 $\\max_j f_{n,j}$。`,
    inputFormat: '第一行一个整数 $n$。接下来 $n$ 行，第 $i$ 行有 $i$ 个整数。',
    outputFormat: '一行一个整数，表示最大路径和。',
    samples: [
      { input: '5\n7\n3 8\n8 1 0\n2 7 4 4\n4 5 2 6 5', output: '30', explanation: '路径 $7 \\to 3 \\to 8 \\to 7 \\to 5$ 的和为 $30$。' }
    ],
    timeLimitMs: 1000,
    memoryLimitMb: 256,
    judgeMode: 'normal',
    caseCount: 10,
    tags: [tag(6)],
    submitCount: 640,
    acceptCount: 301,
    isPublic: true,
    createdAt: ago(60 * 24 * 150)
  },
  {
    id: 4,
    displayId: 'P1004',
    title: '最短路计数',
    difficulty: 4,
    description: `给定一张 $n$ 个点 $m$ 条边的无向连通图，边权均为 $1$。求从 $1$ 号点到其余每个点的最短路条数，答案对 $10^9+7$ 取模。

## 做法提示

在 BFS 过程中同步维护 \`dist\` 与 \`cnt\`：

- 若 $dist_v = dist_u + 1$，则 $cnt_v \\mathrel{+}= cnt_u$；
- 若 $dist_v > dist_u + 1$，则 $dist_v = dist_u + 1$，$cnt_v = cnt_u$。

因为边权相同，BFS 出队时最短路已经确定，不需要 Dijkstra。`,
    inputFormat: '第一行两个整数 $n, m$。接下来 $m$ 行，每行两个整数 $u, v$，表示一条无向边。',
    outputFormat: '一行 $n$ 个整数，第 $i$ 个表示到 $i$ 号点的最短路条数（到 $1$ 号为 $1$）。',
    samples: [
      { input: '5 6\n1 2\n1 3\n2 4\n3 4\n4 5\n2 5', output: '1 1 1 2 3' }
    ],
    timeLimitMs: 1500,
    memoryLimitMb: 256,
    judgeMode: 'normal',
    caseCount: 12,
    tags: [tag(8), tag(9)],
    submitCount: 420,
    acceptCount: 168,
    isPublic: true,
    createdAt: ago(60 * 24 * 120)
  },
  {
    id: 5,
    displayId: 'P1005',
    title: '区间合并',
    difficulty: 3,
    description: `给定 $n$ 个闭区间 $[l_i, r_i]$，合并所有有交集的区间，按左端点升序输出合并结果。

两个区间 $[a,b]$ 与 $[c,d]$ 有交集当且仅当 $c \\le b$（不妨设 $a \\le c$）。

## 数据范围

$1 \\le n \\le 10^5$，$0 \\le l_i \\le r_i \\le 10^9$。`,
    inputFormat: '第一行一个整数 $n$。接下来 $n$ 行，每行两个整数 $l_i, r_i$。',
    outputFormat: '第一行一个整数 $k$，表示合并后的区间个数；接下来 $k$ 行，每行两个整数。',
    samples: [{ input: '4\n1 3\n2 6\n8 10\n15 18', output: '3\n1 6\n8 10\n15 18' }],
    timeLimitMs: 1000,
    memoryLimitMb: 128,
    judgeMode: 'normal',
    caseCount: 10,
    tags: [tag(4), tag(5)],
    submitCount: 388,
    acceptCount: 260,
    isPublic: true,
    createdAt: ago(60 * 24 * 100)
  },
  {
    id: 6,
    displayId: 'P1006',
    title: '树的重心',
    difficulty: 5,
    description: `给定一棵 $n$ 个结点的树，求它的所有重心。

删掉结点 $u$ 后，剩余各连通块大小的最大值记为 $\\text{mx}(u)$。若 $\\text{mx}(u)$ 取到所有结点中的最小值，则 $u$ 是树的重心。一棵树最多有两个重心，且它们相邻。

## 数据范围

$1 \\le n \\le 2 \\times 10^5$。`,
    inputFormat: '第一行一个整数 $n$。接下来 $n-1$ 行，每行两个整数 $u, v$，表示一条边。',
    outputFormat: '一行若干升序整数，表示所有重心的编号。',
    samples: [{ input: '5\n1 2\n2 3\n3 4\n4 5', output: '2 3' }],
    timeLimitMs: 2000,
    memoryLimitMb: 256,
    judgeMode: 'normal',
    caseCount: 14,
    tags: [tag(10), tag(8)],
    submitCount: 260,
    acceptCount: 96,
    isPublic: true,
    createdAt: ago(60 * 24 * 80)
  },
  {
    id: 7,
    displayId: 'P1007',
    title: '背包方案数',
    difficulty: 5,
    description: `有 $n$ 种物品，第 $i$ 种物品体积为 $v_i$，数量无限。求恰好装满容量为 $W$ 的背包的方案数，对 $10^9+7$ 取模。

两种方案不同当且仅当存在某种物品使用数量不同。

$$g_{j} = \\sum_{i=1}^{n} g_{j - v_i}, \\quad g_0 = 1$$

注意物品的枚举顺序会影响是否重复计数：完全背包的**组合**计数需要外层枚举物品、内层正序枚举容量。`,
    inputFormat: '第一行两个整数 $n, W$。第二行 $n$ 个整数 $v_i$。',
    outputFormat: '一行一个整数，表示方案数。',
    samples: [
      { input: '3 5\n1 2 5', output: '9', explanation: '共 $9$ 种组合方式，例如 $5$、$2+2+1$、$1 \\times 5$ 等。' }
    ],
    timeLimitMs: 1000,
    memoryLimitMb: 128,
    judgeMode: 'normal',
    caseCount: 10,
    tags: [tag(6), tag(7)],
    submitCount: 210,
    acceptCount: 74,
    isPublic: true,
    createdAt: ago(60 * 24 * 60)
  },
  {
    id: 8,
    displayId: 'P1008',
    title: '字符串哈希',
    difficulty: 6,
    description: `给定字符串 $S$（长度 $n$）与 $q$ 次询问，每次询问两个子串 $S[l_1..r_1]$ 与 $S[l_2..r_2]$ 是否相同。

## 提示

取双模数 $10^9+7$ 与 $10^9+9$，前缀哈希：

$$H_i = (H_{i-1} \\cdot B + s_i) \\bmod M$$

子串哈希为 $H_r - H_{l-1} \\cdot B^{r-l+1}$，注意取模后补正。`,
    inputFormat: '第一行一个字符串 $S$；第二行一个整数 $q$；接下来 $q$ 行每行四个整数 $l_1, r_1, l_2, r_2$。',
    outputFormat: '共 $q$ 行，相同输出 `Yes`，否则输出 `No`。',
    samples: [
      {
        input: 'ababab\n3\n1 2 3 4\n1 3 2 4\n1 6 1 6',
        output: 'Yes\nNo\nYes',
        explanation: '第 2 组询问比较 `aba` 与 `bab`，不相同。'
      }
    ],
    timeLimitMs: 2000,
    memoryLimitMb: 256,
    judgeMode: 'normal',
    caseCount: 12,
    tags: [tag(3), tag(13)],
    submitCount: 180,
    acceptCount: 52,
    isPublic: true,
    createdAt: ago(60 * 24 * 40)
  },
  {
    id: 9,
    displayId: 'P1009',
    title: '线段树：区间加与区间和',
    difficulty: 6,
    description: `维护一个长度为 $n$ 的序列，支持两种操作：

1. \`1 l r x\`：把区间 $[l,r]$ 的每个数加上 $x$；
2. \`2 l r\`：询问区间 $[l,r]$ 的和，对 $2^{63}$ 取模前请使用 \`long long\` 并注意溢出。

## 数据范围

$1 \\le n, m \\le 10^5$，$|a_i|, |x| \\le 10^9$。

懒标记下传时必须先更新子结点权值，再更新子结点标记。`,
    inputFormat: '第一行两个整数 $n, m$。第二行 $n$ 个整数。接下来 $m$ 行，每行一个操作。',
    outputFormat: '对每个操作 2 输出一行答案。',
    samples: [
      { input: '5 4\n1 2 3 4 5\n2 1 5\n1 2 3 10\n2 1 3\n2 4 5', output: '15\n36\n9' }
    ],
    timeLimitMs: 3000,
    memoryLimitMb: 256,
    judgeMode: 'normal',
    caseCount: 16,
    tags: [tag(12)],
    submitCount: 140,
    acceptCount: 33,
    isPublic: true,
    createdAt: ago(60 * 24 * 30)
  },
  {
    id: 10,
    displayId: 'P1010',
    title: '最大流（SPJ 演示）',
    difficulty: 7,
    description: `给定一张有向带权图，求从源点 $s$ 到汇点 $t$ 的最大流。

本题使用 **Special Judge**：你只需要输出一个合法的最大流方案，评测机会验证容量约束、流量守恒以及总流量是否等于标准答案。

输出格式为若干行 \`u v f\`，表示边 $u \\to v$ 上流过的流量为 $f$，流量为 $0$ 的边可以省略。`,
    inputFormat: '第一行四个整数 $n, m, s, t$。接下来 $m$ 行，每行三个整数 $u, v, c$，表示一条容量为 $c$ 的有向边。',
    outputFormat: '第一行一个整数 $F$，表示最大流；接下来若干行，每行 \`u v f\`。',
    samples: [
      { input: '4 5 1 4\n1 2 4\n1 3 2\n2 3 1\n2 4 3\n3 4 4', output: '5\n1 2 4\n1 3 1\n2 4 4\n3 4 1' }
    ],
    timeLimitMs: 3000,
    memoryLimitMb: 512,
    judgeMode: 'spj',
    caseCount: 8,
    tags: [tag(8), tag(14)],
    submitCount: 96,
    acceptCount: 21,
    isPublic: false,
    createdAt: ago(60 * 24 * 12)
  }
]

/* ------------------------------- 提交 ------------------------------- */
const cppTemplate = `#include <bits/stdc++.h>
using namespace std;

int main() {
    long long a, b;
    cin >> a >> b;
    cout << a + b << '\\n';
    return 0;
}
`

const WA_CODE = `#include <bits/stdc++.h>
using namespace std;

int main() {
    int a, b;
    cin >> a >> b;
    cout << a + b << '\\n';   // int 溢出
    return 0;
}
`

const TLE_CODE = `#include <bits/stdc++.h>
using namespace std;

int main() {
    int n; cin >> n;
    long long s = 0;
    for (int i = 1; i <= n; i++)
        for (int j = 1; j <= n; j++) s += i * j;   // O(n^2)
    cout << s << '\\n';
    return 0;
}
`

const CE_CODE = `#include <bits/stdc++.h>
using namespace std;

int main() {
    int a, b;
    cin >> a >> b
    cout << a + b << '\\n';
    return 0;
}
`

function buildCases(count: number, finalVerdict: string, seed: number) {
  return Array.from({ length: count }, (_, i) => {
    const idx = i + 1
    let verdict = 'AC'
    if (finalVerdict !== 'AC' && idx === count) verdict = finalVerdict
    if (finalVerdict === 'WA' && idx === Math.max(1, count - 2)) verdict = 'WA'
    const tint = 10 + ((seed * 7 + idx * 13) % 46)
    return {
      index: idx,
      verdict: verdict as any,
      timeMs: tint,
      memoryKb: 3200 + ((seed * 31 + idx * 97) % 1800),
      score: verdict === 'AC' ? 100 / count : 0,
      diffHint: verdict === 'AC' ? '' : `第 1 行第 1 列：读到 \`${tint}\`，期望 \`0\``
    }
  })
}

interface SeedRow {
  userId: number
  problemId: number
  verdict: string
  minutesAgo: number
  contestId?: number
  language?: string
  code?: string
}

const seedRows: SeedRow[] = [
  { userId: 2, problemId: 1, verdict: 'AC', minutesAgo: 12 },
  { userId: 3, problemId: 9, verdict: 'AC', minutesAgo: 26 },
  { userId: 6, problemId: 9, verdict: 'TLE', minutesAgo: 33 },
  { userId: 2, problemId: 3, verdict: 'WA', minutesAgo: 48 },
  { userId: 4, problemId: 4, verdict: 'AC', minutesAgo: 65 },
  { userId: 5, problemId: 2, verdict: 'WA', minutesAgo: 80 },
  { userId: 5, problemId: 2, verdict: 'AC', minutesAgo: 74 },
  { userId: 7, problemId: 1, verdict: 'CE', minutesAgo: 96 },
  { userId: 7, problemId: 1, verdict: 'AC', minutesAgo: 90 },
  { userId: 6, problemId: 8, verdict: 'AC', minutesAgo: 120 },
  { userId: 3, problemId: 6, verdict: 'RE', minutesAgo: 145 },
  { userId: 4, problemId: 7, verdict: 'MLE', minutesAgo: 170 },
  { userId: 6, problemId: 5, verdict: 'AC', minutesAgo: 200 },
  { userId: 2, problemId: 5, verdict: 'AC', minutesAgo: 220 },
  { userId: 3, problemId: 4, verdict: 'AC', minutesAgo: 260 },
  { userId: 5, problemId: 1, verdict: 'AC', minutesAgo: 300 },
  { userId: 4, problemId: 2, verdict: 'AC', minutesAgo: 340 },
  { userId: 6, problemId: 10, verdict: 'WA', minutesAgo: 380 },
  { userId: 3, problemId: 10, verdict: 'AC', minutesAgo: 420 },
  { userId: 7, problemId: 3, verdict: 'WA', minutesAgo: 460 },
  { userId: 2, problemId: 1, verdict: 'AC', minutesAgo: 8, contestId: 2 },
  { userId: 3, problemId: 3, verdict: 'AC', minutesAgo: 18, contestId: 2 },
  { userId: 6, problemId: 3, verdict: 'AC', minutesAgo: 24, contestId: 2 },
  { userId: 4, problemId: 4, verdict: 'WA', minutesAgo: 28, contestId: 2 }
]

export const submissions: MockSubmission[] = seedRows.map((row, i) => {
  const problem = problems.find((p) => p.id === row.problemId)!
  const isCE = row.verdict === 'CE'
  const cases = isCE ? [] : buildCases(problem.caseCount, row.verdict, i + 3)
  const times = cases.map((c) => c.timeMs)
  const mems = cases.map((c) => c.memoryKb)
  const score = Math.round(cases.reduce((s, c) => s + c.score, 0))
  return {
    id: 1000 + (seedRows.length - i),
    userId: row.userId,
    problemId: row.problemId,
    contestId: row.contestId ?? null,
    language: row.language || 'cpp17',
    status: 'finished',
    verdict: row.verdict as any,
    score: Math.round(cases.reduce((s, c) => s + c.score, 0)),
    timeUsedMs: times.length ? Math.max(...times) : 0,
    memoryUsedKb: mems.length ? Math.max(...mems) : 0,
    codeLength: (row.code || cppTemplate).length,
    code: row.code || (isCE ? CE_CODE : row.verdict === 'TLE' ? TLE_CODE : row.verdict === 'WA' ? WA_CODE : cppTemplate),
    compileMessage: isCE
      ? "main.cpp:6:26: error: expected ';' before 'cout'\n    6 |     cout << a + b << '\\n';\n      |                          ^\n      |                          ;\n"
      : '',
    cases: cases as any,
    totalCases: problem.caseCount,
    createdAt: ago(row.minutesAgo),
    judgedAt: ago(row.minutesAgo - 0.05)
  }
})

/* ------------------------------- 讨论 ------------------------------- */
export const discussions: Discussion[] = [
  {
    id: 1,
    problemId: 3,
    problemDisplayId: 'P1003',
    type: 'solution',
    status: 'approved',
    title: 'P1003 数字三角形 · 从暴搜到滚动数组',
    content: `## 思路

最朴素的做法是 DFS 枚举所有路径，复杂度 $O(2^n)$，只能过 $n \\le 20$。

注意到每层的状态只依赖上一层，于是可以写出转移：

$$f_{i,j} = \\max(f_{i-1,j-1}, f_{i-1,j}) + a_{i,j}$$

再观察发现 $f_i$ 只依赖 $f_{i-1}$，把第一维滚掉即可，空间从 $O(n^2)$ 降到 $O(n)$。

\`\`\`cpp
for (int i = 1; i <= n; i++)
    for (int j = i; j >= 1; j--)
        f[j] = max(f[j], f[j - 1]) + a[i][j];
\`\`\`

注意内层要**倒序**枚举，否则同一层的更新会污染状态。`,
    authorId: 3,
    authorName: '陈柒',
    likeCount: 42,
    commentCount: 3,
    viewCount: 860,
    isPinned: true,
    createdAt: ago(60 * 30)
  },
  {
    id: 2,
    problemId: 4,
    problemDisplayId: 'P1004',
    type: 'solution',
    status: 'approved',
    title: 'P1004 最短路计数：为什么 BFS 不用 Dijkstra',
    content: `边权全为 $1$ 时，BFS 出队的顺序就是最短路长度不降的顺序，所以第一次访问某个点时的距离一定是最短路。

计数时要注意：只有当 $dist_v = dist_u + 1$ 时才能累加，$dist_v$ 更小时要覆盖而不是累加。取模 $10^9+7$，不要忘记最后补正负数。`,
    authorId: 6,
    authorName: '墨染',
    likeCount: 28,
    commentCount: 1,
    viewCount: 512,
    createdAt: ago(60 * 50)
  },
  {
    id: 3,
    problemId: 9,
    problemDisplayId: 'P1009',
    type: 'discussion',
    title: '线段树 pushdown 写错了，TLE 了一晚上',
    content: `本地测都过，交上去第 7 个点开始 TLE。后来发现 \`pushdown\` 里忘记判断 \`lazy != 0\`，每次递归都往下推一遍，常数直接爆炸。

顺便问一下，我这题用树状数组 + 差分能不能过？`,
    authorId: 5,
    authorName: '瑶子',
    likeCount: 9,
    commentCount: 2,
    viewCount: 233,
    createdAt: ago(60 * 20)
  },
  {
    id: 4,
    problemId: null,
    type: 'discussion',
    title: '本地 OJ 使用说明（新同学先看这里）',
    content: `1. 题库支持按标签、难度、通过状态筛选；
2. 提交后逐测试点显示 AC / WA / TLE / MLE / RE / CE；
3. 比赛期间榜单会在结束前 30 分钟封榜，结束后自动解封；
4. 管理后台可以上传 zip 测试数据，命名必须是 \`1.in / 1.out\` 成对出现。

遇到判题机 \`SE\` 请联系管理员。`,
    authorId: 1,
    authorName: '平台管理员',
    likeCount: 66,
    commentCount: 0,
    viewCount: 1420,
    isPinned: true,
    createdAt: ago(60 * 24 * 6)
  },
  {
    id: 5,
    problemId: 10,
    problemDisplayId: 'P1010',
    type: 'discussion',
    title: 'SPJ 题目输出格式到底怎么写？',
    content: `题目说输出若干行 \`u v f\`，但又要求第一行是最大流 $F$。我第一行输出了 $F$，后面每行输出一条边，还是 WA，是不是 checker 只比较流量？`,
    authorId: 4,
    authorName: '林埙',
    likeCount: 4,
    commentCount: 1,
    viewCount: 96,
    createdAt: ago(60 * 8)
  },
  {
    id: 6,
    problemId: 2,
    problemDisplayId: 'P1002',
    type: 'solution',
    status: 'approved',
    title: 'P1002 高精度加法：进位到底该在哪一位处理',
    content: `手算 1234 + 987 的时候，我们从个位开始加，满十进一。写代码最容易错的地方不是加法本身，而是**进位的时机**和**长度对齐**。

我的习惯是把两个数都倒着存：\`a[0]\` 是个位。这样下标天然对齐，短的数高位补 0。

\`\`\`cpp
int n = max(a.size(), b.size());
vector<int> c(n + 1, 0);
for (int i = 0; i < n; ++i) {
    c[i] += (i < a.size() ? a[i] : 0) + (i < b.size() ? b[i] : 0);
    c[i + 1] += c[i] / 10;   // 先给下一位，再处理本位
    c[i] %= 10;
}
\`\`\`

关键就是这两行。如果自己维护 carry 变量，一定要记得**最高位之后还要再补一次进位**——\`999 + 1\` 输出 \`000\` 基本都是漏了这一步。

输出时从高位找第一个非 0 的位置，全 0 特判成 \`0\`。位数到 1e5，\`O(n)\` 扫一遍就够，别逐位转 int 再拼字符串。`,
    authorId: 2,
    authorName: '本地使用者',
    likeCount: 12,
    commentCount: 0,
    viewCount: 310,
    createdAt: ago(60 * 24 * 2)
  },
  {
    id: 7,
    problemId: 1,
    problemDisplayId: 'P1001',
    type: 'solution',
    status: 'pending',
    title: 'A+B 里我踩过的两个坑（待审示例）',
    content: `第一个坑是溢出：两个 2e9 相加会变成负数，中间结果必须用 \`long long\`。

第二个坑是混用 \`cin\` 和 \`scanf\` 又关了同步，本地能过、评测机上读不到数据。

\`\`\`cpp
long long a, b;
cin >> a >> b;
cout << a + b << '\\n';
\`\`\``,
    authorId: 2,
    authorName: '本地使用者',
    likeCount: 0,
    commentCount: 0,
    viewCount: 1,
    createdAt: ago(60 * 2)
  }
]

export const comments: Comment[] = [
  { id: 1, discussionId: 1, authorId: 2, authorName: '本地使用者', content: '滚动数组这里内层倒序确实容易被忽略，学到了。', likeCount: 3, createdAt: ago(60 * 25) },
  { id: 2, discussionId: 1, authorId: 5, authorName: '瑶子', content: '请问 $f$ 数组初始化成什么？全部 $-\\infty$ 还是 $0$？', likeCount: 1, createdAt: ago(60 * 12) },
  { id: 3, discussionId: 3, authorId: 6, authorName: '墨染', content: '树状数组做区间加区间和是可以的，两个 BIT 维护即可。', likeCount: 5, createdAt: ago(60 * 15) },
  { id: 4, discussionId: 5, authorId: 1, authorName: '平台管理员', content: 'checker 只校验容量约束、流量守恒和总流量，边顺序无关。你大概是少输出了第一行的 $F$。', likeCount: 2, createdAt: ago(60 * 5) }
]

/* ------------------------------- 比赛 ------------------------------- */
export const contests: (Contest & { participantIds: number[] })[] = [
  {
    id: 1,
    title: '新生赛 Round 1',
    description: `面向刚入门同学的基础赛，题目难度集中在入门到普及+。

赛制：ACM，按通过题数与罚时排名。比赛中途可以看到实时榜单。`,
    rule: 'ACM',
    startTime: ago(120),
    endTime: later(120),
    freezeMinutes: 30,
    div: 4,
    status: 'running',
    participantCount: 6,
    registered: true,
    participantIds: [2, 3, 4, 5, 6, 7]
  },
  {
    id: 2,
    title: '周末周赛 #42',
    description: `本周主题：图论与数据结构。共 4 题，OI 赛制，按每题最高分求和排名。

比赛结束前 30 分钟封榜，结束后自动解封。`,
    rule: 'OI',
    startTime: ago(180),
    endTime: later(30),
    freezeMinutes: 30,
    div: 3,
    status: 'running',
    participantCount: 5,
    registered: true,
    participantIds: [2, 3, 4, 6, 7]
  },
  {
    id: 3,
    title: '寒假集训预选赛',
    description: '难度较高，作为寒假集训的分组依据。报名后可见题目。',
    rule: 'OI',
    startTime: later(60 * 24 * 2),
    endTime: later(60 * 26),
    freezeMinutes: 60,
    div: 2,
    status: 'upcoming',
    participantCount: 3,
    registered: false,
    participantIds: [3, 6]
  },
  {
    id: 4,
    title: '国庆模拟赛',
    description: '已结束的比赛，可用于复盘。',
    rule: 'ACM',
    startTime: ago(60 * 24 * 20),
    endTime: ago(60 * 24 * 20 - 180),
    freezeMinutes: 30,
    div: 3,
    status: 'ended',
    participantCount: 6,
    registered: true,
    participantIds: [2, 3, 4, 5, 6, 7]
  }
]

export const contestProblems: Record<number, { problemId: number; alias: string; score: number }[]> = {
  1: [
    { problemId: 1, alias: 'A', score: 100 },
    { problemId: 2, alias: 'B', score: 100 },
    { problemId: 5, alias: 'C', score: 100 },
    { problemId: 3, alias: 'D', score: 100 }
  ],
  2: [
    { problemId: 6, alias: 'A', score: 100 },
    { problemId: 7, alias: 'B', score: 100 },
    { problemId: 4, alias: 'C', score: 100 },
    { problemId: 9, alias: 'D', score: 100 }
  ],
  3: [
    { problemId: 8, alias: 'A', score: 100 },
    { problemId: 9, alias: 'B', score: 100 },
    { problemId: 10, alias: 'C', score: 150 }
  ],
  4: [
    { problemId: 2, alias: 'A', score: 100 },
    { problemId: 4, alias: 'B', score: 100 },
    { problemId: 5, alias: 'C', score: 100 }
  ]
}

export const judgeState = {
  online: true,
  mode: 'client' as 'client' | 'native' | 'gojudge',
  version: '客户端判题（演示数据）',
  workers: 4,
  running: 1,
  queueLength: 2,
  uptime: '3 天 07:24',
  cpuUsage: 23,
  memoryUsage: 41
}

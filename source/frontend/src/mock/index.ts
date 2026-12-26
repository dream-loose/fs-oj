import type { Contest, Submission } from '@/types'
import {
  comments,
  contestProblems,
  contests,
  discussions,
  judgeState,
  problems,
  submissions,
  tags,
  users
} from './db'

/* ------------------------------------------------------------------ */
/* 工具                                                               */
/* ------------------------------------------------------------------ */
const delay = (ms = 160) => new Promise((r) => setTimeout(r, ms))
const COMPILE_MS = 1400
const CASE_MS = 620
const TOKEN_PREFIX = 'mock-token.'

// 代码查重（mock 版）：只保留结构，扫描时按题库现造一条示例
let plagiarismPairs: any[] = []

// 团队私有资源（mock 版）
let mockTeamResSeq = 100
const mockTeamResMap: Record<number, { problems: number[]; trainings: any[]; contests: any[] }> = {}
function mockTeamRes(tid: number) {
  if (!mockTeamResMap[tid]) {
    mockTeamResMap[tid] = {
      problems: tid === 1 ? [7, 8] : [],
      trainings: tid === 1 ? [{ id: 90, title: '队内自测 1', slug: 't1-90', intro: '先做两题热身', total: 2, solved: 1, items: [] }] : [],
      contests: []
    }
  }
  return mockTeamResMap[tid]
}

// 团队（mock 版）
let mockTeamId = 2
const mockTeams: any[] = [
  {
    id: 1,
    name: '松山湖刷题小组',
    intro: '每周一套题单，互相盯着别摸鱼',
    ownerId: 2,
    inviteCode: 'L3BCSEWS',
    isPublic: true,
    createdAt: '2026-12-01T02:00:00.000Z',
    members: [
      { userId: 2, role: 'owner', joinedAt: '2026-12-01T02:00:00.000Z' },
      { userId: 1, role: 'admin', joinedAt: '2026-12-03T06:20:00.000Z' },
      { userId: 3, role: 'member', joinedAt: '2026-12-05T11:00:00.000Z' }
    ],
    assignments: [
      {
        id: 1,
        trainingListId: 2,
        title: '本周：数字三角形',
        dueAt: '2026-12-26T04:00:00.000Z',
        createdAt: '2026-12-12T02:00:00.000Z'
      }
    ]
  }
]

function mockSolvedOf(userId: number) {
  return new Set(submissions.filter((s: any) => s.userId === userId && s.verdict === 'AC').map((s: any) => s.problemId))
}

function mockTeamMemberRole(t: any, userId?: number) {
  if (!userId) return ''
  const m = t.members.find((x: any) => x.userId === userId)
  return m ? m.role : ''
}

function mockTeamOut(t: any, me: any) {
  const owner = users.find((u: any) => u.id === t.ownerId)
  const role = mockTeamMemberRole(t, me?.id)
  return {
    id: t.id,
    name: t.name,
    intro: t.intro,
    ownerId: t.ownerId,
    ownerName: owner ? owner.nickname || owner.username : '',
    inviteCode: role === 'owner' || role === 'admin' ? t.inviteCode : undefined,
    isPublic: t.isPublic,
    memberCount: t.members.length,
    assignmentCount: t.assignments.length,
    myRole: role,
    createdAt: t.createdAt
  }
}

function mockTeamMembers(t: any) {
  return t.members
    .map((m: any) => {
      const u = users.find((x: any) => x.id === m.userId)
      if (!u) return null
      return {
        userId: u.id,
        username: u.username,
        nickname: u.nickname,
        avatarUrl: u.avatarUrl || '',
        role: m.role,
        solvedCount: mockSolvedOf(u.id).size,
        submitCount: submissions.filter((s: any) => s.userId === u.id).length,
        joinedAt: m.joinedAt
      }
    })
    .filter(Boolean)
    .sort((a: any, b: any) => {
      const rank: Record<string, number> = { owner: 0, admin: 1, member: 2 }
      return rank[a.role] - rank[b.role]
    })
}

function mockTeamAssignments(t: any) {
  return t.assignments.map((a: any) => {
    const training = mockTrainings.find((x: any) => x.id === a.trainingListId)
    const pids = training ? training.items.map((i: any) => i.problemId) : []
    let finished = 0
    for (const m of t.members) {
      const solved = mockSolvedOf(m.userId)
      if (pids.length && pids.every((p: number) => solved.has(p))) finished++
    }
    return {
      id: a.id,
      teamId: t.id,
      trainingListId: a.trainingListId,
      trainingSlug: training ? training.slug : '',
      title: a.title,
      problemCount: pids.length,
      dueAt: a.dueAt || '',
      createdAt: a.createdAt,
      finished
    }
  })
}

// 训练题单（mock 版，结构同后端 training_lists / training_items）
let mockTrainingId = 10
const mockTrainings: any[] = [
  {
    id: 1,
    slug: 'beginner',
    title: '入门练习',
    intro: 'A+B 起步，先把提交、评测、看逐点结果这条链走顺。',
    accent: '#0f8a58',
    sort: 0,
    isPublic: true,
    items: [
      { problemId: 1, note: '先把提交跑通，看清逐点结果' },
      { problemId: 4, note: '这题是 SPJ，输出顺序无所谓' }
    ]
  },
  { id: 2, slug: 'dp', title: '动态规划专项', intro: '从数字三角形起步，体会状态怎么定义。', accent: '#2563eb', sort: 1, isPublic: true, items: [{ problemId: 2, note: '' }] },
  { id: 3, slug: 'bignum', title: '高精度专项', intro: '大整数加减乘，数组模拟进位与借位。', accent: '#7c3aed', sort: 2, isPublic: true, items: [{ problemId: 3, note: '' }] },
  { id: 4, slug: 'mixed', title: '综合自测', intro: '四道题混着来一遍。', accent: '#d97706', sort: 3, isPublic: true, items: [{ problemId: 1, note: '' }, { problemId: 2, note: '' }, { problemId: 3, note: '' }, { problemId: 4, note: '' }] }
]

function mockTrainingOut(t: any, me: any) {
  const solvedIds = new Set(
    submissions.filter((x: any) => x.verdict === 'AC').map((x: any) => x.problemId)
  )
  return {
    id: t.id,
    slug: t.slug,
    title: t.title,
    intro: t.intro,
    accent: t.accent,
    sort: t.sort,
    isPublic: t.isPublic,
    total: t.items.length,
    solved: me ? t.items.filter((i: any) => solvedIds.has(i.problemId)).length : 0
  }
}

function mockTrainingDetail(t: any, me: any) {
  const solvedIds = new Set(
    submissions.filter((x: any) => x.verdict === 'AC').map((x: any) => x.problemId)
  )
  const attempted = new Set(submissions.map((x: any) => x.problemId))
  const items = t.items
    .map((it: any, i: number) => {
      const p = problems.find((x: any) => x.id === it.problemId)
      if (!p) return null
      return {
        id: t.id * 1000 + i,
        problemId: p.id,
        displayId: p.displayId,
        title: p.title,
        difficulty: p.difficulty,
        submitCount: p.submitCount,
        acceptCount: p.acceptCount,
        note: it.note || '',
        myStatus: solvedIds.has(p.id) ? 'solved' : attempted.has(p.id) ? 'attempted' : 'none'
      }
    })
    .filter(Boolean)
  const out = mockTrainingOut(t, me)
  out.solved = items.filter((x: any) => x.myStatus === 'solved').length
  return { list: out, items }
}

const mockSecurity = { question: '', answer: '' }
let mockResetCode = ''

const mockNotifications: any[] = [
  {
    id: 1,
    type: 'comment',
    title: '有人评论了你的帖子《为什么我的 SPJ 一直 WA》',
    content: '看看 checker 是不是读多了一行…',
    link: '/discuss/1',
    actorName: 'solver',
    actorAvatar: '',
    isRead: false,
    createdAt: new Date().toISOString()
  },
  {
    id: 2,
    type: 'system',
    title: '欢迎使用 FS OJ',
    content: '题库、训练题单、比赛、讨论区都已就绪。',
    link: '',
    actorName: '',
    actorAvatar: '',
    isRead: true,
    createdAt: new Date(Date.now() - 86400000).toISOString()
  }
]

let uid = 100
const nextId = () => ++uid

function ok<T>(data: T) {
  return { code: 0, message: 'ok', data }
}

function fail(message: string, code = 400) {
  return { code, message, data: null }
}

function userFromToken(token?: string) {
  if (!token || !token.startsWith(TOKEN_PREFIX)) return null
  const username = token.slice(TOKEN_PREFIX.length)
  return users.find((u) => u.username === username) || null
}

function publicUser(u: any) {
  const { password, ...rest } = u
  return rest
}

function paged<T>(list: T[], page = 1, pageSize = 20) {
  const p = Number(page) || 1
  const size = Number(pageSize) || 20
  return { list: list.slice((p - 1) * size, p * size), total: list.length, page: p, pageSize: size }
}

function pseudo(a: number, b: number, c: number) {
  let x = (a * 7919 + b * 104729 + c * 15485863) % 1000
  x = (x * 9301 + 49297) % 233280
  return Math.floor((x / 233280) * 100)
}

/* ------------------------------------------------------------------ */
/* 提交进度模拟：根据 createdAt 推演，无需后台定时器                     */
/* ------------------------------------------------------------------ */
function progressOf(sub: any) {
  const elapsed = Date.now() - new Date(sub.createdAt).getTime()
  if (sub.verdict === 'CE') {
    if (elapsed < COMPILE_MS) return { status: 'judging', revealed: 0, done: false }
    return { status: 'finished', revealed: 0, done: true }
  }
  const started = elapsed - COMPILE_MS
  if (started < 0) return { status: 'judging', revealed: 0, done: false }
  const revealed = Math.min(sub.cases.length, Math.floor(started / CASE_MS))
  return { status: revealed >= sub.cases.length ? 'finished' : 'judging', revealed, done: revealed >= sub.cases.length }
}

function materialize(sub: any): Submission {
  const user = users.find((u) => u.id === sub.userId)
  const problem = problems.find((p) => p.id === sub.problemId)
  const prog = progressOf(sub)
  const revealedCases = sub.cases.slice(0, prog.revealed)
  const worst = revealedCases.find((c: any) => c.verdict !== 'AC')?.verdict
  const verdict = prog.done ? sub.verdict : revealedCases.length ? (worst || 'AC') : 'PENDING'
  const times = revealedCases.map((c: any) => c.timeMs)
  const mems = revealedCases.map((c: any) => c.memoryKb)
  return {
    id: sub.id,
    userId: sub.userId,
    username: user?.username || 'unknown',
    nickname: user?.nickname || '未知用户',
    problemId: sub.problemId,
    problemDisplayId: problem?.displayId || '-',
    problemTitle: problem?.title || '-',
    contestId: sub.contestId,
    language: sub.language,
    status: prog.done ? 'finished' : 'judging',
    verdict: (prog.done && sub.verdict === 'AC' && worst) ? worst : verdict,
    score: prog.done ? sub.score : Math.round(revealedCases.reduce((s: number, c: any) => s + c.score, 0)),
    timeUsedMs: times.length ? Math.max(...times) : 0,
    memoryUsedKb: mems.length ? Math.max(...mems) : 0,
    codeLength: sub.codeLength,
    sourceCode: sub.code,
    compileMessage: sub.compileMessage,
    cases: revealedCases,
    totalCases: sub.cases.length,
    createdAt: sub.createdAt,
    judgedAt: prog.done ? new Date(new Date(sub.createdAt).getTime() + COMPILE_MS + sub.cases.length * CASE_MS).toISOString() : undefined
  }
}

/* ------------------------------------------------------------------ */
/* 榜单                                                               */
/* ------------------------------------------------------------------ */
function buildScoreboard(contest: Contest & { participantIds: number[] }, meId?: number) {
  const cps = contestProblems[contest.id] || []
  const startMs = new Date(contest.startTime).getTime()
  const freezeAt = new Date(contest.endTime).getTime() - contest.freezeMinutes * 60000
  const frozen = contest.status === 'running' && Date.now() > freezeAt && Date.now() < new Date(contest.endTime).getTime()

  const rows = contest.participantIds.map((userId) => {
    const user = users.find((u) => u.id === userId)!
    let solved = 0
    let penalty = 0
    let score = 0
    const cells = cps.map((cp) => {
      const r = pseudo(userId, cp.problemId, contest.id)
      const finishMinutes = 3 + (r % 90)
      if (r < 42) {
        const attempts = r % 3
        const hide = frozen && user.id !== meId && r % 3 === 0
        solved++
        penalty += finishMinutes + attempts * 20
        score += cp.score
        return {
          alias: cp.alias,
          verdict: hide ? ('FROZEN' as const) : ('AC' as const),
          attempts,
          score: hide ? 0 : cp.score,
          timeMinutes: hide ? 0 : finishMinutes
        }
      }
      if (r < 62) {
        const attempts = 1 + (r % 4)
        return { alias: cp.alias, verdict: 'FAIL' as const, attempts, score: 0, timeMinutes: 0 }
      }
      return { alias: cp.alias, verdict: 'NONE' as const, attempts: 0, score: 0, timeMinutes: 0 }
    })
    if (frozen && user.id !== meId) {
      // 封榜期间对外展示的分数只统计已公开部分
      score = cells.reduce((s, c) => s + c.score, 0)
      solved = cells.filter((c) => c.verdict === 'AC').length
    }
    return {
      rank: 0,
      userId,
      username: user.username,
      nickname: user.nickname,
      solved,
      penalty,
      score,
      cells
    }
  })

  rows.sort((a, b) =>
    contest.rule === 'ACM'
      ? b.solved - a.solved || a.penalty - b.penalty
      : b.score - a.score || a.penalty - b.penalty
  )
  rows.forEach((r, i) => (r.rank = i + 1))
  return {
    rule: contest.rule,
    frozen,
    freezeAt: frozen ? new Date(freezeAt).toISOString() : null,
    rows,
    total: rows.length
  }
}

/* ------------------------------------------------------------------ */
/* 路由                                                               */
/* ------------------------------------------------------------------ */
/* 公告与收藏在 mock 模式下用内存数组模拟，方便不启动后端时看界面 */
const mockAnnouncements: any[] = [
  {
    id: 1,
    title: '欢迎来到 FS OJ',
    content: '题库、评测、比赛、讨论、训练题单都能直接用了。提交后到「评测记录」可以看每个测试点的结果。',
    level: 'info',
    isPinned: true,
    isVisible: true,
    authorId: 1,
    author: '平台管理员',
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString()
  }
]
const mockFavorites: Record<string, number[]> = {}

export async function mockRequest(method: string, url: string, params: any = {}, body: any = {}): Promise<any> {
  await delay()
  const m = method.toUpperCase()
  const path = url.split('?')[0].replace(/^\/api\/v1/, '')
  const q = params || {}
  const token = typeof localStorage !== 'undefined' ? localStorage.getItem('oj_token') || '' : ''
  const me = userFromToken(token)

  const needAuth = () => !me

  let match: RegExpMatchArray | null

  /* ------------------------- 公告 / 收藏 -------------------------- */
  if (path === '/announcements' && m === 'GET') {
    return ok(mockAnnouncements.filter((a) => a.isVisible).slice(0, Number(q.limit) || 5))
  }

  if ((match = path.match(/^\/problems\/([A-Za-z0-9]+)\/favorite$/)) && m === 'POST') {
    if (needAuth()) return fail('请先登录', 401)
    const p = problems.find((x) => x.displayId === match![1])
    if (!p) return fail('题目不存在', 404)
    const key = me!.username
    const ids = mockFavorites[key] || (mockFavorites[key] = [])
    const i = ids.indexOf(p.id)
    if (i >= 0) ids.splice(i, 1)
    else ids.push(p.id)
    return ok({ favorited: i < 0, count: ids.length })
  }

  if (path === '/users/me/favorites' && m === 'GET') {
    if (needAuth()) return fail('请先登录', 401)
    const ids = mockFavorites[me!.username] || []
    const list = problems
      .filter((p) => ids.includes(p.id))
      .map((p) => ({ ...p, myFavorite: true, myStatus: 'none' }))
    return ok({ list, total: list.length, page: 1, pageSize: list.length })
  }

  if (path === '/admin/announcements' && m === 'GET') return ok(mockAnnouncements)

  if (path === '/admin/announcements' && m === 'POST') {
    const item = {
      id: Math.max(0, ...mockAnnouncements.map((a) => a.id)) + 1,
      level: 'info',
      isPinned: false,
      isVisible: true,
      authorId: 1,
      author: '平台管理员',
      ...body,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
    mockAnnouncements.unshift(item)
    return ok(item)
  }

  if ((match = path.match(/^\/admin\/announcements\/(\d+)$/))) {
    const item = mockAnnouncements.find((a) => a.id === Number(match![1]))
    if (!item) return fail('公告不存在', 404)
    if (m === 'PUT') {
      Object.assign(item, body, { updatedAt: new Date().toISOString() })
      return ok(item)
    }
    if (m === 'DELETE') {
      mockAnnouncements.splice(mockAnnouncements.indexOf(item), 1)
      return ok({ deleted: true })
    }
  }

  /* ----------------------------- auth ----------------------------- */
  /* ---------------------- 忘记密码 / 安全问题 ---------------------- */
  if (path === '/auth/forgot/question' && m === 'GET') {
    const uname = String(params.username || '')
    const user = users.find((u: any) => u.username === uname)
    if (!user) return fail('没有这个用户名', 404)
    if (!mockSecurity.question) return fail('这个账号还没设置安全问题，请让管理员在后台生成一个重置码', 400)
    return ok({ username: uname, question: mockSecurity.question })
  }

  if (path === '/auth/forgot/verify' && m === 'POST') {
    const user = users.find((u: any) => u.username === String(body.username || ''))
    if (!user) return fail('没有这个用户名', 404)
    if (!mockSecurity.question) return fail('这个账号还没设置安全问题', 400)
    if (String(body.answer || '').trim().toLowerCase() !== mockSecurity.answer) return fail('答案不正确', 400)
    return ok({ code: 'demo2code', expiresAt: new Date(Date.now() + 600000).toISOString() })
  }

  if (path === '/auth/forgot/reset' && m === 'POST') {
    const user = users.find((u: any) => u.username === String(body.username || ''))
    if (!user) return fail('没有这个用户名', 404)
    if (String(body.newPassword || '').length < 6) return fail('新密码至少 6 位', 400)
    const code = String(body.code || '').trim()
    if (code !== 'demo2code' && code !== mockResetCode) return fail('重置码不正确或已经用过', 400)
    mockResetCode = ''
    return ok({ reset: true })
  }

  if (path === '/users/me/security' && m === 'GET') {
    if (!me) return fail('未登录', 401)
    return ok({ question: mockSecurity.question, hasAnswer: !!mockSecurity.question })
  }

  if (path === '/users/me/security' && m === 'PUT') {
    if (!me) return fail('未登录', 401)
    mockSecurity.question = String(body.question || '').trim()
    mockSecurity.answer = String(body.answer || '').trim().toLowerCase()
    return ok({ question: mockSecurity.question, hasAnswer: true })
  }

  if (path === '/auth/login' && m === 'POST') {
    const user = users.find((u) => u.username === body.username)
    if (!user || user.password !== body.password) return fail('用户名或密码错误', 401)
    if (user.isBanned) return fail('该账号已被封禁', 403)
    return ok({ token: TOKEN_PREFIX + user.username, user: publicUser(user) })
  }

  if (path === '/auth/register' && m === 'POST') {
    const { username, password, email } = body
    if (!username || username.length < 3) return fail('用户名至少 3 个字符')
    if (!password || password.length < 6) return fail('密码至少 6 位')
    if (users.some((u) => u.username === username)) return fail('用户名已存在')
    const user = {
      id: nextId(),
      username,
      password,
      nickname: username,
      email: email || '',
      role: 'user' as const,
      solvedCount: 0,
      submitCount: 0,
      acceptCount: 0,
      rating: 0,
      bio: '',
      createdAt: new Date().toISOString()
    }
    users.push(user as any)
    return ok({ token: TOKEN_PREFIX + user.username, user: publicUser(user) })
  }

  if (path === '/auth/logout' && m === 'POST') return ok(true)

  if (path === '/auth/me' && m === 'GET') {
    if (!me) return fail('未登录', 401)
    return ok(publicUser(me))
  }

  if (path === '/auth/password' && m === 'PUT') {
    if (!me) return fail('未登录', 401)
    if (me.password !== body.oldPassword) return fail('原密码不正确')
    me.password = body.newPassword
    return ok(true)
  }

  /* ----------------------------- users ---------------------------- */
  if ((match = path.match(/^\/users\/([^/]+)\/stats$/)) && m === 'GET') {
    const user = users.find((u) => u.username === match![1])
    if (!user) return fail('用户不存在', 404)
    const mine = submissions.filter((s) => s.userId === user.id)
    const solvedIds = new Set(mine.filter((s) => s.verdict === 'AC').map((s) => s.problemId))
    const byDifficulty = [1, 2, 3, 4, 5, 6, 7].map((d) => ({
      difficulty: d,
      total: problems.filter((p) => p.difficulty === d).length,
      solved: problems.filter((p) => p.difficulty === d && solvedIds.has(p.id)).length
    }))
    const verdictCount: Record<string, number> = {}
    mine.forEach((s) => (verdictCount[s.verdict] = (verdictCount[s.verdict] || 0) + 1))
    return ok({
      solvedCount: user.solvedCount,
      submitCount: user.submitCount,
      acceptCount: user.acceptCount,
      acceptRate: mine.length ? mine.filter((s) => s.verdict === 'AC').length / mine.length : 0,
      byDifficulty,
      verdictCount,
      recent: mine.slice(0, 8).map(materialize)
    })
  }

  if ((match = path.match(/^\/users\/([^/]+)\/calendar$/)) && m === 'GET') {
    const user = users.find((u) => u.username === match![1])
    if (!user) return fail('用户不存在', 404)
    const span = Number(q.days) || 182
    const bucket = new Map<string, { date: string; count: number; ac: number }>()
    for (const s of submissions.filter((x) => x.userId === user.id)) {
      const d = String(s.createdAt).slice(0, 10)
      const cur = bucket.get(d) || { date: d, count: 0, ac: 0 }
      cur.count++
      if (s.verdict === 'AC') cur.ac++
      bucket.set(d, cur)
    }
    const days = [...bucket.values()].sort((a, b) => a.date.localeCompare(b.date))
    return ok({
      days,
      total: days.reduce((n, d) => n + d.count, 0),
      ac: days.reduce((n, d) => n + d.ac, 0),
      max: days.reduce((n, d) => Math.max(n, d.count), 0),
      span
    })
  }

  if ((match = path.match(/^\/users\/([^/]+)\/submissions$/)) && m === 'GET') {
    const user = users.find((u) => u.username === match![1])
    if (!user) return fail('用户不存在', 404)
    const list = submissions.filter((s) => s.userId === user.id).map(materialize)
    return ok(paged(list, q.page, q.pageSize))
  }

  if ((match = path.match(/^\/users\/([^/]+)$/)) && m === 'GET') {
    const user = users.find((u) => u.username === match![1])
    if (!user) return fail('用户不存在', 404)
    return ok(publicUser(user))
  }

  if (path === '/users/me' && m === 'PUT') {
    if (!me) return fail('未登录', 401)
    Object.assign(me, { nickname: body.nickname ?? me.nickname, bio: body.bio ?? me.bio, email: body.email ?? me.email })
    return ok(publicUser(me))
  }

  if (path === '/users/me/avatar' && m === 'POST') {
    if (!me) return fail('未登录', 401)
    me.avatarUrl = body instanceof FormData ? '/mock-avatar.png' : body.avatarUrl || ''
    return ok({ avatarUrl: me.avatarUrl })
  }

  /* ------------------------ 团队私有资源（mock） ------------------------ */
  {
    const tm = (path.match(/^\/teams\/(\d+)\/(problems|problem-copy|training|contests)(\/.*)?$/) || []) as any
    if (tm) {
      if (!me) return fail('未登录', 401)
      const tid = Number(tm[1])
      const kind = tm[2]
      const rest = tm[3] || ''
      const t = mockTeams.find((x) => x.id === tid)
      if (!t || !mockTeamMemberRole(t, me.id)) return fail('团队不存在', 404)
      const canManage = ['owner', 'admin'].includes(mockTeamMemberRole(t, me.id))
      if (!canManage) return fail('只有团长或管理员能管理团队资源', 403)

      const res = mockTeamRes(tid)
      const decorate = (p: any) => ({ ...p, ownerTeamId: tid, ownerTeamName: t.name, caseCount: p.caseCount || 0 })

      // 题目
      if (kind === 'problems' && !rest && m === 'GET') return ok(res.problems.map((id: number) => decorate(problems.find((p) => p.id === id) || {})))
      if (kind === 'problems' && !rest && m === 'POST') {
        const pid = Math.max(0, ...problems.map((p) => p.id)) + 1
        const np: any = {
          id: pid,
          displayId: 'P' + (1000 + pid),
          title: body.title || '未命名题目',
          difficulty: Number(body.difficulty ?? 2),
          description: body.description || '',
          inputFormat: body.inputFormat || '',
          outputFormat: body.outputFormat || '',
          hint: body.hint || '',
          samples: body.samples || [],
          timeLimitMs: Number(body.timeLimitMs ?? 1000),
          memoryLimitMb: Number(body.memoryLimitMb ?? 256),
          judgeMode: body.judgeMode || 'normal',
          caseCount: 0,
          tags: [],
          submitCount: 0,
          acceptCount: 0,
          isPublic: false,
          ownerTeamId: tid,
          ownerTeamName: t.name,
          createdAt: new Date().toISOString()
        }
        problems.push(np)
        res.problems.push(pid)
        return ok(np)
      }
      if (/^\/\d+$/.test(rest)) {
        const pid = Number(rest.slice(1))
        const idx = problems.findIndex((p) => p.id === pid)
        if (idx < 0) return fail('题目不存在', 404)
        if (kind === 'problems' && m === 'PUT') {
          Object.assign(problems[idx], {
            title: body.title ?? problems[idx].title,
            difficulty: body.difficulty ?? problems[idx].difficulty,
            description: body.description ?? problems[idx].description,
            inputFormat: body.inputFormat ?? problems[idx].inputFormat,
            outputFormat: body.outputFormat ?? problems[idx].outputFormat,
            hint: body.hint ?? problems[idx].hint,
            samples: body.samples ?? problems[idx].samples,
            timeLimitMs: body.timeLimitMs ?? problems[idx].timeLimitMs,
            memoryLimitMb: body.memoryLimitMb ?? problems[idx].memoryLimitMb,
            judgeMode: body.judgeMode ?? problems[idx].judgeMode
          })
          return ok(decorate(problems[idx]))
        }
        if (kind === 'problems' && m === 'DELETE') {
          res.problems = res.problems.filter((x: number) => x !== pid)
          return ok(true)
        }
      }
      // 测试点（mock 只回空列表，够页面不报错）
      if (kind === 'problems' && /^\/\d+\/testdata/.test(rest) && m === 'GET') return ok([])
      if (kind === 'problems' && /^\/\d+\/testdata$/.test(rest) && m === 'POST') return ok({ version: 1, caseCount: (body.cases || []).length })
      if (kind === 'problems' && /\/checker$/.test(rest)) return ok({ ok: true, message: 'mock 模式跳过编译' })
      if (kind === 'problems' && /\/rejudge$/.test(rest)) return ok({ queued: res.problems.length })

      // 复制公共题
      if (kind === 'problem-copy' && m === 'POST') {
        const src = problems.find((p) => p.id === Number(body.problemId))
        if (!src) return fail('题目不存在', 404)
        const pid = Math.max(0, ...problems.map((p) => p.id)) + 1
        const np: any = { ...src, id: pid, displayId: 'P' + (1000 + pid), isPublic: false, ownerTeamId: tid, ownerTeamName: t.name, submitCount: 0, acceptCount: 0, createdAt: new Date().toISOString() }
        problems.push(np)
        res.problems.push(pid)
        return ok(np)
      }

      // 题单
      if (kind === 'training' && !rest && m === 'GET') return ok(res.trainings)
      if (kind === 'training' && !rest && m === 'POST') {
        const nt = { id: ++mockTeamResSeq, title: body.title || '新题单', slug: 't' + tid + '-' + mockTeamResSeq, intro: '', total: 0, solved: 0, items: [] }
        res.trainings.push(nt)
        return ok(nt)
      }
      if (kind === 'training' && /^\/\d+$/.test(rest)) {
        const tix = res.trainings.findIndex((x: any) => x.id === Number(rest.slice(1)))
        if (tix < 0) return fail('题单不存在', 404)
        if (m === 'PUT') { Object.assign(res.trainings[tix], { title: body.title ?? res.trainings[tix].title }); return ok(res.trainings[tix]) }
        if (m === 'DELETE') { res.trainings.splice(tix, 1); return ok(true) }
      }
      if (kind === 'training' && /^\/\d+\/items$/.test(rest) && m === 'PUT') {
        const tix = res.trainings.findIndex((x: any) => x.id === Number(rest.split('/')[1]))
        if (tix < 0) return fail('题单不存在', 404)
        const items = body.items || []
        res.trainings[tix].items = items
        res.trainings[tix].total = items.length
        return ok(res.trainings[tix])
      }

      // 比赛
      if (kind === 'contests' && !rest && m === 'GET') return ok(res.contests)
      if (kind === 'contests' && !rest && m === 'POST') {
        const nc = {
          id: ++mockTeamResSeq,
          title: body.title || '团队比赛',
          description: body.description || '',
          rule: body.rule || 'ACM',
          startTime: body.startTime || new Date().toISOString(),
          endTime: body.endTime || new Date().toISOString(),
          freezeMinutes: Number(body.freezeMinutes || 0),
          status: 'upcoming',
          ownerTeamId: tid,
          ownerTeamName: t.name,
          problemCount: (body.problemIds || []).length,
          participantCount: 0
        }
        res.contests.push(nc)
        return ok(nc)
      }
      if (kind === 'contests' && /^\/\d+$/.test(rest)) {
        const cix = res.contests.findIndex((x: any) => x.id === Number(rest.slice(1)))
        if (cix < 0) return fail('比赛不存在', 404)
        if (m === 'PUT') { Object.assign(res.contests[cix], body, { ownerTeamId: tid, ownerTeamName: t.name }); return ok(res.contests[cix]) }
        if (m === 'DELETE') { res.contests.splice(cix, 1); return ok(true) }
      }
    }
  }

  /* ---------------------------- teams ----------------------------- */
  if (path === '/teams' && m === 'GET') {
    if (!me) return fail('未登录', 401)
    return ok(mockTeams.filter((t) => mockTeamMemberRole(t, me.id)).map((t) => mockTeamOut(t, me)))
  }

  if (path === '/teams' && m === 'POST') {
    if (!me) return fail('未登录', 401)
    const name = String(body.name || '').trim()
    if (!name) return fail('团队名不能为空', 400)
    const t = {
      id: ++mockTeamId,
      name,
      intro: body.intro || '',
      ownerId: me.id,
      inviteCode: Math.random().toString(36).slice(2, 10).toUpperCase(),
      isPublic: body.isPublic !== false,
      createdAt: new Date().toISOString(),
      members: [{ userId: me.id, role: 'owner', joinedAt: new Date().toISOString() }],
      assignments: []
    }
    mockTeams.push(t)
    return ok(mockTeamOut(t, me))
  }

  if (path === '/teams/join' && m === 'POST') {
    if (!me) return fail('未登录', 401)
    const code = String(body.code || '').trim().toUpperCase()
    const t = mockTeams.find((x) => x.inviteCode === code)
    if (!t) return fail('邀请码不存在，确认一下有没有输错', 404)
    if (!mockTeamMemberRole(t, me.id)) {
      t.members.push({ userId: me.id, role: 'member', joinedAt: new Date().toISOString() })
    }
    return ok(mockTeamOut(t, me))
  }

  if (path === '/teams/mine/assignments' && m === 'GET') {
    if (!me) return fail('未登录', 401)
    const out: any[] = []
    for (const t of mockTeams) {
      if (!mockTeamMemberRole(t, me.id)) continue
      for (const a of mockTeamAssignments(t)) {
        const training = mockTrainings.find((x) => x.id === a.trainingListId)
        const pids = training ? training.items.map((i: any) => i.problemId) : []
        const solved = mockSolvedOf(me.id)
        const solvedCount = pids.filter((p: any) => solved.has(p)).length
        out.push({
          id: a.id, teamId: t.id, teamName: t.name, title: a.title, dueAt: a.dueAt,
          trainingListId: a.trainingListId, trainingSlug: a.trainingSlug,
          total: pids.length, solved: solvedCount,
          done: pids.length > 0 && solvedCount >= pids.length
        })
      }
    }
    return ok(out)
  }

  if ((match = path.match(/^\/teams\/(\d+)\/assignments\/(\d+)$/)) && m === 'GET') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    if (!mockTeamMemberRole(t, me.id)) return fail('你不在这个团队里', 403)
    const a = t.assignments.find((x: any) => x.id === Number(match![2]))
    if (!a) return fail('作业不存在', 404)
    const training = mockTrainings.find((x) => x.id === a.trainingListId)
    const items = (training ? training.items : []).map((it: any, i: number) => {
      const p = problems.find((x: any) => x.id === it.problemId)
      return { idx: i + 1, problemId: it.problemId, displayId: p ? p.displayId : '', title: p ? p.title : '', difficulty: p ? p.difficulty : 1, note: it.note || '' }
    })
    const rows = t.members.map((m: any) => {
      const u = users.find((x: any) => x.id === m.userId)
      const solved = mockSolvedOf(m.userId)
      const attempted = new Set(submissions.filter((s: any) => s.userId === m.userId).map((s: any) => s.problemId))
      const cells = items.map((it: any) => ({
        status: solved.has(it.problemId) ? 'solved' : attempted.has(it.problemId) ? 'attempted' : 'none'
      }))
      return {
        userId: m.userId,
        username: u ? u.username : '',
        nickname: u ? u.nickname : '',
        avatarUrl: u ? u.avatarUrl || '' : '',
        role: m.role,
        solved: cells.filter((c: any) => c.status === 'solved').length,
        cells
      }
    })
    return ok({
      id: a.id, teamId: t.id, title: a.title, dueAt: a.dueAt || '', createdAt: a.createdAt,
      trainingListId: a.trainingListId, problems: items, rows
    })
  }

  if ((match = path.match(/^\/teams\/(\d+)\/assignments$/)) && m === 'POST') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    const role = mockTeamMemberRole(t, me.id)
    if (role !== 'owner' && role !== 'admin') return fail('只有团长或管理员能布置作业', 403)
    const training = mockTrainings.find((x) => x.id === Number(body.trainingListId))
    if (!training) return fail('题单不存在', 404)
    t.assignments.push({
      id: Math.max(0, ...t.assignments.map((x: any) => x.id)) + 1,
      trainingListId: training.id,
      title: body.title || training.title,
      dueAt: body.dueAt || '',
      createdAt: new Date().toISOString()
    })
    return ok(mockTeamAssignments(t))
  }

  if ((match = path.match(/^\/teams\/(\d+)\/assignments\/(\d+)$/)) && m === 'DELETE') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    const role = mockTeamMemberRole(t, me.id)
    if (role !== 'owner' && role !== 'admin') return fail('没有权限', 403)
    t.assignments = t.assignments.filter((x: any) => x.id !== Number(match![2]))
    return ok(true)
  }

  if ((match = path.match(/^\/teams\/(\d+)\/members\/(\d+)$/)) && m === 'DELETE') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    const myRole = mockTeamMemberRole(t, me.id)
    if (myRole !== 'owner' && myRole !== 'admin') return fail('没有权限', 403)
    const targetRole = mockTeamMemberRole(t, Number(match![2]))
    if (targetRole === 'owner') return fail('不能移出团长', 400)
    if (targetRole === 'admin' && myRole !== 'owner') return fail('只有团长能移出管理员', 403)
    t.members = t.members.filter((x: any) => x.userId !== Number(match![2]))
    return ok(true)
  }

  if ((match = path.match(/^\/teams\/(\d+)\/members\/(\d+)$/)) && m === 'PUT') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    if (mockTeamMemberRole(t, me.id) !== 'owner') return fail('只有团长能改成员角色', 403)
    const m2 = t.members.find((x: any) => x.userId === Number(match![2]))
    if (!m2) return fail('该用户不在团队里', 404)
    if (m2.role === 'owner') return fail('不能改团长的角色', 400)
    m2.role = body.role === 'admin' ? 'admin' : 'member'
    return ok(true)
  }

  if ((match = path.match(/^\/teams\/(\d+)\/leave$/)) && m === 'POST') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    const role = mockTeamMemberRole(t, me.id)
    if (!role) return fail('你不在这个团队里', 404)
    if (role === 'owner') return fail('团长不能直接退出，先解散团队或把团长转给别人', 400)
    t.members = t.members.filter((x: any) => x.userId !== me.id)
    return ok(true)
  }

  if ((match = path.match(/^\/teams\/(\d+)$/)) && m === 'GET') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    const role = mockTeamMemberRole(t, me.id)
    if (!role && !t.isPublic) return fail('团队不存在', 404)
    return ok({ team: mockTeamOut(t, me), members: mockTeamMembers(t), assignments: mockTeamAssignments(t) })
  }

  if ((match = path.match(/^\/teams\/(\d+)$/)) && m === 'PUT') {
    if (!me) return fail('未登录', 401)
    const t = mockTeams.find((x) => x.id === Number(match![1]))
    if (!t) return fail('团队不存在', 404)
    const role = mockTeamMemberRole(t, me.id)
    if (role !== 'owner' && role !== 'admin') return fail('只有团长或管理员能改团队信息', 403)
    if (body.name) t.name = String(body.name).trim()
    if (body.intro !== undefined) t.intro = body.intro
    if (body.isPublic !== undefined) t.isPublic = !!body.isPublic
    return ok(mockTeamOut(t, me))
  }

  if ((match = path.match(/^\/teams\/(\d+)$/)) && m === 'DELETE') {
    if (!me) return fail('未登录', 401)
    const idx = mockTeams.findIndex((x) => x.id === Number(match![1]))
    if (idx < 0) return fail('团队不存在', 404)
    if (mockTeamMemberRole(mockTeams[idx], me.id) !== 'owner') return fail('只有团长能解散团队', 403)
    mockTeams.splice(idx, 1)
    return ok(true)
  }

  /* ---------------------------- training -------------------------- */
  if (path === '/training' && m === 'GET') {
    return ok(mockTrainings.filter((t) => t.isPublic || me?.role === 'admin').map((t) => mockTrainingOut(t, me)))
  }

  if ((match = path.match(/^\/training\/([\w-]+)$/)) && m === 'GET') {
    const t = mockTrainings.find((x) => x.slug === match![1])
    if (!t) return fail('题单不存在', 404)
    if (!t.isPublic && me?.role !== 'admin') return fail('题单不存在', 404)
    return ok(mockTrainingDetail(t, me))
  }

  /* ---------------------------- problems -------------------------- */
  if (path === '/tags' && m === 'GET') return ok(tags)

  if (path === '/problems' && m === 'GET') {
    let list = problems.filter((p) => p.isPublic || me?.role === 'admin')
    if (q.keyword) {
      const kw = String(q.keyword).toLowerCase()
      list = list.filter((p) => p.title.toLowerCase().includes(kw) || p.displayId.toLowerCase().includes(kw))
    }
    if (q.difficulty) list = list.filter((p) => p.difficulty === Number(q.difficulty))
    if (q.tagIds) {
      const ids = String(q.tagIds)
        .split(',')
        .filter(Boolean)
        .map(Number)
      if (ids.length) list = list.filter((p) => p.tags.some((t) => ids.includes(t.id)))
    }
    if (q.status && q.status !== 'all' && me) {
      const mine = submissions.filter((s) => s.userId === me.id)
      list = list.filter((p) => {
        const related = mine.filter((s) => s.problemId === p.id)
        if (q.status === 'solved') return related.some((s) => s.verdict === 'AC')
        if (q.status === 'attempted') return related.length > 0 && !related.some((s) => s.verdict === 'AC')
        if (q.status === 'todo') return related.length === 0
        return true
      })
    }
    const enriched = list.map((p) => {
      const mine = me ? submissions.filter((s) => s.userId === me.id && s.problemId === p.id) : []
      return {
        ...p,
        myStatus: !mine.length ? 'none' : mine.some((s) => s.verdict === 'AC') ? 'solved' : 'attempted'
      }
    })
    return ok(paged(enriched, q.page, q.pageSize ?? 20))
  }

  if ((match = path.match(/^\/problems\/([^/]+)\/stats$/)) && m === 'GET') {
    const p = problems.find((x) => x.displayId === match![1])
    if (!p) return fail('题目不存在', 404)
    const related = submissions.filter((s) => s.problemId === p.id)
    const verdictCount: Record<string, number> = {}
    related.forEach((s) => (verdictCount[s.verdict] = (verdictCount[s.verdict] || 0) + 1))
    return ok({
      submitCount: p.submitCount,
      acceptCount: p.acceptCount,
      acceptRate: p.acceptCount / p.submitCount,
      verdictCount,
      avgTimeMs: Math.round(related.reduce((s, x) => s + x.timeUsedMs, 0) / Math.max(1, related.length))
    })
  }

  if ((match = path.match(/^\/problems\/([^/]+)$/)) && m === 'GET') {
    const p = problems.find((x) => x.displayId === match![1])
    if (!p) return fail('题目不存在', 404)
    if (!p.isPublic && me?.role !== 'admin') return fail('题目不可见', 403)
    const mine = me ? submissions.filter((s) => s.userId === me.id && s.problemId === p.id) : []
    return ok({
      ...p,
      myStatus: !mine.length ? 'none' : mine.some((s) => s.verdict === 'AC') ? 'solved' : 'attempted'
    })
  }

  /* --------------------------- submissions ------------------------ */
  if (path === '/submissions' && m === 'POST') {
    if (!me) return fail('请先登录', 401)
    const problem = problems.find((p) => p.id === Number(body.problemId))
    if (!problem) return fail('题目不存在', 404)
    const code = String(body.code || '')
    if (code.length < 10) return fail('代码过短')
    if (code.length > 64000) return fail('代码长度超出限制（64KB）')

    const isCE = !/int\s+main\s*\(/.test(code)
    const hash = (code.length * 7 + problem.id * 13) % 10
    const plan = isCE ? 'CE' : hash < 8 ? 'AC' : hash === 8 ? 'WA' : 'TLE'
    const caseCount = problem.caseCount
    const cases = isCE
      ? []
      : Array.from({ length: caseCount }, (_, i) => {
          let v = 'AC'
          if (plan !== 'AC' && i === caseCount - 1) v = plan
          if (plan === 'WA' && i === 1) v = 'WA'
          return {
            index: i + 1,
            verdict: v as any,
            timeMs: v === 'TLE' ? problem.timeLimitMs : 10 + ((i * 37 + hash * 11) % 60),
            memoryKb: v === 'MLE' ? problem.memoryLimitMb * 1024 : 2900 + ((i * 71 + hash * 13) % 2200),
            score: v === 'AC' ? 100 / caseCount : 0
          }
        })

    const sub = {
      id: nextId(),
      userId: me.id,
      problemId: problem.id,
      contestId: body.contestId || null,
      language: body.language || 'cpp17',
      status: 'judging',
      verdict: plan as any,
      score: Math.round(cases.reduce((s: number, c: any) => s + c.score, 0)),
      timeUsedMs: 0,
      memoryUsedKb: 0,
      codeLength: code.length,
      code,
      compileMessage: isCE
        ? "main.cpp:6:24: error: expected ';' before 'cout'\n    6 |     cout << a + b << '\\n';\n      |                        ^\n      |                        ;\n"
        : '',
      cases,
      totalCases: caseCount,
      createdAt: new Date().toISOString()
    }
    submissions.unshift(sub as any)
    problem.submitCount++
    me.submitCount++
    if (plan === 'AC') {
      problem.acceptCount++
      me.solvedCount++
      me.acceptCount++
    }
    return ok({ id: sub.id })
  }

  if (path === '/submissions' && m === 'GET') {
    let list = submissions.slice()
    if (q.userId) list = list.filter((s) => s.userId === Number(q.userId))
    if (q.problemId) list = list.filter((s) => s.problemId === Number(q.problemId))
    if (q.contestId) list = list.filter((s) => s.contestId === Number(q.contestId))
    if (q.verdict) list = list.filter((s) => s.verdict === q.verdict)
    if (q.language) list = list.filter((s) => s.language === q.language)
    const mapped = list.map(materialize)
    return ok(paged(mapped, q.page, q.pageSize ?? 20))
  }

  if ((match = path.match(/^\/submissions\/(\d+)\/status$/)) && m === 'GET') {
    const sub = submissions.find((s) => s.id === Number(match![1]))
    if (!sub) return fail('提交不存在', 404)
    const dto = materialize(sub)
    return ok({
      id: dto.id,
      status: dto.status,
      verdict: dto.verdict,
      finishedCases: dto.cases.length,
      totalCases: dto.totalCases,
      score: dto.score,
      timeUsedMs: dto.timeUsedMs,
      memoryUsedKb: dto.memoryUsedKb
    })
  }

  if ((match = path.match(/^\/submissions\/(\d+)\/cases\/(\d+)$/)) && m === 'GET') {
    const sub = submissions.find((s) => s.id === Number(match![1]))
    if (!sub) return fail('提交不存在', 404)
    const dto = materialize(sub)
    const idx = Number(match![2])
    const c = dto.cases.find((x: any) => x.index === idx)
    if (!c) return fail('测试点不存在', 404)
    const prob = problems.find((p) => p.id === sub.problemId)
    const sampleIn = (prob?.samples?.[0]?.input ?? '1 2') + '\n'
    const sampleOut = (prob?.samples?.[0]?.output ?? '3') + '\n'
    const wrongOut = c.verdict === 'AC' ? sampleOut : sampleOut.replace(/\d/, (d) => String((Number(d) + 1) % 10))
    return ok({
      index: c.index,
      verdict: c.verdict,
      timeMs: c.timeMs,
      memoryKb: c.memoryKb,
      score: c.score,
      message: '',
      diffHint: (c as any).diffHint || '',
      input: sampleIn,
      userOutput: wrongOut,
      expected: sampleOut,
      hasUserOutput: true,
      truncated: false,
      problemTitle: prob?.title ?? '',
      problemDisplayId: prob?.displayId ?? ''
    })
  }

  if ((match = path.match(/^\/submissions\/(\d+)$/)) && m === 'GET') {
    const sub = submissions.find((s) => s.id === Number(match![1]))
    if (!sub) return fail('提交不存在', 404)
    return ok(materialize(sub))
  }

  /* --------------------------- 咕值 --------------------------- */
  const creditPartsOf = (u: any) => {
    const base = 100,
      recent = u.recentAccepted ?? 2,
      practice = Math.min(100, recent * 5),
      community = Math.min(100, (u.solutionCount || 0) * 8),
      achievement = 0
    return [
      { key: 'base', name: '基础信用', start: 100, max: 100, note: '骂人、抄袭、作弊等被举报核实，一次扣 50', score: base, events: 0 },
      { key: 'practice', name: '练习情况', start: 0, max: 100, note: '按近 7 天新通过的题目数实时算：每题 +5，封顶 100', score: practice, events: 0, recentAccepted: recent },
      { key: 'community', name: '社区贡献', start: 0, max: 100, note: '一篇题解通过审核 +8', score: community, events: 0 },
      { key: 'achievement', name: '获得成就', start: 0, max: 100, note: '由管理员在工单大厅授予，单项 1~20 分', score: achievement, events: 0 }
    ]
  }
  const creditRules = [
    { key: 'base', name: '基础信用', start: 100, max: 100, note: '骂人、抄袭、作弊等被举报核实，一次扣 50' },
    { key: 'practice', name: '练习情况', start: 0, max: 100, note: '按近 7 天新通过的题目数实时算：每题 +5，封顶 100' },
    { key: 'community', name: '社区贡献', start: 0, max: 100, note: '一篇题解通过审核 +8' },
    { key: 'achievement', name: '获得成就', start: 0, max: 100, note: '由管理员在工单大厅授予，单项 1~20 分' }
  ]
  const mockCredit = (u: any) => {
    const parts = creditPartsOf(u)
    return {
      summary: {
        userId: u.id, username: u.username, nickname: u.nickname, avatarUrl: u.avatarUrl, role: u.role,
        total: parts.reduce((s, p) => s + p.score, 0), maxTotal: 400, parts
      },
      events: [],
      rules: creditRules
    }
  }
  if ((match = path.match(/^\/users\/([^/]+)\/credit$/))) {
    const u = users.find((x: any) => x.username === decodeURIComponent(match![1]))
    if (!u) return fail('用户不存在', 404)
    return ok(mockCredit(u))
  }
  if ((match = path.match(/^\/admin\/users\/(\d+)\/credit$/))) {
    const u = users.find((x: any) => x.id === Number(match![1]))
    if (!u) return fail('用户不存在', 404)
    return ok(mockCredit(u))
  }

  /* --------------------------- 公开 Rated 赛审核工单 --------------------------- */
  const mockTickets: any[] = [
  {
    id: 2, kind: 'report', category: 'plagiarism', title: '用户 demo 的提交与题解代码完全一致',
    content: '提交 #1024（P1002）的 30 行代码和题解区「P1002 题解」一模一样，连变量名都没改。',
    reporterId: 3, reporterName: 'tourist_fan', targetType: 'submission', targetId: 1024,
    targetLabel: '1024', status: 'pending', handlerName: '', reply: '', creditAction: '',
    createdAt: '2026-12-18T09:20:00Z', updatedAt: '2026-12-18T09:20:00Z', handledAt: ''
  },
  {
    id: 1, kind: 'suggestion', category: 'feature', title: '希望题单支持导出成 PDF',
    content: '训练题单现在只能在线看，想打印出来给同学做，能不能加个导出 PDF 的按钮。',
    reporterId: 2, reporterName: '本地使用者', targetType: '', targetId: 0, targetLabel: '',
    status: 'resolved', handlerName: 'admin', reply: '收到，已排进计划，下个版本先做打印样式。',
    creditAction: '', createdAt: '2026-12-10T11:00:00Z', updatedAt: '2026-12-11T02:00:00Z',
    handledAt: '2026-12-11T02:00:00Z'
  }
]
const mockRequests: any[] = [
    {
      id: 1, contestId: 2, teamId: 1, teamName: '图灵社', applicantId: 2, applicantName: '本地使用者',
      note: '4 道题，都是队内自己出的，测试点齐全，想申请 Div.3 公开赛并计入 rating。',
      div: 3, problemCount: 4, status: 'pending', reviewerName: '', reviewNote: '',
      createdAt: '2026-12-18T10:00:00Z', reviewedAt: '',
      contestTitle: '周末周赛 #42', rule: 'OI', startTime: '2026-12-18T10:00:00Z', endTime: '2026-12-18T14:00:00Z',
      contestOwnerTeam: 1, contestRated: false, ratedAt: ''
    }
  ]
  if ((match = path.match(/^\/contests\/(\d+)\/request-rated$/))) {
    const cid = Number(match![1])
    const hit = mockRequests.filter((r) => r.contestId === cid)
    if (m === 'GET') return ok(hit.length ? hit[hit.length - 1] : null)
    if (m === 'POST') {
      const r = {
        id: mockRequests.length + 1, contestId: cid, teamId: 1, teamName: '图灵社',
        applicantId: me?.id || 2, applicantName: me?.nickname || '本地使用者',
        note: body?.note || '', div: Number(body?.div || 3), problemCount: 4, status: 'pending',
        reviewerName: '', reviewNote: '', createdAt: new Date().toISOString(), reviewedAt: '',
        contestTitle: '团队比赛 #' + cid, rule: 'ACM', startTime: '', endTime: '',
        contestOwnerTeam: 1, contestRated: false, ratedAt: ''
      }
      mockRequests.push(r)
      return ok({ id: r.id, status: 'pending', problemCount: r.problemCount, div: r.div })
    }
  }
  if (path === '/admin/contest-requests') {
    const st = params?.status
    return ok(st ? mockRequests.filter((r) => r.status === st) : mockRequests)
  }
  if ((match = path.match(/^\/admin\/contest-requests\/(\d+)\/review$/)) && m === 'POST') {
    const r = mockRequests.find((x) => x.id === Number(match![1]))
    if (!r) return fail('工单不存在', 404)
    r.status = body?.approve ? 'approved' : 'rejected'
    r.reviewNote = body?.note || ''
    r.reviewerName = me?.nickname || '管理员'
    r.reviewedAt = new Date().toISOString()
    return ok({ status: r.status, rated: !!body?.rated, div: Number(body?.div || r.div) })
  }

  /* ------------------------------ 通用工单 ------------------------------ */
  if (path === '/tickets/mine') return ok(mockTickets)
  if (path === '/tickets' && m === 'POST') {
    const t = {
      id: mockTickets.length + 1, kind: body?.kind || 'report', category: body?.category || 'other',
      title: body?.title || '', content: body?.content || '', reporterId: me?.id || 2,
      reporterName: me?.nickname || '本地使用者', targetType: body?.targetType || '',
      targetId: 0, targetLabel: body?.targetLabel || '', status: 'pending', handlerName: '',
      reply: '', creditAction: '', createdAt: new Date().toISOString(), updatedAt: new Date().toISOString(), handledAt: ''
    }
    mockTickets.unshift(t as any)
    return ok({ id: t.id, status: 'pending' })
  }
  if ((match = path.match(/^\/tickets\/(\d+)\/close$/)) && m === 'POST') {
    const t = mockTickets.find((x: any) => x.id === Number(match![1]))
    if (t) (t as any).status = 'rejected'
    return ok(true)
  }
  if (path === '/admin/tickets') {
    const st = params?.status
    const kd = params?.kind
    let arr = mockTickets.slice()
    if (st) arr = arr.filter((t: any) => t.status === st)
    if (kd) arr = arr.filter((t: any) => t.kind === kd)
    const counts: Record<string, number> = {}
    mockTickets.forEach((t: any) => (counts[t.status] = (counts[t.status] || 0) + 1))
    return ok({ list: arr, counts })
  }
  if ((match = path.match(/^\/admin\/tickets\/(\d+)\/claim$/)) && m === 'POST') {
    const t: any = mockTickets.find((x: any) => x.id === Number(match![1]))
    if (!t) return fail('工单不存在', 404)
    t.status = 'processing'
    t.handlerId = me?.id || 1
    t.handlerName = me?.nickname || '管理员'
    return ok({ status: 'processing', handlerName: t.handlerName })
  }
  if ((match = path.match(/^\/admin\/tickets\/(\d+)\/handle$/)) && m === 'POST') {
    const t: any = mockTickets.find((x: any) => x.id === Number(match![1]))
    if (!t) return fail('工单不存在', 404)
    t.status = body?.status || 'resolved'
    t.reply = body?.reply || ''
    t.creditAction = body?.creditAction === 'none' ? '' : body?.creditAction || ''
    t.handlerName = me?.nickname || '管理员'
    t.handledAt = new Date().toISOString()
    return ok({ status: t.status, creditAction: t.creditAction })
  }

  /* --------------------------- 等级分（rating） --------------------------- */
  // mock 只做展示：给几个用户造一条像样的曲线
  const ratingMockOf = (u: any) => {
    const base = u.rating || 0
    const history = [
      { contestId: 101, contestTitle: '周末周赛 #12', rank: 8, total: 23, oldRating: 0, newRating: 62, delta: 62, performance: 1500, div: 3, createdAt: '2026-11-08T12:00:00Z' },
      { contestId: 102, contestTitle: '周末周赛 #13', rank: 3, total: 19, oldRating: 62, newRating: 131, delta: 69, performance: 1700, div: 2, createdAt: '2026-11-22T12:00:00Z' },
      { contestId: 103, contestTitle: '月赛 2026 年 11 月', rank: 15, total: 41, oldRating: 131, newRating: 98, delta: -33, performance: 1565, div: 1, createdAt: '2026-11-30T12:00:00Z' },
      { contestId: 104, contestTitle: '周末周赛 #14', rank: 2, total: 17, oldRating: 98, newRating: base, delta: base - 98, performance: base + 80, div: 4, createdAt: '2026-12-13T12:00:00Z' }
    ]
    return {
      username: u.username,
      nickname: u.nickname,
      rating: base,
      maxRating: Math.max(base, ...history.map((h) => h.newRating)),
      rank: u.id === 1 ? 1 : 7,
      contests: history.length,
      initRating: 0,
      history
    }
  }
  if ((match = path.match(/^\/users\/([^/]+)\/rating$/))) {
    const u = users.find((x: any) => x.username === decodeURIComponent(match![1]))
    if (!u) return fail('用户不存在', 404)
    return ok(ratingMockOf(u))
  }
  if (path === '/rating' && m === 'GET') {
    const q = Number(params?.page || 1)
    const ps = Number(params?.pageSize || 50)
    const all = users
      .filter((u: any) => u.role !== 'admin')
      .map((u: any) => {
        const d = ratingMockOf(u)
        return {
          userId: u.id, username: u.username, nickname: u.nickname, avatarUrl: u.avatarUrl,
          rating: d.rating, maxRating: d.maxRating, contests: d.contests,
          solvedCount: submissions.filter((s: any) => s.userId === u.id && s.status === 'Accepted').length,
          isMe: me ? me.id === u.id : false
        }
      })
      .sort((a: any, b: any) => b.rating - a.rating)
      .map((x: any, i: number) => ({ ...x, rank: i + 1 }))
    const mine = me ? all.find((x: any) => x.isMe) : null
    return ok({
      list: all.slice((q - 1) * ps, q * ps),
      total: all.length,
      page: q,
      pageSize: ps,
      me: mine ? { rank: mine.rank, rating: mine.rating, maxRating: mine.maxRating } : undefined
    })
  }

  /* --------------------------- 个人题库 --------------------------- */
  if (path === '/me/problems' && m === 'GET') {
    if (!me) return fail('请先登录', 401)
    return ok(problems.filter((p: any) => p.ownerUserId === me.id).map((p) => ({ ...p, tags: p.tags || [] })))
  }
  if (path === '/me/problems' && m === 'POST') {
    if (!me) return fail('请先登录', 401)
    const id = Math.max(...problems.map((p) => p.id)) + 1
    const np: any = {
      id, displayId: 'P' + (1000 + id), title: body.title || '未命名题目', difficulty: Number(body.difficulty ?? 2),
      description: body.description || '', inputFormat: body.inputFormat || '', outputFormat: body.outputFormat || '',
      hint: body.hint || '', samples: body.samples || [], timeLimitMs: Number(body.timeLimitMs ?? 1000),
      memoryLimitMb: Number(body.memoryLimitMb ?? 256), judgeMode: body.judgeMode || 'normal', caseCount: 0,
      tags: [], submitCount: 0, acceptCount: 0, isPublic: body.visibility === 'public',
      visibility: body.visibility || 'private', ownerUserId: me.id, createdAt: new Date().toISOString()
    }
    problems.push(np)
    return ok(np)
  }
  if (path === '/me/problem-copy' && m === 'POST') {
    if (!me) return fail('请先登录', 401)
    const src = problems.find((p) => p.id === Number(body.problemId))
    if (!src) return fail('原题不存在', 404)
    const id = Math.max(...problems.map((p) => p.id)) + 1
    const np: any = { ...src, id, displayId: 'P' + (1000 + id), visibility: 'private', isPublic: false, ownerUserId: me.id, submitCount: 0, acceptCount: 0 }
    problems.push(np)
    return ok(np)
  }
  if ((match = path.match(/^\/me\/problems\/(\d+)$/))) {
    const p = problems.find((x) => x.id === Number(match![1])) as any
    if (!p || p.ownerUserId !== me?.id) return fail('题目不存在', 404)
    if (m === 'PUT') {
      Object.assign(p, {
        title: body.title ?? p.title, difficulty: body.difficulty ?? p.difficulty,
        description: body.description ?? p.description, inputFormat: body.inputFormat ?? p.inputFormat,
        outputFormat: body.outputFormat ?? p.outputFormat, hint: body.hint ?? p.hint,
        samples: body.samples ?? p.samples, timeLimitMs: body.timeLimitMs ?? p.timeLimitMs,
        memoryLimitMb: body.memoryLimitMb ?? p.memoryLimitMb, judgeMode: body.judgeMode ?? p.judgeMode,
        visibility: body.visibility ?? p.visibility
      })
      return ok(p)
    }
    if (m === 'DELETE') return ok(true)
  }
  if (/^\/me\/problems\/\d+\/(testdata|checker|rejudge)/.test(path)) {
    if (/rejudge$/.test(path)) return ok({ queued: 1 })
    if (/checker$/.test(path)) return ok({ ok: true })
    return ok([])
  }

  /* --------------------------- discussions ------------------------ */
  if (path === '/discussions' && m === 'GET') {
    let list = discussions.slice()
    list = list.filter((d: any) => d.status !== 'pending' || (d.authorId === me?.id))
    if (q.type) list = list.filter((d) => d.type === q.type)
    if (q.problemId) list = list.filter((d) => d.problemId === Number(q.problemId))
    if (q.keyword) {
      const kw = String(q.keyword).toLowerCase()
      list = list.filter((d) => d.title.toLowerCase().includes(kw) || d.content.toLowerCase().includes(kw))
    }
    list.sort((a, b) =>
      q.sort === 'hot' ? b.likeCount - a.likeCount : Number(b.isPinned ? 1 : 0) - Number(a.isPinned ? 1 : 0) || +new Date(b.createdAt) - +new Date(a.createdAt)
    )
    return ok(paged(list.map((d) => ({ ...d, content: undefined, comments: undefined })), q.page, q.pageSize ?? 10))
  }

  if (path === '/discussions' && m === 'POST') {
    if (!me) return fail('请先登录', 401)
    const problem = body.problemId ? problems.find((p) => p.id === Number(body.problemId)) : null
    const post = {
      id: nextId(),
      problemId: problem?.id ?? null,
      problemDisplayId: problem?.displayId ?? null,
      type: body.type || 'discussion',
      status: body.type === 'solution' ? 'pending' : 'approved',
      title: body.title,
      content: body.content,
      authorId: me.id,
      authorName: me.nickname,
      likeCount: 0,
      commentCount: 0,
      viewCount: 0,
      createdAt: new Date().toISOString()
    }
    discussions.unshift(post as any)
    return ok(post)
  }

  if ((match = path.match(/^\/discussions\/(\d+)$/)) && m === 'DELETE') {
    if (!me) return fail('请先登录', 401)
    const idx = discussions.findIndex((d) => d.id === Number(match![1]))
    if (idx < 0) return fail('内容不存在', 404)
    const post = discussions[idx]
    if (post.authorId !== me.id && me.role !== 'admin') return fail('只能删除自己发布的内容', 403)
    discussions.splice(idx, 1)
    return ok({ id: Number(match![1]) })
  }

  if ((match = path.match(/^\/discussions\/(\d+)\/like$/)) && m === 'POST') {
    const post = discussions.find((d) => d.id === Number(match![1]))
    if (!post) return fail('帖子不存在', 404)
    post.liked = !post.liked
    post.likeCount += post.liked ? 1 : -1
    return ok({ liked: post.liked, likeCount: post.likeCount })
  }

  if ((match = path.match(/^\/discussions\/(\d+)\/view$/)) && m === 'POST') {
    const post = discussions.find((d) => d.id === Number(match![1]))
    if (post) post.viewCount++
    return ok(true)
  }

  if ((match = path.match(/^\/discussions\/(\d+)\/comments$/)) && m === 'POST') {
    if (!me) return fail('请先登录', 401)
    const post = discussions.find((d) => d.id === Number(match![1]))
    if (!post) return fail('帖子不存在', 404)
    const comment = {
      id: nextId(),
      discussionId: post.id,
      authorId: me.id,
      authorName: me.nickname,
      content: body.content,
      likeCount: 0,
      parentId: body.parentId ?? null,
      createdAt: new Date().toISOString()
    }
    comments.push(comment as any)
    post.commentCount++
    return ok(comment)
  }

  if ((match = path.match(/^\/comments\/(\d+)\/like$/)) && m === 'POST') {
    const c = comments.find((x) => x.id === Number(match![1]))
    if (!c) return fail('评论不存在', 404)
    c.liked = !c.liked
    c.likeCount += c.liked ? 1 : -1
    return ok({ liked: c.liked, likeCount: c.likeCount })
  }

  if ((match = path.match(/^\/discussions\/(\d+)$/)) && m === 'GET') {
    const post = discussions.find((d) => d.id === Number(match![1]))
    if (!post) return fail('帖子不存在', 404)
    const list = comments.filter((c) => c.discussionId === post.id)
    return ok({ ...post, comments: list })
  }

  /* ----------------------------- contests ------------------------- */
  if (path === '/contests' && m === 'GET') {
    return ok(
      contests.map((c) => ({
        ...c,
        status: contestStatus(c),
        registered: me ? c.participantIds.includes(me.id) : false
      }))
    )
  }

  if ((match = path.match(/^\/contests\/(\d+)\/scoreboard$/)) && m === 'GET') {
    const contest = contests.find((c) => c.id === Number(match![1]))
    if (!contest) return fail('比赛不存在', 404)
    return ok(buildScoreboard({ ...contest, status: contestStatus(contest) } as any, me?.id))
  }

  if ((match = path.match(/^\/contests\/(\d+)\/register$/)) && m === 'POST') {
    if (!me) return fail('请先登录', 401)
    const contest = contests.find((c) => c.id === Number(match![1]))
    if (!contest) return fail('比赛不存在', 404)
    if (!contest.participantIds.includes(me.id)) {
      contest.participantIds.push(me.id)
      contest.participantCount++
    }
    return ok({ registered: true })
  }

  if ((match = path.match(/^\/contests\/(\d+)\/problems$/)) && m === 'GET') {
    const contest = contests.find((c) => c.id === Number(match![1]))
    if (!contest) return fail('比赛不存在', 404)
    const status = contestStatus(contest)
    if (status === 'upcoming' && me?.role !== 'admin') return ok([])
    const cps = contestProblems[contest.id] || []
    return ok(
      cps.map((cp) => {
        const p = problems.find((x) => x.id === cp.problemId)!
        return {
          problemId: p.id,
          displayId: p.displayId,
          alias: cp.alias,
          title: p.title,
          score: cp.score,
          acceptedCount: Math.floor(pseudo(contest.id, p.id, 42) / 6)
        }
      })
    )
  }

  if ((match = path.match(/^\/contests\/(\d+)$/)) && m === 'GET') {
    const contest = contests.find((c) => c.id === Number(match![1]))
    if (!contest) return fail('比赛不存在', 404)
    const cps = (contestProblems[contest.id] || []).map((cp) => {
      const p = problems.find((x) => x.id === cp.problemId)!
      return {
        problemId: p.id,
        displayId: p.displayId,
        alias: cp.alias,
        title: p.title,
        score: cp.score,
        acceptedCount: Math.floor(pseudo(contest.id, p.id, 42) / 6)
      }
    })
    return ok({
      ...contest,
      status: contestStatus(contest),
      registered: me ? contest.participantIds.includes(me.id) : false,
      problems: contestStatus(contest) === 'upcoming' ? [] : cps
    })
  }

  /* ------------------------------ stats --------------------------- */
  if (path === '/stats/overview' && m === 'GET') {
    const today = submissions.filter((s) => Date.now() - new Date(s.createdAt).getTime() < 86400000)
    return ok({
      problemCount: problems.length,
      userCount: users.length,
      submissionCount: problems.reduce((s, p) => s + p.submitCount, 0),
      todaySubmissionCount: today.length,
      acceptRate:
        problems.reduce((s, p) => s + p.acceptCount, 0) / Math.max(1, problems.reduce((s, p) => s + p.submitCount, 0)),
      recentAc: submissions
        .filter((s) => s.verdict === 'AC')
        .slice(0, 8)
        .map((s) => {
          const p = problems.find((x) => x.id === s.problemId)!
          const u = users.find((x) => x.id === s.userId)!
          return {
            id: s.id,
            username: u.nickname,
            problemDisplayId: p.displayId,
            problemTitle: p.title,
            time: s.createdAt
          }
        })
    })
  }

  if (path === '/stats/rank' && m === 'GET') {
    return ok(
      users
        .slice()
        .sort((a, b) => b.solvedCount - a.solvedCount)
        .slice(0, 20)
        .map((u) => ({ id: u.id, username: u.username, nickname: u.nickname, solvedCount: u.solvedCount, rating: u.rating }))
    )
  }

  /* ------------------------------ admin --------------------------- */
  /* ------------------- 通知 / 全站搜索 / 图片上传 ------------------- */
  if (path === '/search' && m === 'GET') {
    const q = String(params.q || '').trim().toLowerCase()
    if (!q) return ok({ problems: [], discussions: [], users: [] })
    return ok({
      problems: problems
        .filter((p: any) => `${p.displayId} ${p.title}`.toLowerCase().includes(q))
        .slice(0, 8)
        .map((p: any) => ({ id: p.id, displayId: p.displayId, title: p.title, difficulty: p.difficulty })),
      discussions: discussions
        .filter((d: any) => `${d.title} ${d.content || ''}`.toLowerCase().includes(q))
        .slice(0, 8)
        .map((d: any) => ({ id: d.id, title: d.title, authorName: d.authorName, commentCount: d.commentCount || 0 })),
      users: users
        .filter((u: any) => `${u.username} ${u.nickname || ''}`.toLowerCase().includes(q))
        .slice(0, 8)
        .map((u: any) => ({ id: u.id, username: u.username, nickname: u.nickname, avatarUrl: u.avatarUrl || '' }))
    })
  }

  if (path === '/notifications' && m === 'GET') {
    const all = mockNotifications
    const page = Number(params.page || 1)
    const size = Number(params.pageSize || 20)
    return ok({
      list: all.slice((page - 1) * size, page * size),
      total: all.length,
      page,
      pageSize: size,
      unread: all.filter((n) => !n.isRead).length
    })
  }

  if (path === '/notifications/unread' && m === 'GET') {
    return ok({ unread: mockNotifications.filter((n) => !n.isRead).length })
  }

  if (path === '/notifications/read' && m === 'POST') {
    if (body.all) mockNotifications.forEach((n) => (n.isRead = true))
    else (body.ids || []).forEach((id: number) => {
      const n = mockNotifications.find((x) => x.id === id)
      if (n) n.isRead = true
    })
    return ok(true)
  }

  if (path === '/uploads/image' && m === 'POST') {
    return ok({ url: '/mock-upload.png' })
  }

  if (path.startsWith('/admin/')) {
    if (!me) return fail('未登录', 401)
    if (me.role !== 'admin') return fail('需要管理员权限', 403)

    if (path === '/admin/training' && m === 'GET') {
      return ok(mockTrainings.map((t) => mockTrainingOut(t, null)))
    }

    if (path === '/admin/training' && m === 'POST') {
      const slug = String(body.slug || '').trim()
      if (!/^[a-z0-9_-]{2,40}$/.test(slug)) return fail('标识只能用小写字母、数字、- 或 _，2-40 位', 400)
      if (mockTrainings.some((t) => t.slug === slug)) return fail('这个标识已经被占用了', 400)
      const t = {
        id: ++mockTrainingId,
        slug,
        title: body.title || '未命名题单',
        intro: body.intro || '',
        accent: body.accent || '#0f8a58',
        sort: Number(body.sort) || 0,
        isPublic: body.isPublic !== false,
        items: []
      }
      mockTrainings.push(t)
      return ok(mockTrainingOut(t, null))
    }

    if ((match = path.match(/^\/admin\/training\/(\d+)\/items$/)) && m === 'PUT') {
      const t = mockTrainings.find((x) => x.id === Number(match![1]))
      if (!t) return fail('题单不存在', 404)
      const seen = new Set<number>()
      t.items = (body.items || [])
        .map((x: any) => ({ problemId: Number(x.problemId), note: x.note || '' }))
        .filter((x: any) => x.problemId && problems.some((p) => p.id === x.problemId) && !seen.has(x.problemId) && seen.add(x.problemId))
      return ok({ total: t.items.length })
    }

    if ((match = path.match(/^\/admin\/training\/(\d+)$/)) && m === 'PUT') {
      const t = mockTrainings.find((x) => x.id === Number(match![1]))
      if (!t) return fail('题单不存在', 404)
      if (body.slug && body.slug !== t.slug) {
        if (!/^[a-z0-9_-]{2,40}$/.test(body.slug)) return fail('标识只能用小写字母、数字、- 或 _，2-40 位', 400)
        if (mockTrainings.some((x) => x.slug === body.slug)) return fail('这个标识已经被占用了', 400)
        t.slug = body.slug
      }
      if (body.title) t.title = body.title
      if (body.intro !== undefined) t.intro = body.intro
      if (body.accent) t.accent = body.accent
      if (body.sort !== undefined) t.sort = Number(body.sort) || 0
      if (body.isPublic !== undefined) t.isPublic = !!body.isPublic
      return ok(mockTrainingOut(t, null))
    }

    if ((match = path.match(/^\/admin\/training\/(\d+)$/)) && m === 'DELETE') {
      const i = mockTrainings.findIndex((x) => x.id === Number(match![1]))
      if (i >= 0) mockTrainings.splice(i, 1)
      return ok(true)
    }

    if (path === '/admin/problems/import' && m === 'POST') {
      return fail('演示模式（mock）下不支持导入 zip，请连真实后端', 400)
    }

    if (path === '/admin/problems' && m === 'GET') {
      let list = problems.slice()
      if (q.keyword) list = list.filter((p) => p.title.includes(q.keyword))
      return ok(paged(list, q.page, q.pageSize ?? 20))
    }

    if (path === '/admin/problems' && m === 'POST') {
      const id = Math.max(...problems.map((p) => p.id)) + 1
      const item = {
        id,
        displayId: `P${1000 + id}`,
        title: body.title || '未命名题目',
        difficulty: Number(body.difficulty) || 1,
        description: body.description || '',
        inputFormat: body.inputFormat || '',
        outputFormat: body.outputFormat || '',
        hint: body.hint || '',
        samples: body.samples || [],
        timeLimitMs: Number(body.timeLimitMs) || 1000,
        memoryLimitMb: Number(body.memoryLimitMb) || 256,
        judgeMode: body.judgeMode || 'normal',
        caseCount: 0,
        tags: [],
        submitCount: 0,
        acceptCount: 0,
        isPublic: body.isPublic ?? true,
        createdAt: new Date().toISOString()
      }
      problems.unshift(item as any)
      return ok(item)
    }

    if ((match = path.match(/^\/admin\/problems\/(\d+)\/testdata$/)) && m === 'GET') {
      const p = problems.find((x) => x.id === Number(match![1]))
      if (!p) return fail('题目不存在', 404)
      const count = p.caseCount || 0
      return ok(
        count
          ? [
              {
                version: 1,
                caseCount: count,
                checkerLang: p.judgeMode === 'spj' ? 'cpp17' : undefined,
                checksum: 'sha256:9f2c...a71d',
                createdAt: p.createdAt,
                cases: Array.from({ length: Math.min(count, 8) }, (_, i) => ({
                  name: `${i + 1}.in / ${i + 1}.out`,
                  sizeKb: 3 + ((i * 17) % 240)
                }))
              }
            ]
          : []
      )
    }

    if ((match = path.match(/^\/admin\/problems\/(\d+)\/testdata\/(\d+)$/)) && m === 'GET') {
      const p = problems.find((x) => x.id === Number(match![1]))
      if (!p) return fail('题目不存在', 404)
      const count = p.caseCount || 0
      return ok({
        version: Number(match![2]),
        caseCount: count,
        cases: Array.from({ length: count }, (_, i) => ({
          idx: i + 1,
          name: `${i + 1}.in / ${i + 1}.out`,
          input: `${i + 1} ${i * 2 + 3}\n`,
          output: `${(i + 1) + (i * 2 + 3)}\n`,
          inputBytes: 8,
          outputBytes: 4,
          inputLines: 1,
          outputLines: 1,
          truncated: false
        }))
      })
    }

    if ((match = path.match(/^\/admin\/problems\/(\d+)\/testdata$/)) && m === 'POST') {
      const p = problems.find((x) => x.id === Number(match![1]))
      if (!p) return fail('题目不存在', 404)
      if (typeof FormData !== 'undefined' && body instanceof FormData) {
        return ok({ version: 2, caseCount: p.caseCount })
      }
      p.caseCount = Number(body.caseCount) || (Array.isArray(body.cases) ? body.cases.length : 10)
      return ok({ version: 2, caseCount: p.caseCount })
    }

    if ((match = path.match(/^\/admin\/problems\/(\d+)\/rejudge$/)) && m === 'POST') {
      return ok({ queued: submissions.filter((s) => s.problemId === Number(match![1])).length })
    }

    if ((match = path.match(/^\/admin\/problems\/(\d+)$/)) && m === 'PUT') {
      const p = problems.find((x) => x.id === Number(match![1]))
      if (!p) return fail('题目不存在', 404)
      Object.assign(p, {
        title: body.title ?? p.title,
        difficulty: body.difficulty ?? p.difficulty,
        description: body.description ?? p.description,
        inputFormat: body.inputFormat ?? p.inputFormat,
        outputFormat: body.outputFormat ?? p.outputFormat,
        hint: body.hint ?? p.hint,
        timeLimitMs: body.timeLimitMs ?? p.timeLimitMs,
        memoryLimitMb: body.memoryLimitMb ?? p.memoryLimitMb,
        judgeMode: body.judgeMode ?? p.judgeMode,
        isPublic: body.isPublic ?? p.isPublic
      })
      if (body.tagIds) p.tags = tags.filter((t) => body.tagIds.includes(t.id))
      return ok(p)
    }

    if ((match = path.match(/^\/admin\/problems\/(\d+)$/)) && m === 'DELETE') {
      const p = problems.find((x) => x.id === Number(match![1]))
      if (p) p.isPublic = false
      return ok(true)
    }

    if (path === '/admin/tags' && m === 'GET') return ok(tags)
    if (path === '/admin/tags' && m === 'POST') {
      const item = { id: nextId(), name: body.name, category: body.category || 'algorithm' }
      tags.push(item as any)
      return ok(item)
    }
    if ((match = path.match(/^\/admin\/tags\/(\d+)$/)) && m === 'PUT') {
      const t = tags.find((x) => x.id === Number(match![1]))
      if (!t) return fail('标签不存在', 404)
      t.name = body.name ?? t.name
      t.category = body.category ?? t.category
      return ok(t)
    }
    if ((match = path.match(/^\/admin\/tags\/(\d+)$/)) && m === 'DELETE') {
      const idx = tags.findIndex((x) => x.id === Number(match![1]))
      if (idx >= 0) tags.splice(idx, 1)
      return ok(true)
    }

    // 代码查重（演示模式：不真算，返回一条示例对）
    if ((match = path.match(/^\/admin\/problems\/(\d+)\/plagiarism$/)) && m === 'POST') {
      const prob = problems.find((p) => p.id === Number(match![1]))
      if (!prob) return fail('题目不存在', 404)
      const subs = submissions.filter((s) => s.problemId === prob.id && s.verdict !== 'CE')
      const pair = subs.find((a) => subs.some((b) => b.id > a.id && b.userId !== a.userId))
      const pairs = pair ? 1 : 0
      plagiarismPairs.splice(0, plagiarismPairs.length, ...(pair ? [{
        id: 1,
        problemId: prob.id,
        problemDisplayId: prob.displayId,
        problemTitle: prob.title,
        subA: pair.id,
        subB: (subs.find((b) => b.id > pair.id && b.userId !== pair.userId) || pair).id,
        userA: users.find((u) => u.id === pair.userId)?.username || '',
        nickA: users.find((u) => u.id === pair.userId)?.nickname || '',
        userB: users.find((u) => u.id === (subs.find((b) => b.id > pair.id && b.userId !== pair.userId) || pair).userId)?.username || '',
        nickB: users.find((u) => u.id === (subs.find((b) => b.id > pair.id && b.userId !== pair.userId) || pair).userId)?.nickname || '',
        similarity: 0.93,
        kind: 'renamed' as const,
        shared: 40,
        createdAt: new Date().toISOString()
      }] : []))
      return ok({
        runId: 1,
        problemId: prob.id,
        displayId: prob.displayId,
        title: prob.title,
        scanned: subs.length,
        pairs,
        threshold: Number(body.threshold) || 0.75,
        days: Number(body.days) || 30,
        comparedPairs: (subs.length * (subs.length - 1)) / 2
      })
    }
    if (path === '/admin/plagiarism' && m === 'GET') {
      const pid = q.problemId ? Number(q.problemId) : 0
      const list = plagiarismPairs.filter((x) => !pid || x.problemId === pid)
      return ok({ list, total: list.length })
    }
    if ((match = path.match(/^\/admin\/plagiarism\/(\d+)$/)) && m === 'GET') {
      const p = plagiarismPairs.find((x) => x.id === Number(match![1]))
      if (!p) return fail('记录不存在', 404)
      const sa = submissions.find((s) => s.id === p.subA)
      const sb = submissions.find((s) => s.id === p.subB)
      const side = (s: any, name: string, nick: string) => ({
        id: s?.id ?? 0,
        username: name,
        nickname: nick,
        codeLength: s?.codeLength ?? 0,
        sourceCode: s?.sourceCode ?? '// 演示数据',
        verdict: s?.verdict ?? 'WA',
        score: s?.score ?? 0,
        createdAt: s?.createdAt ?? new Date().toISOString(),
        problemDisplayId: p.problemDisplayId,
        problemTitle: p.problemTitle
      })
      return ok({
        id: p.id,
        problemId: p.problemId,
        similarity: p.similarity,
        kind: p.kind,
        shared: p.shared,
        createdAt: p.createdAt,
        a: side(sa, p.userA, p.nickA),
        b: side(sb, p.userB, p.nickB),
        sharedCodes: ['int main(){cin>>a>>b;cout<<a+b;}']
      })
    }
    if ((match = path.match(/^\/admin\/plagiarism\/(\d+)$/)) && m === 'DELETE') {
      const idx = plagiarismPairs.findIndex((x) => x.id === Number(match![1]))
      if (idx >= 0) plagiarismPairs.splice(idx, 1)
      return ok(true)
    }

    if (path === '/admin/users' && m === 'GET') {
      let list = users.map(publicUser)
      if (q.keyword) list = list.filter((u) => u.username.includes(q.keyword) || u.nickname.includes(q.keyword))
      return ok(paged(list, q.page, q.pageSize ?? 20))
    }
    if ((match = path.match(/^\/admin\/users\/(\d+)\/ban$/)) && m === 'PUT') {
      const u = users.find((x) => x.id === Number(match![1]))
      if (u) u.isBanned = !!body.banned
      return ok(true)
    }
    if ((match = path.match(/^\/admin\/users\/(\d+)\/role$/)) && m === 'PUT') {
      const u = users.find((x) => x.id === Number(match![1]))
      if (u) u.role = body.role
      return ok(true)
    }

    if (path === '/admin/solutions' && m === 'GET') {
      const st = String(q.status || 'pending')
      let list = discussions.filter((d) => d.type === 'solution') as any[]
      if (st !== 'all') list = list.filter((d) => (d.status || 'approved') === st)
      if (q.keyword) {
        const kw = String(q.keyword).toLowerCase()
        list = list.filter((d) => d.title.toLowerCase().includes(kw) || d.content.toLowerCase().includes(kw))
      }
      return ok(paged(list, q.page, q.pageSize ?? 20))
    }

    if ((match = path.match(/^\/admin\/solutions\/(\d+)\/review$/)) && m === 'POST') {
      const d = discussions.find((x) => x.id === Number(match![1])) as any
      if (!d) return fail('题解不存在', 404)
      d.status = body.action === 'approve' ? 'approved' : 'rejected'
      d.reviewNote = body.note || ''
      return ok({ id: d.id, status: d.status })
    }

    if (path === '/admin/contests' && m === 'GET') {
      return ok(contests.map((c) => ({ ...c, status: contestStatus(c) })))
    }

    if (path === '/admin/contests' && m === 'POST') {
      const id = Math.max(...contests.map((c) => c.id)) + 1
      const item = {
        id,
        title: body.title || '未命名比赛',
        description: body.description || '',
        rule: body.rule || 'ACM',
        startTime: body.startTime || new Date().toISOString(),
        endTime: body.endTime || new Date(Date.now() + 7200000).toISOString(),
        freezeMinutes: Number(body.freezeMinutes) || 30,
        status: 'upcoming',
        participantCount: 0,
        registered: false,
        participantIds: [] as number[]
      }
      contests.push(item as any)
      contestProblems[id] = []
      return ok(item)
    }

    if ((match = path.match(/^\/admin\/contests\/(\d+)$/)) && m === 'PUT') {
      const c = contests.find((x) => x.id === Number(match![1]))
      if (!c) return fail('比赛不存在', 404)
      Object.assign(c, {
        title: body.title ?? c.title,
        description: body.description ?? c.description,
        rule: body.rule ?? c.rule,
        startTime: body.startTime ?? c.startTime,
        endTime: body.endTime ?? c.endTime,
        freezeMinutes: body.freezeMinutes ?? c.freezeMinutes
      })
      return ok(c)
    }

    if ((match = path.match(/^\/admin\/contests\/(\d+)$/)) && m === 'DELETE') {
      const idx = contests.findIndex((x) => x.id === Number(match![1]))
      if (idx >= 0) contests.splice(idx, 1)
      return ok(true)
    }
    if ((match = path.match(/^\/admin\/judge\/health$/)) && m === 'GET') return ok(judgeState)
    if ((match = path.match(/^\/admin\/judge\/selfcheck$/)) && m === 'POST')
      return ok({
        mode: judgeState.mode,
        ok: judgeState.mode !== 'mock',
        spentMs: 412,
        at: new Date().toISOString(),
        steps:
          judgeState.mode === 'mock'
            ? [
                { name: '判题模式', status: 'info', detail: 'mock（演示模式）' },
                { name: '编译与运行', status: 'skip', detail: '演示模式不真的编译，切 native 才有真实自检结果' }
              ]
            : [
                { name: '判题模式', status: 'info', detail: 'native（演示数据）' },
                { name: '找到编译器', status: 'ok', detail: '/usr/bin/g++' },
                { name: '编译器能运行', status: 'ok', detail: 'g++ (Ubuntu 11.4.0) 11.4.0' },
                { name: '编译 A+B', status: 'ok', detail: '编译通过' },
                { name: '运行程序', status: 'ok', detail: '退出码 0，用时 25 ms' },
                { name: '输出比对', status: 'ok', detail: '输入 1 2 → 3，正确' }
              ]
      })
    if ((match = path.match(/^\/admin\/submissions\/(\d+)\/rejudge$/)) && m === 'POST') return ok(true)
    if ((match = path.match(/^\/admin\/users\/(\d+)\/reset-code$/)) && m === 'POST') {
      const u = users.find((x: any) => x.id === Number(match![1]))
      if (!u) return fail('用户不存在', 404)
      mockResetCode = 'mockcode'
      return ok({ username: u.username, code: 'mockcode', minutes: 30, expiresAt: new Date(Date.now() + 1800000).toISOString() })
    }
  }

  return fail(`Mock 未实现该接口：${m} ${path}`, 404)
}

function contestStatus(c: { startTime: string; endTime: string }): 'upcoming' | 'running' | 'ended' {
  const now = Date.now()
  if (now < new Date(c.startTime).getTime()) return 'upcoming'
  if (now > new Date(c.endTime).getTime()) return 'ended'
  return 'running'
}

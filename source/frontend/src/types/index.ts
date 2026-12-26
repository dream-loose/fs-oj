export type Role = 'user' | 'admin'

export type Verdict =
  | 'AC'
  | 'WA'
  | 'TLE'
  | 'MLE'
  | 'RE'
  | 'CE'
  | 'OLE'
  | 'PE'
  | 'SE'
  | 'HIDDEN'
  | 'PENDING'
  | 'JUDGING'

export type SubmissionStatus = 'pending' | 'judging' | 'finished'

export interface User {
  id: number
  username: string
  nickname: string
  email?: string
  avatarUrl?: string
  bio?: string
  role: Role
  solvedCount: number
  submitCount: number
  acceptCount: number
  rating?: number
  /** 历史最高等级分 */
  maxRating?: number
  isBanned?: boolean
  /** 超级账号：只有一个，能设置/取消管理员 */
  isSuper?: boolean
  /** 棕名：学术不端被核实，名字后挂「作弊者」牌子 */
  cheatMark?: boolean
  /** 后台用户列表里附带的咕值总分 */
  creditTotal?: number
  createdAt: string
}

export interface Tag {
  id: number
  name: string
  category: 'algorithm' | 'source' | 'other'
  color?: string
}

export interface Sample {
  input: string
  output: string
  explanation?: string
}

export interface Problem {
  id: number
  displayId: string
  title: string
  difficulty: number
  background?: string
  description: string
  inputFormat: string
  outputFormat: string
  hint?: string
  samples: Sample[]
  timeLimitMs: number
  memoryLimitMb: number
  judgeMode: 'normal' | 'spj'
  caseCount: number
  tags: Tag[]
  submitCount: number
  acceptCount: number
  isPublic: boolean
  visibility?: 'public' | 'private' | 'contest'
  ownerUserId?: number
  ownerUserName?: string
  ownerTeamId?: number
  ownerTeamName?: string
  myStatus?: 'none' | 'attempted' | 'solved'
  myFavorite?: boolean
  inContest?: boolean
  createdAt: string
}

export interface Announcement {
  id: number
  title: string
  content: string
  level: 'info' | 'tip' | 'warn'
  isPinned: boolean
  isVisible: boolean
  authorId: number
  author: string
  createdAt: string
  updatedAt: string
}

export interface CaseResult {
  index: number
  verdict: Verdict
  timeMs: number
  memoryKb: number
  score: number
  message?: string
  /** 第一处差异的中文说明，如「第 2 行第 5 列：读到 5，期望 4」 */
  diffHint?: string
}

/** 单个测试点的输入 / 你的输出 / 标准答案 */
export interface CaseDetail {
  index: number
  verdict: Verdict
  timeMs: number
  memoryKb: number
  score: number
  message: string
  diffHint: string
  input: string
  userOutput: string
  expected: string
  hasUserOutput: boolean
  truncated: boolean
  /** 该点未通过时后端会隐藏标准答案 */
  answerHidden?: boolean
  problemTitle: string
  problemDisplayId: string
}

export interface Submission {
  id: number
  userId: number
  username: string
  nickname: string
  authorRole?: string
  authorCheat?: boolean
  problemId: number
  problemDisplayId: string
  problemTitle: string
  contestId?: number | null
  language: string
  status: SubmissionStatus
  verdict: Verdict
  score: number
  timeUsedMs: number
  memoryUsedKb: number
  codeLength: number
  sourceCode?: string
  compileMessage?: string
  cases: CaseResult[]
  totalCases: number
  queueAhead?: number
  createdAt: string
  judgedAt?: string
}

export interface Discussion {
  id: number
  problemId?: number | null
  problemDisplayId?: string | null
  type: 'discussion' | 'solution'
  status?: 'pending' | 'approved' | 'rejected'
  reviewNote?: string
  title: string
  content: string
  authorId: number
  authorName: string
  authorAvatar?: string
  authorRole?: string
  authorCheat?: boolean
  likeCount: number
  commentCount: number
  viewCount: number
  liked?: boolean
  isPinned?: boolean
  isLocked?: boolean
  createdAt: string
  comments?: Comment[]
}

export interface Comment {
  id: number
  discussionId: number
  authorId: number
  authorName: string
  authorAvatar?: string
  content: string
  likeCount: number
  liked?: boolean
  createdAt: string
  parentId?: number | null
  children?: Comment[]
}

export interface Contest {
  id: number
  title: string
  description: string
  rule: 'ACM' | 'OI'
  startTime: string
  endTime: string
  freezeMinutes: number
  status: 'upcoming' | 'running' | 'ended'
  ownerTeamId?: number
  ownerTeamName?: string
  problemCount?: number
  participantCount: number
  registered?: boolean
  problems?: ContestProblem[]
  /** 是否计入 rating（只有这类比赛结束后才结算等级分） */
  rated?: boolean
  ratedAt?: string
  /** 难度分级 1..4，Div.1 最难；影响 rating 涨跌幅大小 */
  div?: number
  /** 主办团队（团队赛通过审核转成公开赛时带上） */
  hostTeam?: string
  /** 团队赛的最新审核工单状态 */
  reqStatus?: 'pending' | 'approved' | 'rejected' | '' 
}

export interface ContestProblem {
  problemId: number
  displayId: string
  alias: string
  title: string
  score: number
  acceptedCount: number
}

export interface ScoreboardCell {
  alias: string
  verdict: 'AC' | 'FAIL' | 'FROZEN' | 'NONE'
  attempts: number
  score: number
  timeMinutes: number
}

export interface ScoreboardRow {
  rank: number
  userId: number
  username: string
  nickname: string
  role?: string
  cheatMark?: boolean
  solved: number
  penalty: number
  score: number
  cells: ScoreboardCell[]
}

export interface Scoreboard {
  rule: 'ACM' | 'OI'
  frozen: boolean
  freezeAt: string | null
  rows: ScoreboardRow[]
  total: number
}

export interface Paged<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}

export interface TestdataVersion {
  version: number
  caseCount: number
  checkerLang?: string
  checksum: string
  createdAt: string
  cases: { name: string; sizeKb: number }[]
}

export interface TestdataCaseDetail {
  idx: number
  name: string
  input: string
  output: string
  inputBytes: number
  outputBytes: number
  inputLines: number
  outputLines: number
  truncated: boolean
}

export interface TestdataVersionDetail {
  version: number
  caseCount: number
  cases: TestdataCaseDetail[]
}

export interface NotificationItem {
  id: number
  type: 'comment' | 'reply' | 'like' | 'solution' | 'credit' | 'rating' | 'system'
  title: string
  content: string
  link: string
  isRead: boolean
  createdAt: string
  actorId?: number | null
  actorName: string
  actorAvatar: string
}

export interface SearchResult {
  q: string
  problems: { id: number; displayId: string; title: string; difficulty: number }[]
  discussions: { id: number; title: string; type: string; authorName: string; createdAt: string }[]
  users: { id: number; username: string; nickname: string; avatarUrl: string; solvedCount: number }[]
}

export interface SelfCheckStep {
  name: string
  status: 'ok' | 'fail' | 'skip' | 'info'
  detail: string
}

export interface SelfCheckResult {
  mode: 'mock' | 'native' | 'gojudge'
  ok: boolean
  steps: SelfCheckStep[]
  spentMs: number
  at: string
}

export interface JudgeHealth {
  online: boolean
  mode: 'mock' | 'native' | 'gojudge'
  version: string
  workers: number
  running: number
  queueLength: number
  uptime: string
  cpuUsage: number
  memoryUsage: number
}

export interface StatsOverview {
  problemCount: number
  userCount: number
  submissionCount: number
  todaySubmissionCount: number
  acceptRate: number
  recentAc: { id: number; username: string; problemDisplayId: string; problemTitle: string; time: string }[]
}

/** 训练题单（数据库实体，后台可维护） */
export interface TrainingList {
  id: number
  slug: string
  title: string
  intro: string
  accent: string
  sort: number
  isPublic: boolean
  total: number
  solved: number
  /** >0 表示团队题单 */
  ownerTeamId?: number
  teamName?: string
  /** public 公开（含团队主动公开）/ team 仅团队可见 / hidden 后台隐藏 */
  visibility?: 'public' | 'team' | 'hidden'
}

export interface TrainingItem {
  id: number
  problemId: number
  displayId: string
  title: string
  difficulty: number
  submitCount: number
  acceptCount: number
  note: string
  myStatus: 'none' | 'attempted' | 'solved'
}

export interface TrainingDetail {
  list: TrainingList
  items: TrainingItem[]
}

/** 团队 */
export interface Team {
  id: number
  name: string
  intro: string
  ownerId: number
  ownerName: string
  inviteCode?: string
  isPublic: boolean
  memberCount: number
  assignmentCount: number
  myRole: 'owner' | 'admin' | 'member' | ''
  createdAt: string
}

export interface TeamMember {
  userId: number
  username: string
  nickname: string
  avatarUrl: string
  role: 'owner' | 'admin' | 'member'
  solvedCount: number
  submitCount: number
  joinedAt: string
}

export interface TeamAssignment {
  id: number
  teamId: number
  trainingListId: number
  trainingSlug: string
  title: string
  problemCount: number
  dueAt: string
  createdAt: string
  finished: number
}

export interface TeamDetail {
  team: Team
  members: TeamMember[]
  assignments: TeamAssignment[]
}

export interface TeamAssignmentDetail {
  id: number
  teamId: number
  title: string
  dueAt: string
  createdAt: string
  trainingListId: number
  problems: { idx: number; problemId: number; displayId: string; title: string; difficulty: number; note: string }[]
  rows: {
    userId: number
    username: string
    nickname: string
    avatarUrl: string
    role: string
    solved: number
    cells: { status: 'solved' | 'attempted' | 'none' }[]
  }[]
}

export interface MyTeamAssignment {
  id: number
  teamId: number
  teamName: string
  title: string
  dueAt: string
  trainingListId: number
  trainingSlug: string
  total: number
  solved: number
  done: boolean
}

/** 提交日历的一天 */
export interface CalendarDay {
  date: string
  count: number
  ac: number
}

export interface SubmitCalendar {
  days: CalendarDay[]
  total: number
  ac: number
  max: number
  span: number
}

/** 代码查重：一对可疑提交 */
export interface PlagiarismPair {
  id: number
  problemId: number
  problemDisplayId: string
  problemTitle: string
  subA: number
  subB: number
  userA: string
  nickA: string
  userB: string
  nickB: string
  similarity: number
  kind: 'identical' | 'renamed' | 'similar'
  shared: number
  createdAt: string
}

export interface PlagiarismScanResult {
  runId: number
  problemId: number
  displayId: string
  title: string
  scanned: number
  pairs: number
  threshold: number
  days: number
  comparedPairs: number
}

export interface PlagiarismSide {
  id: number
  username: string
  nickname: string
  codeLength: number
  sourceCode: string
  verdict: string
  score: number
  createdAt: string
  problemDisplayId: string
  problemTitle: string
}

export interface PlagiarismDetail {
  id: number
  problemId: number
  similarity: number
  kind: 'identical' | 'renamed' | 'similar'
  shared: number
  createdAt: string
  a: PlagiarismSide
  b: PlagiarismSide
  sharedCodes: string[]
}

/* ---------------- 咕值（信用分） ---------------- */

export interface CreditCategory {
  key: 'base' | 'practice' | 'community' | 'contest' | 'achievement'
  name: string
  start: number
  max: number
  note: string
}

export interface CreditPart extends CreditCategory {
  score: number
  events: number
  /** 只有「练习情况」有：近 7 天新通过题数 */
  recentAccepted?: number
}

export interface CreditSummary {
  userId: number
  username: string
  nickname: string
  avatarUrl?: string
  role: Role
  cheatMark?: boolean
  total: number
  maxTotal: number
  parts: CreditPart[]
}

export interface CreditEvent {
  id: number
  category: string
  categoryCN: string
  delta: number
  reason: string
  refType?: string
  refId?: number
  operatorId?: number
  operator?: string
  createdAt: string
}

export interface CreditDetail {
  summary: CreditSummary
  events: CreditEvent[]
  rules: CreditCategory[]
}

/* ---------------- 比赛等级分（rating） ---------------- */

export interface RatingPoint {
  contestId: number
  contestTitle: string
  rank: number
  total: number
  oldRating: number
  newRating: number
  delta: number
  performance: number
  div: number
  createdAt: string
}

export interface RatingDetail {
  username: string
  nickname: string
  rating: number
  maxRating: number
  rank: number
  contests: number
  history: RatingPoint[]
  initRating: number
}

export interface RatingEntry {
  rank: number
  userId: number
  username: string
  nickname: string
  avatarUrl?: string
  role?: string
  cheatMark?: boolean
  rating: number
  maxRating: number
  contests: number
  solvedCount: number
  isMe?: boolean
}

/* ---------------- 公开 Rated 赛审核工单 ---------------- */

export interface ContestRequest {
  id: number
  contestId: number
  teamId: number
  teamName: string
  applicantId: number
  applicantName: string
  note: string
  div: number
  problemCount: number
  status: 'pending' | 'approved' | 'rejected'
  reviewerName: string
  reviewNote: string
  createdAt: string
  reviewedAt: string

  contestTitle: string
  rule: string
  startTime: string
  endTime: string
  contestOwnerTeam: number
  contestRated: boolean
  ratedAt: string
}

/* ---------------- 通用工单（举报 / 申诉 / 建议） ---------------- */

export type TicketKind = 'report' | 'appeal' | 'suggestion'
export type TicketStatus = 'pending' | 'processing' | 'resolved' | 'rejected' | 'withdrawn'

export interface Ticket {
  id: number
  kind: TicketKind
  category: string
  title: string
  content: string
  reporterId: number
  reporterName: string
  targetType: '' | 'user' | 'problem' | 'submission' | 'contest'
  targetId: number
  targetLabel: string
  status: TicketStatus
  handlerId: number
  handlerName: string
  reply: string
  creditAction: '' | 'base50' | 'practice_zero' | 'contest_zero'
  createdAt: string
  updatedAt: string
  handledAt: string
}

/* ---------------- 训练路径（按考纲分章，逐章解锁） ---------------- */

export interface Chapter {
  id: number
  ordinal: number
  group: string
  title: string
  summary: string
  content?: string
  passPercent: number
  enabled: boolean
  total: number
  solved: number
  percent: number
  unlocked: boolean
  lockedBy?: string
  needPct?: number
}

export interface ChapterProblem {
  id: number
  problemId: number
  displayId: string
  title: string
  difficulty: number
  ordinal: number
  status: 'ac' | 'tried' | 'none' | string
}

export interface ChapterDetail {
  chapter: Chapter
  problems: ChapterProblem[]
  prev: Chapter | null
  next: Chapter | null
}
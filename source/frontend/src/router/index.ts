import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes: RouteRecordRaw[] = [
  { path: '/', name: 'home', component: () => import('@/views/HomeView.vue'), meta: { title: '首页' } },
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { title: '登录' } },
  { path: '/register', name: 'register', component: () => import('@/views/RegisterView.vue'), meta: { title: '注册' } },
  { path: '/forgot', name: 'forgot', component: () => import('@/views/ForgotView.vue'), meta: { title: '找回密码' } },

  {
    path: '/announcements/:id',
    name: 'announcement-detail',
    component: () => import('@/views/AnnouncementDetailView.vue'),
    meta: { title: '公告详情' }
  },

  { path: '/problems', name: 'problem-list', component: () => import('@/views/ProblemListView.vue'), meta: { title: '题库' } },
  {
    path: '/problems/:pid',
    name: 'problem-detail',
    component: () => import('@/views/ProblemDetailView.vue'),
    meta: { title: '题目详情' }
  },

  { path: '/submissions', name: 'submission-list', component: () => import('@/views/SubmissionListView.vue'), meta: { title: '评测记录' } },
  {
    path: '/submissions/:id',
    name: 'submission-detail',
    component: () => import('@/views/SubmissionDetailView.vue'),
    meta: { title: '提交详情' }
  },

  { path: '/learning', name: 'learning', component: () => import('@/views/LearningView.vue'), meta: { title: '学习中心' } },
  {
    path: '/learning/:id',
    name: 'learning-detail',
    component: () => import('@/views/LearningDetailView.vue'),
    meta: { title: '学习资料' }
  },

  { path: '/discuss', name: 'discuss-list', component: () => import('@/views/DiscussListView.vue'), meta: { title: '讨论区' } },
  {
    path: '/discuss/new',
    name: 'discuss-new',
    component: () => import('@/views/DiscussEditView.vue'),
    meta: { title: '发布帖子', requiresAuth: true }
  },
  { path: '/discuss/:id', name: 'discuss-detail', component: () => import('@/views/DiscussDetailView.vue'), meta: { title: '帖子详情' } },

  { path: '/contests', name: 'contest-list', component: () => import('@/views/ContestListView.vue'), meta: { title: '比赛' } },
  {
    path: '/contests/:id',
    name: 'contest-detail',
    component: () => import('@/views/ContestDetailView.vue'),
    meta: { title: '比赛详情' }
  },
  {
    path: '/contests/:id/scoreboard',
    name: 'contest-scoreboard',
    component: () => import('@/views/ContestScoreboardView.vue'),
    meta: { title: '实时榜单' }
  },

  { path: '/teams', name: 'team-list', component: () => import('@/views/TeamListView.vue'), meta: { title: '团队', requiresAuth: true } },
  { path: '/teams/:id', name: 'team-detail', component: () => import('@/views/TeamDetailView.vue'), meta: { title: '团队', requiresAuth: true } },
  // 团队私有资源的建/改，复用后台那套编辑器
  {
    path: '/teams/:teamId/problem/new',
    name: 'team-problem-new',
    component: () => import('@/views/admin/ProblemEditView.vue'),
    meta: { title: '团队出题', requiresAuth: true }
  },
  {
    path: '/teams/:teamId/problem/:id/edit',
    name: 'team-problem-edit',
    component: () => import('@/views/admin/ProblemEditView.vue'),
    meta: { title: '编辑团队题目', requiresAuth: true }
  },
  {
    path: '/teams/:teamId/problem/:id/testdata',
    name: 'team-problem-testdata',
    component: () => import('@/views/admin/TestdataView.vue'),
    meta: { title: '团队题目测试数据', requiresAuth: true }
  },
  {
    path: '/teams/:teamId/training/:id',
    name: 'team-training-edit',
    component: () => import('@/views/admin/TrainingEditView.vue'),
    meta: { title: '团队题单', requiresAuth: true }
  },
  { path: '/training', name: 'training-list', component: () => import('@/views/TrainingListView.vue'), meta: { title: '训练题单' } },
  {
    path: '/training/:slug',
    name: 'training-detail',
    component: () => import('@/views/TrainingDetailView.vue'),
    meta: { title: '训练题单' }
  },

  // 训练：按考纲分章，逐章解锁
  { path: '/train', name: 'train-path', component: () => import('@/views/TrainPathView.vue'), meta: { title: '训练' } },
  {
    path: '/train/:id',
    name: 'train-chapter',
    component: () => import('@/views/TrainChapterView.vue'),
    meta: { title: '训练' }
  },

  { path: '/u/:username', name: 'profile', component: () => import('@/views/ProfileView.vue'), meta: { title: '个人主页' } },
  { path: '/search', name: 'search', component: () => import('@/views/SearchView.vue'), meta: { title: '搜索' } },
  { path: '/notifications', name: 'notifications', component: () => import('@/views/NotificationsView.vue'), meta: { title: '通知', requiresAuth: true } },
  { path: '/notifications/:id', name: 'notification-detail', component: () => import('@/views/NotificationDetailView.vue'), meta: { title: '消息详情', requiresAuth: true } },
  { path: '/settings', name: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { title: '设置', requiresAuth: true } },

  {
    path: '/my',
    name: 'my-problems',
    component: () => import('@/views/MyProblemsView.vue'),
    meta: { title: '我的题库', requiresAuth: true }
  },
  { path: '/credit/:username', redirect: (to) => `/u/${to.params.username}` },
  { path: '/tickets', name: 'tickets', component: () => import('@/views/TicketsView.vue'), meta: { title: '我的工单', requiresAuth: true } },
  { path: '/rating', name: 'rating', component: () => import('@/views/RatingView.vue'), meta: { title: '等级分排行' } },
  { path: '/my/problem/new', name: 'my-problem-new', component: () => import('@/views/admin/ProblemEditView.vue'), meta: { title: '新建题目', requiresAuth: true } },
  { path: '/my/problem/:id/edit', name: 'my-problem-edit', component: () => import('@/views/admin/ProblemEditView.vue'), meta: { title: '编辑题目', requiresAuth: true } },
  { path: '/my/problem/:id/testdata', name: 'my-testdata', component: () => import('@/views/admin/TestdataView.vue'), meta: { title: '测试数据', requiresAuth: true } },
  {
    path: '/admin',
    component: () => import('@/views/admin/AdminLayout.vue'),
    meta: { requiresAuth: true, requiresAdmin: true },
    children: [
      { path: '', redirect: '/admin/problems' },
      { path: 'problems', name: 'admin-problems', component: () => import('@/views/admin/ProblemManageView.vue'), meta: { title: '题目管理', requiresAdmin: true } },
      { path: 'problems/new', name: 'admin-problem-new', component: () => import('@/views/admin/ProblemEditView.vue'), meta: { title: '新增题目', requiresAdmin: true } },
      { path: 'problems/:id/edit', name: 'admin-problem-edit', component: () => import('@/views/admin/ProblemEditView.vue'), meta: { title: '编辑题目', requiresAdmin: true } },
      { path: 'problems/:id/testdata', name: 'admin-testdata', component: () => import('@/views/admin/TestdataView.vue'), meta: { title: '测试数据', requiresAdmin: true } },
      { path: 'training', name: 'admin-training', component: () => import('@/views/admin/TrainingManageView.vue'), meta: { title: '题单管理', requiresAdmin: true } },
      { path: 'training/:id', name: 'admin-training-edit', component: () => import('@/views/admin/TrainingEditView.vue'), meta: { title: '编辑题单', requiresAdmin: true } },
      { path: 'chapters', name: 'admin-chapters', component: () => import('@/views/admin/ChapterManageView.vue'), meta: { title: '训练管理', requiresAdmin: true } },
      { path: 'chapters/:id', name: 'admin-chapter-edit', component: () => import('@/views/admin/ChapterEditView.vue'), meta: { title: '编辑章节', requiresAdmin: true } },
      { path: 'tags', name: 'admin-tags', component: () => import('@/views/admin/TagManageView.vue'), meta: { title: '标签管理', requiresAdmin: true } },
      { path: 'users', name: 'admin-users', component: () => import('@/views/admin/UserManageView.vue'), meta: { title: '用户管理', requiresAdmin: true } },
      { path: 'contests', name: 'admin-contests', component: () => import('@/views/admin/ContestManageView.vue'), meta: { title: '比赛管理', requiresAdmin: true } },
      { path: 'tickets', name: 'admin-tickets', component: () => import('@/views/admin/TicketManageView.vue'), meta: { title: '工单中心', requiresAdmin: true } },
      { path: 'learning', name: 'admin-learning', component: () => import('@/views/admin/LearningManageView.vue'), meta: { title: '学习中心', requiresAdmin: true } },
      { path: 'announcements', name: 'admin-announcements', component: () => import('@/views/admin/AnnouncementManageView.vue'), meta: { title: '公告管理', requiresAdmin: true } },
      { path: 'announcements/new', name: 'admin-announcement-new', component: () => import('@/views/admin/AnnouncementEditView.vue'), meta: { title: '新建公告', requiresAdmin: true } },
      { path: 'announcements/:id/edit', name: 'admin-announcement-edit', component: () => import('@/views/admin/AnnouncementEditView.vue'), meta: { title: '编辑公告', requiresAdmin: true } },
      { path: 'solutions', name: 'admin-solutions', component: () => import('@/views/admin/SolutionReviewView.vue'), meta: { title: '题解审核', requiresAdmin: true } },
      { path: 'plagiarism', name: 'admin-plagiarism', component: () => import('@/views/admin/PlagiarismView.vue'), meta: { title: '代码查重', requiresAdmin: true } },
      { path: 'judge', name: 'admin-judge', component: () => import('@/views/admin/JudgeMonitorView.vue'), meta: { title: '评测机状态', requiresAdmin: true } }
    ]
  },

  { path: '/403', name: 'forbidden', component: () => import('@/views/ForbiddenView.vue'), meta: { title: '无权限' } },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue'), meta: { title: '页面不存在' } }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 })
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.initialized) await auth.fetchMe()

  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.requiresAdmin && !auth.isAdmin) {
    return { name: 'forbidden' }
  }
  document.title = to.meta.title ? `${to.meta.title} · FS OJ` : 'FS OJ'
  return true
})

export default router

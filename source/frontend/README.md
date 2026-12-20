# Local OJ · 前端骨架

本地自用评测平台的前端部分：Vue3 + VueRouter + Pinia + TailwindCSS + Monaco Editor + MarkdownIt。

当前阶段**没有后端**，`VITE_USE_MOCK=true` 时所有请求都由 `src/mock` 内置的内存数据模拟，
因此路由、筛选、提交、判题轮询、封榜榜单等交互都可以直接点通，用来先验证页面与流程。

## 启动

```bash
npm install
npm run dev      # http://127.0.0.1:5173
npm run build    # 产物在 dist/
```

初始账号（全站唯一超级管理员，登录后请改密码；不再内置演示账号）：

| 账号 | 密码 | 角色 |
| --- | --- | --- |
| FSOJ | FSOJ2026 | 超级管理员（可进 /admin） |

## 目录说明

```
src/
├── api/          # 每个模块一个文件，统一走 http.ts（mock / 真实后端二选一）
├── mock/         # 内存数据库 + 伪路由，1:1 对齐 docs 里的 API 清单
├── router/       # 路由表 + 登录/管理员守卫
├── stores/       # auth（token + 用户）、ui（toast）
├── components/   # common / editor / judge / contest
├── views/        # 页面；admin/ 为后台子路由
├── composables/  # usePolling：判题结果轮询
├── utils/        # markdown（KaTeX + highlight + DOMPurify）、verdict、difficulty、format
└── types/        # 与后端 DTO 对齐的类型
```

## 已打通的交互

- 题库：关键词 / 难度 / 多标签 / 通过状态筛选，筛选条件写入 URL，可刷新与回退。
- 题目详情：Markdown + LaTeX 渲染、样例复制、Monaco 在线编辑、提交后跳转评测页。
- 评测详情：逐测试点 AC/WA/TLE/MLE/RE/CE、进度条轮询、编译错误展示、只读源码。
- 讨论：发帖（Markdown 预览）、评论、点赞。
- 比赛：ACM/OI 榜单、封榜占位 `?`、10 秒自动刷新、本人行高亮。
- 后台：题目 CRUD、测试数据版本与 SPJ 源码、标签、用户封禁/提权、评测机状态。

## 接后端时改什么

1. `.env.development` 里把 `VITE_USE_MOCK` 改成 `false`；
2. 保持 `src/api/*.ts` 的路径与之前输出的 API 接口清单一致，后端按同一份契约实现即可；
3. mock 文件保留作为离线演示与联调兜底，不影响生产构建（按需 tree-shake）。

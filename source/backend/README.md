# FS OJ · 后端（Golang + Gin + SQLite）

本地自用在线评测平台的后端，配套仓库里的 Vue3 前端。单文件 SQLite 存储、启动自动建表并写入演示数据、无 Redis / 无消息队列（`submissions` 表里的 `pending` 行就是队列），判题抽象成 `judge.Client` 接口，可在 `mock` 与真 `go-judge` 之间切换。

## 1. 目录结构

```
backend/
├── go.mod / go.sum
├── main.go                      # 入口：配置 → 建库 → 迁移 → 种子 → 启动判题队列 → HTTP
├── bin/oj-backend.exe           # 已编译好的 Windows x64 可执行（免装 Go）
├── run.cmd / run.sh             # 一键启动脚本
├── internal/
│   ├── config/config.go         # 所有配置来自环境变量，均有默认值
│   ├── model/model.go           # 实体与对外 DTO（JSON 字段与前端 types 对齐）
│   ├── store/
│   │   ├── db.go                # 打开 SQLite（WAL + busy_timeout）、执行迁移
│   │   ├── migrations/0001_init.sql   # 16 张表的建表语句（幂等，启动自动执行）
│   │   └── seed.go              # 空库时写入演示数据：2 用户 / 9 标签 / 3 题 / 2 帖 / 1 比赛
│   ├── judge/
│   │   ├── client.go            # Client 接口 + 判题任务类型
│   │   ├── engine.go            # 队列 worker：认领 pending → 判题 → 写回结果
│   │   ├── gojudge.go           # go-judge 实现（编译、逐点、SPJ、释放文件）
│   │   ├── mock.go              # 无沙箱时的本地模拟判题
│   │   ├── compare.go           # 默认比对（忽略行尾空白）
│   │   └── cpu_unix.go / cpu_other.go  # 评测机 CPU 占用（build tag 隔离）
│   └── api/                     # 一层一组路由
│       ├── router.go            # 路由总表 + CORS + 404
│       ├── respond.go           # 统一响应 {code,message,data}
│       ├── middleware.go        # JWT 校验 / 可选登录 / 仅管理员
│       ├── auth.go  problem.go  submission.go
│       ├── discussion.go  contest.go  admin.go  stats.go
```

## 2. 运行

### 2.1 Windows（推荐，免装 Go）

```bat
cd /d C:\path\to\backend
bin\oj-backend.exe
```

或双击 `run.cmd`。启动后会看到：

```
[db] 已应用迁移 0001_init.sql
[db] 首次启动，写入初始数据（超级管理员 FSOJ / FSOJ2026，登录后请立刻改密码）
[api] 监听 http://127.0.0.1:8080
[api] 接口前缀 /api/v1
[judge] 模式=mock，并发=2
```

数据库文件在 `data\oj.db`，删掉它再启动就会重建一套干净的演示数据。

### 2.2 从源码编译

```bash
# Go 1.23+
cd backend
go env -w GOPROXY=https://proxy.golang.org,direct   # 国内可换 https://goproxy.cn
go build -o oj-backend .
./oj-backend
```

交叉编译 Windows（纯 Go 依赖，无需 cgo / gcc）：

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o bin/oj-backend.exe .
```

### 2.3 和前端连起来

```bash
# 前端目录
npm install
VITE_USE_MOCK=false npm run dev          # 默认走 vite 代理到 127.0.0.1:8080
```

后端换了端口时两种接法任选一种：

- 前端 `.env.local`：`VITE_USE_MOCK=false` + `VITE_API_BASE=http://127.0.0.1:18090/api/v1`
- 或启动前端时给代理目标：`OJ_API=http://127.0.0.1:18090 npm run dev`

初始账号：`FSOJ / FSOJ2026`（唯一的超级管理员）。启动时 `EnsureSoleAdmin` 会把早期库里的 `admin`
改名沿用为 `FSOJ` 并重置密码，同时删掉 `demo / rtest1 / rtest2` 这些演示账号及其提交、题解、咕值、
rating、报名、通知等数据；已有 `FSOJ` 时只保证它仍是超级管理员，不会覆盖你改过的密码。

## 3. 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `OJ_ADDR` | `127.0.0.1:8080` | 监听地址 |
| `OJ_DB` | `./data/oj.db` | SQLite 文件路径 |
| `OJ_JWT_SECRET` | 开发默认值 | 生产自用建议改掉 |
| `OJ_TOKEN_DAYS` | `7` | Token 有效期（天） |
| `OJ_JUDGE_MODE` | `mock` | `mock` 或 `gojudge` |
| `OJ_GOJUDGE_URL` | `http://127.0.0.1:5050` | go-judge 服务地址 |
| `OJ_CPP_COMPILER` | `g++` | 编译 C++ 的可执行文件名 |
| `OJ_WORKERS` | `2` | 判题并发数 |
| `OJ_ALLOW_ORIGINS` | `localhost:5173,127.0.0.1:5173,...` | CORS 白名单，`*` 表示全放 |
| `OJ_MAX_CODE_BYTES` | `64000` | 单次提交代码上限 |
| `OJ_COMPILE_TIME_MS` | `10000` | 编译时限 |

## 4. 数据表（16 张，启动自动迁移）

| 表 | 作用 | 关键字段 |
| --- | --- | --- |
| `users` | 用户 | username 唯一、password_hash(bcrypt)、role(`user`/`admin`)、banned、solved_count、submit_count |
| `tags` | 标签 | name 唯一、color |
| `problems` | 题目 | display_id(`P1001`)、difficulty(1-7)、samples(JSON)、checker_lang/checker_source(SPJ)、case_count、submit_count/accept_count、is_public |
| `problem_tags` | 题目标签 | (problem_id, tag_id) 主键 |
| `testdata_versions` | 测试数据版本 | problem_id、version、case_count、size_bytes |
| `testdata_cases` | 测试点 | version_id、idx、input、answer（小数据直接存库；大数据走上传 zip 落盘） |
| `submissions` | 提交 | user_id、problem_id、contest_id、language、source_code、status、verdict、score、time_used_ms、memory_used_kb、compile_message |
| `submission_cases` | 逐点结果 | submission_id、idx、verdict、time_ms、memory_kb、score、message |
| `user_problem_status` | 题-人状态 | (user_id, problem_id) 主键、status(`none`/`attempted`/`solved`)、best_score |
| `discussions` | 帖子/题解 | problem_id(可空)、type(`solution`/`discussion`)、title、content、like_count、comment_count、view_count |
| `comments` | 评论 | discussion_id、parent_id、content |
| `likes` | 点赞 | (user_id, target_type, target_id) 唯一 |
| `contests` | 比赛 | mode(`ACM`/`OI`)、start_at、end_at、freeze_minutes、is_public |
| `contest_problems` | 赛题 | contest_id、problem_id、alias(`A`)、idx |
| `contest_participants` | 报名 | (contest_id, user_id) 唯一、registered_at |
| `schema_migrations` | 迁移记录 | version |

时间统一以 UTC 毫秒文本 `2006-01-02T15:04:05.000Z` 存储，API 出参也保持这个格式，前端格式化成本地时间。

## 5. 判题流程

```
POST /submissions
   └─ 校验题目可见 / 比赛时间 / 比赛报名 → 写 submissions(status=pending)
        └─ worker（每 400ms 认领一条，UPDATE ... RETURNING 保证不重复）
             ├─ mock：按语言与代码特征给出 verdict（无 #include / 无 main → CE，其余 AC），
             │        时间内存按 hash 抖动，用来验证「提交 → 结果 → 统计」全链路
             └─ gojudge：POST /run 编译 → 逐点 POST /run 运行（copyIn 代码 + 输入）
                          → 比对（或 SPJ）→ DELETE /file/{id} 释放
             └─ 写 submission_cases + 汇总 submissions(verdict/score/time/memory)
                → 聚合重算 problem.accept_count、users.solved_count、user_problem_status
```

- 分数：每点基础分 `100/n`，余数补给前几个点，逐点分之和恒等于总分（6 点即 17/17/17/17/16/16）。
- 状态：`pending → judging → finished`；`CE` 直接结束，不带测试点。
- 服务重启时会把残留的 `judging` 重置为 `pending`，不会卡死。
- 统计不累加，每次判完按数据库重算，重判也不会算歪。

### 5.1 接真 go-judge（Linux / Docker / WSL2）

`go-judge` 依赖 Linux 的 cgroup 与命名空间，**Windows 原生跑不了**，三种常见做法：

1. Docker：`docker run -d --privileged -p 5050:5050 criyle/go-judge`
2. WSL2 里直接跑 go-judge 二进制，再把 `OJ_GOJUDGE_URL` 指向 WSL 的地址
3. 另找一台 Linux 机器跑沙箱，后端通过 HTTP 访问

然后设置：

```bat
set OJ_JUDGE_MODE=gojudge
set OJ_GOJUDGE_URL=http://127.0.0.1:5050
set OJ_CPP_COMPILER=g++
bin\oj-backend.exe
```

管理后台「评测机」页会显示 `online=true`、版本号、队列长度与资源占用，用来自检连通性。

SPJ：题目表里 `checker_lang` + `checker_source` 存检查器源码（C++）。判题时以 `checker <input> <output> <answer>` 调用，约定退出码 `0=AC`、`1=WA`、`2=PE`，stdout 打印 `0-100` 则作为该点得分。检查器编译失败会让整题判为 `SE` 并写进 `compile_message`。

### 5.2 上传测试数据（三种格式）

`POST /api/v1/admin/problems/:id/testdata`（管理员）

| 格式 | 说明 |
| --- | --- |
| `multipart/form-data`，`file=zip` | 推荐。zip 内 `1.in/1.out`（或 `1.ans`）成对出现，按编号排序 |
| JSON `{"cases":[{"input":"1 2\n","answer":"3\n"}]}` | 少量小数据直接内联 |
| JSON `{"caseCount":10}` | 只登记测试点数量（数据已在服务端目录） |

## 6. API 清单（前缀 `/api/v1`）

统一返回 `{"code":0,"message":"ok","data":...}`；出错用 HTTP 状态码 + `{"code":<非0>,"message":"...","data":null}`。分页统一 `?page=1&pageSize=20`，返回 `{list,total,page,pageSize}`。

**认证 `authToken` 走请求头 `Authorization: Bearer <token>`。**

| 模块 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| 基础 | GET | `/health` | 健康检查 |
| 认证 | POST | `/auth/login` | 登录，返回 token + user |
| | POST | `/auth/register` | 注册（用户名/密码/昵称） |
| | POST | `/auth/logout` | 退出（前端清 token） |
| | GET | `/auth/me` | 当前用户 |
| | PUT | `/auth/password` | 改密码 |
| 用户 | GET | `/users/:username` | 个人主页 |
| | GET | `/users/:username/stats` | 做题统计（按难度/状态分布、通过率、近期通过） |
| | GET | `/users/:username/submissions` | 该用户的提交记录 |
| | PUT | `/users/me` | 改昵称/签名/头像 |
| 标签 | GET | `/tags` | 标签列表（含题目数） |
| 题库 | GET | `/problems` | 列表，支持 `keyword` `difficulty` `tagIds` `status`(`none`/`attempted`/`solved`) `page` `pageSize` |
| | GET | `/problems/:displayId` | 题目详情（markdown、样例、限制、是否有 SPJ） |
| | GET | `/problems/:displayId/stats` | 该题通过率、状态分布 |
| 提交 | POST | `/submissions` | 提交代码 → 返回 `{id}`，状态 pending |
| | GET | `/submissions` | 列表，支持 `problemId` `userId` `contestId` `verdict` `page` |
| | GET | `/submissions/:id` | 详情（源码 + `cases[]` 逐点结果） |
| | GET | `/submissions/:id/status` | 轮询判题进度（`finishedCases/totalCases/verdict/score`） |
| 讨论 | GET | `/discussions` | 列表，支持 `type` `problemId` `sort`(`new`/`hot`) |
| | POST | `/discussions` | 发帖（可挂题目） |
| | GET | `/discussions/:id` | 详情（含评论树、是否已赞） |
| | POST | `/discussions/:id/like` | 点赞/取消 |
| | POST | `/discussions/:id/view` | 浏览量 +1 |
| | POST | `/discussions/:id/comments` | 发评论（支持 `parentId`） |
| | POST | `/comments/:id/like` | 评论点赞/取消 |
| 比赛 | GET | `/contests` | 比赛列表（状态、报名数、封榜时长） |
| | GET | `/contests/:id` | 比赛详情 |
| | GET | `/contests/:id/problems` | 赛题列表（含 alias） |
| | POST | `/contests/:id/register` | 报名 |
| | GET | `/contests/:id/scoreboard` | 实时榜单，`{frozen,freezeAt,rows[{cells[{alias,verdict,attempts,score,timeMinutes}]}]}` |
| 统计 | GET | `/stats/overview` | 首页四项统计 + 最新通过 |
| | GET | `/stats/rank` | 通过榜 |
| 管理 | GET/POST/PUT/DELETE | `/admin/problems[/:id]` | 题目 CRUD |
| | GET | `/admin/problems/:id/testdata` | 测试数据版本与测试点清单 |
| | POST | `/admin/problems/:id/testdata` | 上传测试数据（zip / JSON / caseCount） |
| | POST | `/admin/problems/:id/checker` | 上传 SPJ 检查器 |
| | POST | `/admin/problems/:id/rejudge` | 整题重判 |
| | POST | `/admin/submissions/:id/rejudge` | 单条重判 |
| | GET/POST/PUT/DELETE | `/admin/tags[/:id]` | 标签 CRUD |
| | GET | `/admin/users` | 用户列表（含封禁/角色操作） |
| | PUT | `/admin/users/:id/ban` | 封禁/解封 |
| | PUT | `/admin/users/:id/role` | 设为管理员/普通用户 |
| | GET/POST/PUT/DELETE | `/admin/contests[/:id]` | 比赛 CRUD（含赛题编排、封榜分钟） |
| | GET | `/admin/judge/health` | 评测机状态（`online/version/workers/running/queueLength/uptime/cpuUsage/memoryUsage`） |

封榜规则：`freezeAt = end_at - freeze_minutes`。比赛进行中且当前时间已过 `freezeAt` 时，**看别人**在封榜后的提交显示 `FROZEN`（ACM）或按 0 分隐藏（OI）；自己的提交、比赛结束后照常显示。

## 7. 已知限制

- `mock` 模式不做真实编译与运行，只用于验证「提交 → 判题 → 结果 → 统计」链路；真实评测需 `OJ_JUDGE_MODE=gojudge`。
- 只实现了 C++17 一种语言的编译模板（`g++ -O2 -std=gnu++17`），加语言在 `judge/gojudge.go` 的编译命令表里扩展。
- 单机自用定位：无水平扩展、无 Redis、无对象存储；并发靠 `OJ_WORKERS`。
- 默认开发 JWT 密钥写在代码里，仅适合 `127.0.0.1` 自用。

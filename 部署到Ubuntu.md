# FS OJ 部署到 Ubuntu

面向一台普通 Ubuntu 服务器（校内机、云主机都行），把 FS OJ 的后端 API、前端页面和判题跑在同一台机器上。文末附完整 API 一览。

> 已有云端部署（Sealos / Render）时不需要看这份；这份是「自己的 Ubuntu 机器」路线。

---

## 一、机器要求

| 项 | 建议 |
|---|---|
| 系统 | Ubuntu 22.04 / 24.04 LTS，x86_64 |
| 配置 | 2 核 2G 起步；判题和 API 同机跑建议 2 核 4G |
| 软件 | `g++`（native 判题）、`nginx`（反代）、`go`（编译后端）、`node`（构建前端） |
| 端口 | 对外 80 / 443（或一个自定义端口），8080 只留本机 |

后端是纯 Go 实现（SQLite 用 `modernc.org/sqlite`，不依赖 CGO），交叉编译、单文件部署都省事。

---

## 二、装依赖

```bash
sudo apt update
sudo apt install -y g++ curl git unzip nginx sqlite3

# Go 1.23（go.mod 要求 1.23）
curl -LO https://go.dev/dl/go1.23.4.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.23.4.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

前端只在构建时用 Node（20 LTS 即可）：

```bash
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt install -y nodejs
node -v
```

如果不想在服务器上装 Node，可以在自己电脑上 `npm run build`，把产物 `dist/` 传上去，后面步骤完全一样。

---

## 三、编译

```bash
git clone https://github.com/dream-loose/fs-oj.git
cd fs-oj

# 后端（不依赖 CGO，产物是一个静态二进制）
cd source/backend
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o oj-backend .
ls -lh oj-backend

# 前端
cd ../frontend
npm ci
npm run build          # 产物在 source/frontend/dist
```

---

## 四、目录结构与权限

后端按相对路径找数据库和前端产物，所以统一放在 `/opt/fs-oj` 下最省心：

```
/opt/fs-oj/
├── oj-backend              # 后端二进制
├── web/dist/               # 前端构建产物（对应 OJ_WEB_DIR）
└── data/
    ├── oj.db               # SQLite，首次启动自动建表 + 种子数据
    ├── uploads/            # 头像、题解配图、视频
    └── judge_token.txt     # client 判题模式的节点令牌，首次启动自动生成
```

```bash
sudo useradd -r -m -d /opt/fs-oj -s /usr/sbin/nologin oj
sudo mkdir -p /opt/fs-oj/data /opt/fs-oj/web/dist
sudo cp source/backend/oj-backend /opt/fs-oj/
sudo cp -r source/frontend/dist/* /opt/fs-oj/web/dist/
sudo chown -R oj:oj /opt/fs-oj
```

---

## 五、环境变量

全部走环境变量，没设的用默认值。

| 变量 | 默认 | 说明 |
|---|---|---|
| `OJ_ADDR` | `127.0.0.1:8080` | 监听地址。对外服务要写 `0.0.0.0:8080` |
| `PORT` | 无 | 云平台注入的端口；有它时自动绑 `0.0.0.0:PORT` |
| `OJ_DB` | `./data/oj.db` | SQLite 路径 |
| `OJ_WEB_DIR` | `./web/dist` | 前端产物目录，找不到就只提供 API |
| `OJ_UPLOAD_DIR` | `./data/uploads` | 上传文件目录 |
| `OJ_JWT_SECRET` | 开发默认值 | **必须改**，登录态签名密钥，`openssl rand -hex 32` 生成 |
| `OJ_TOKEN_DAYS` | `7` | 登录有效期（天） |
| `OJ_JUDGE_MODE` | `client` | `native` 本机判 / `client` 判题节点 / `gojudge` 沙箱 |
| `OJ_JUDGE_TOKEN` | 自动生成 | client 模式下节点令牌；不设就生成为 `data/judge_token.txt`，重启不变 |
| `OJ_CPP_COMPILER` | `g++` | native 模式用的编译器路径 |
| `OJ_SANDBOX` | `auto` | native 模式的 `unshare` 隔离：`auto` / `on` / `off` |
| `OJ_WORKERS` | 按核数（1/2 核，2~8） | 同时判题数 |
| `OJ_ALLOW_ORIGINS` | 本地 5173/4173 | CORS 白名单；前后端同源部署时用不到 |
| `OJ_MAX_CODE_BYTES` | `64000` | 单次提交代码上限 |
| `OJ_MAX_VIDEO_MB` | `100` | 正文插视频的上传上限 |
| `OJ_COMPILE_TIME_MS` | `10000` | 编译时限 |
| `OJ_JUDGE_LEASE_MIN` | `10` | 节点任务租约（分钟） |

---

## 六、systemd 托管

`/etc/systemd/system/fs-oj.service`：

```ini
[Unit]
Description=FS OJ
After=network.target

[Service]
Type=simple
User=oj
Group=oj
WorkingDirectory=/opt/fs-oj
Environment=OJ_ADDR=0.0.0.0:8080
Environment=OJ_JWT_SECRET=换成 openssl rand -hex 32 的结果
Environment=OJ_JUDGE_MODE=native
Environment=OJ_SANDBOX=auto
Environment=TZ=Asia/Shanghai
ExecStart=/opt/fs-oj/oj-backend
Restart=always
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now fs-oj
sudo systemctl status fs-oj
curl -s http://127.0.0.1:8080/api/v1/health     # {"code":0,"data":{"status":"ok"}}
```

首次启动会自动做四件事：建表迁移、写入基础数据、导入训练章节、创建超级管理员 `FSOJ`（初始口令见仓库 README，登录后立刻在「账号设置」改掉，并顺手换一个 `OJ_JWT_SECRET`）。

---

## 七、Nginx 反代（可选但推荐）

`/etc/nginx/sites-available/fs-oj`：

```nginx
server {
    listen 80;
    server_name oj.example.com;      # 没有域名就写服务器 IP

    client_max_body_size 200m;       # 正文视频 100MB 上限，留点余量

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;     # 判题状态是 SSE 长连接
        proxy_buffering off;         # 榜单和判题进度需要实时推送
    }
}
```

```bash
sudo ln -s /etc/nginx/sites-available/fs-oj /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx

# HTTPS（有域名时）
sudo apt install -y certbot python3-certbot-nginx
sudo certbot --nginx -d oj.example.com
```

上了 Nginx 之后把 `OJ_ADDR` 改成 `127.0.0.1:8080`，8080 就不对外了：

```bash
sudo ufw allow 22,80,443/tcp
sudo ufw enable
```

---

## 八、判题怎么配

四种模式，按机器情况选一种。

**1. native（单机推荐）**

服务端自己编译运行，学生机什么都不用装：

```bash
sudo apt install -y g++
# systemd 里：OJ_JUDGE_MODE=native
```

`OJ_SANDBOX=auto` 会用 `unshare` 做文件系统和进程隔离；Ubuntu 23.10+ 默认限制了非特权用户命名空间，如果日志里出现 unshare 相关报错，改成 `OJ_SANDBOX=off`（学生代码直接在本机跑，校内可信环境可接受，但要清楚这个风险）。

**2. client（服务端 Ubuntu + 判题机）**

提交交给学生自己的电脑编译运行，服务端不碰代码。适合服务端配置差、但要防作弊要求不高的情况。

- 服务端：`OJ_JUDGE_MODE=client`
- 令牌在 `data/judge_token.txt`（或自己设 `OJ_JUDGE_TOKEN`）
- 判题机：解压 `node-kit.zip`，`node.cfg` 里 `SERVER` 填服务地址、`TOKEN` 填上面那串，双击启动

> `node-kit` 里现在只有 Windows 版 `judge-node.exe`。要在 Linux 上跑节点，得用仓库里的 `source/judge-node` 自己 `go build`，然后 `./judge-node -server http://你的地址 -token 令牌 -name 名字`。

**3. gojudge（想用成熟沙箱）**

```bash
docker run -d --privileged -p 127.0.0.1:5050:5050 criyle/go-judge
# systemd 里：OJ_JUDGE_MODE=gojudge、OJ_GOJUDGE_URL=http://127.0.0.1:5050
```

---

## 九、备份与恢复

数据库是单文件 SQLite，别直接 `cp` 一个正在写的库，用 SQLite 自己的备份接口：

```bash
# 备份（服务运行中也安全）
sudo sqlite3 /opt/fs-oj/data/oj.db ".backup '/opt/fs-oj/backup/oj-$(date +%F).db'"
sudo tar -czf /opt/fs-oj/backup/uploads-$(date +%F).tgz -C /opt/fs-oj/data uploads

# 恢复
sudo systemctl stop fs-oj
sudo cp /opt/fs-oj/backup/oj-2026-12-27.db /opt/fs-oj/data/oj.db
sudo chown oj:oj /opt/fs-oj/data/oj.db
sudo systemctl start fs-oj
```

---

## 十、常用运维

```bash
sudo systemctl restart fs-oj          # 重启
sudo journalctl -u fs-oj -f           # 跟日志
sudo journalctl -u fs-oj -n 200       # 最近 200 行
curl -s localhost:8080/api/v1/health  # 健康检查

# 升级（拉新代码重新编译，数据库不动）
cd fs-oj && git pull
cd source/backend && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o oj-backend .
sudo systemctl stop fs-oj
sudo cp oj-backend /opt/fs-oj/ && sudo chown oj:oj /opt/fs-oj/oj-backend
cd ../../source/frontend && npm ci && npm run build
sudo cp -r dist/* /opt/fs-oj/web/dist/ && sudo chown -R oj:oj /opt/fs-oj/web/dist
sudo systemctl start fs-oj
```

---

## 附录 A：API 一览

约定：

- 所有接口前缀 `/api/v1`。成功统一返回 `{"code":0,"message":"ok","data":...}`；失败时 HTTP 状态码就是业务码，body 是 `{"code":401,"message":"...","data":null}`，前端直接展示 `message`
- 列表接口的 `data` 是 `{"list":[...],"total":N,"page":1,"pageSize":20}`
- 需要登录的接口带 `Authorization: Bearer <token>`，token 从 `/api/v1/auth/login` 拿
- 判题节点接口带 `X-Judge-Token: <令牌>`，只能在 `OJ_JUDGE_MODE=client` 时用
- 分页参数一般是 `page` / `pageSize`，搜索是 `keyword`
- 实时类接口是 SSE：`/submissions/:id/stream`（判题进度）、`/contests/:id/scoreboard/stream`（榜单）

共 179 个接口：

### 其他（统计 / 搜索 / 公告）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/announcements` | 公开 |
| GET | `/api/v1/announcements/:id` | 公开 |
| GET | `/api/v1/health` | 公开 |
| GET | `/api/v1/learning` | 公开 |
| GET | `/api/v1/learning/:id` | 公开 |
| GET | `/api/v1/rating` | 公开（可选登录） |
| GET | `/api/v1/search` | 公开 |
| GET | `/api/v1/stats/overview` | 公开 |
| GET | `/api/v1/stats/rank` | 公开 |
| GET | `/api/v1/tags` | 公开 |

### judge-node（判题节点）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| POST | `/api/v1/judge-node/claim` | 节点令牌 |
| GET | `/api/v1/judge-node/ping` | 节点令牌 |
| POST | `/api/v1/judge-node/report` | 节点令牌 |

### auth（登录注册）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/auth/forgot/question` | 公开 |
| POST | `/api/v1/auth/forgot/reset` | 公开 |
| POST | `/api/v1/auth/forgot/verify` | 公开 |
| POST | `/api/v1/auth/login` | 公开 |
| POST | `/api/v1/auth/logout` | 需登录 |
| GET | `/api/v1/auth/me` | 需登录 |
| PUT | `/api/v1/auth/password` | 需登录 |
| POST | `/api/v1/auth/register` | 公开 |

### admin（管理员）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| POST | `/api/v1/admin/achievements` | 管理员 |
| GET | `/api/v1/admin/announcements` | 管理员 |
| POST | `/api/v1/admin/announcements` | 管理员 |
| PUT | `/api/v1/admin/announcements/:id` | 管理员 |
| DELETE | `/api/v1/admin/announcements/:id` | 管理员 |
| PUT | `/api/v1/admin/chapter-order` | 管理员 |
| GET | `/api/v1/admin/chapters` | 管理员 |
| POST | `/api/v1/admin/chapters` | 管理员 |
| GET | `/api/v1/admin/chapters/:id` | 管理员 |
| PUT | `/api/v1/admin/chapters/:id` | 管理员 |
| DELETE | `/api/v1/admin/chapters/:id` | 管理员 |
| PUT | `/api/v1/admin/chapters/:id/problems` | 管理员 |
| GET | `/api/v1/admin/contest-requests` | 管理员 |
| POST | `/api/v1/admin/contest-requests/:id/review` | 管理员 |
| GET | `/api/v1/admin/contests` | 管理员 |
| POST | `/api/v1/admin/contests` | 管理员 |
| PUT | `/api/v1/admin/contests/:id` | 管理员 |
| DELETE | `/api/v1/admin/contests/:id` | 管理员 |
| POST | `/api/v1/admin/contests/:id/settle` | 管理员 |
| POST | `/api/v1/admin/discussions/:id/pin` | 管理员 |
| GET | `/api/v1/admin/judge/health` | 管理员 |
| POST | `/api/v1/admin/judge/selfcheck` | 管理员 |
| GET | `/api/v1/admin/learning` | 管理员 |
| POST | `/api/v1/admin/learning` | 管理员 |
| PUT | `/api/v1/admin/learning/:id` | 管理员 |
| DELETE | `/api/v1/admin/learning/:id` | 管理员 |
| GET | `/api/v1/admin/plagiarism` | 管理员 |
| GET | `/api/v1/admin/plagiarism/:id` | 管理员 |
| DELETE | `/api/v1/admin/plagiarism/:id` | 管理员 |
| GET | `/api/v1/admin/problems` | 管理员 |
| POST | `/api/v1/admin/problems` | 管理员 |
| PUT | `/api/v1/admin/problems/:id` | 管理员 |
| DELETE | `/api/v1/admin/problems/:id` | 管理员 |
| POST | `/api/v1/admin/problems/:id/checker` | 管理员 |
| POST | `/api/v1/admin/problems/:id/plagiarism` | 管理员 |
| POST | `/api/v1/admin/problems/:id/rejudge` | 管理员 |
| GET | `/api/v1/admin/problems/:id/testdata` | 管理员 |
| POST | `/api/v1/admin/problems/:id/testdata` | 管理员 |
| GET | `/api/v1/admin/problems/:id/testdata/:version` | 管理员 |
| GET | `/api/v1/admin/problems/export` | 管理员 |
| POST | `/api/v1/admin/problems/import` | 管理员 |
| GET | `/api/v1/admin/solutions` | 管理员 |
| POST | `/api/v1/admin/solutions/:id/review` | 管理员 |
| POST | `/api/v1/admin/submissions/:id/rejudge` | 管理员 |
| GET | `/api/v1/admin/tags` | 管理员 |
| POST | `/api/v1/admin/tags` | 管理员 |
| PUT | `/api/v1/admin/tags/:id` | 管理员 |
| DELETE | `/api/v1/admin/tags/:id` | 管理员 |
| GET | `/api/v1/admin/tickets` | 管理员 |
| POST | `/api/v1/admin/tickets/:id/claim` | 管理员 |
| POST | `/api/v1/admin/tickets/:id/handle` | 管理员 |
| GET | `/api/v1/admin/training` | 管理员 |
| POST | `/api/v1/admin/training` | 管理员 |
| PUT | `/api/v1/admin/training/:id` | 管理员 |
| DELETE | `/api/v1/admin/training/:id` | 管理员 |
| PUT | `/api/v1/admin/training/:id/items` | 管理员 |
| GET | `/api/v1/admin/users` | 管理员 |
| PUT | `/api/v1/admin/users/:id/ban` | 管理员 |
| POST | `/api/v1/admin/users/:id/cheat-mark` | 管理员 |
| GET | `/api/v1/admin/users/:id/credit` | 管理员 |
| POST | `/api/v1/admin/users/:id/reset-code` | 管理员 |
| PUT | `/api/v1/admin/users/:id/role` | 管理员 |
| GET | `/api/v1/admin/users/lookup` | 管理员 |
| GET | `/api/v1/admins` | 公开 |

### problems（题目）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/problems` | 公开（可选登录） |
| GET | `/api/v1/problems/:displayId` | 公开（可选登录） |
| POST | `/api/v1/problems/:displayId/favorite` | 需登录 |
| GET | `/api/v1/problems/:displayId/stats` | 公开（可选登录） |

### training / chapters（训练）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/chapters` | 公开（可选登录） |
| GET | `/api/v1/chapters/:id` | 公开（可选登录） |
| GET | `/api/v1/training` | 公开（可选登录） |
| GET | `/api/v1/training/:slug` | 公开（可选登录） |

### submissions（提交）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/submissions` | 公开（可选登录） |
| POST | `/api/v1/submissions` | 需登录 |
| GET | `/api/v1/submissions/:id` | 公开（可选登录） |
| GET | `/api/v1/submissions/:id/cases/:idx` | 公开（可选登录） |
| GET | `/api/v1/submissions/:id/cases/:idx/download` | 公开（可选登录） |
| GET | `/api/v1/submissions/:id/status` | 公开（可选登录） |
| GET | `/api/v1/submissions/:id/stream` | 公开（可选登录） |

### discussions（讨论）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/discussions` | 公开（可选登录） |
| POST | `/api/v1/discussions` | 需登录 |
| GET | `/api/v1/discussions/:id` | 公开（可选登录） |
| DELETE | `/api/v1/discussions/:id` | 需登录 |
| POST | `/api/v1/discussions/:id/comments` | 需登录 |
| POST | `/api/v1/discussions/:id/like` | 需登录 |
| POST | `/api/v1/discussions/:id/view` | 需登录 |

### contests（比赛）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/contests` | 公开（可选登录） |
| GET | `/api/v1/contests/:id` | 公开（可选登录） |
| GET | `/api/v1/contests/:id/problems` | 公开（可选登录） |
| POST | `/api/v1/contests/:id/register` | 需登录 |
| GET | `/api/v1/contests/:id/request-rated` | 公开（可选登录） |
| POST | `/api/v1/contests/:id/request-rated` | 需登录 |
| GET | `/api/v1/contests/:id/scoreboard` | 公开（可选登录） |
| GET | `/api/v1/contests/:id/scoreboard/stream` | 公开（可选登录） |

### users（用户）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/users/:username` | 公开（可选登录） |
| GET | `/api/v1/users/:username/calendar` | 公开（可选登录） |
| GET | `/api/v1/users/:username/credit` | 公开（可选登录） |
| GET | `/api/v1/users/:username/rating` | 公开（可选登录） |
| GET | `/api/v1/users/:username/stats` | 公开（可选登录） |
| GET | `/api/v1/users/:username/submissions` | 公开（可选登录） |
| PUT | `/api/v1/users/me` | 需登录 |
| POST | `/api/v1/users/me/avatar` | 需登录 |
| GET | `/api/v1/users/me/favorites` | 需登录 |
| GET | `/api/v1/users/me/security` | 需登录 |
| PUT | `/api/v1/users/me/security` | 需登录 |

### comments（评论）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| POST | `/api/v1/comments/:id/like` | 需登录 |

### tickets（工单）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| POST | `/api/v1/tickets` | 需登录 |
| GET | `/api/v1/tickets/:id` | 需登录 |
| POST | `/api/v1/tickets/:id/close` | 需登录 |
| GET | `/api/v1/tickets/mine` | 需登录 |

### uploads（上传）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| POST | `/api/v1/uploads/image` | 需登录 |
| POST | `/api/v1/uploads/video` | 需登录 |

### teams（团队）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/teams` | 需登录 |
| POST | `/api/v1/teams` | 需登录 |
| GET | `/api/v1/teams/:id` | 需登录 |
| PUT | `/api/v1/teams/:id` | 需登录 |
| DELETE | `/api/v1/teams/:id` | 需登录 |
| POST | `/api/v1/teams/:id/assignments` | 需登录 |
| GET | `/api/v1/teams/:id/assignments/:aid` | 需登录 |
| DELETE | `/api/v1/teams/:id/assignments/:aid` | 需登录 |
| GET | `/api/v1/teams/:id/contests` | 需登录 |
| POST | `/api/v1/teams/:id/contests` | 需登录 |
| PUT | `/api/v1/teams/:id/contests/:cid` | 需登录 |
| DELETE | `/api/v1/teams/:id/contests/:cid` | 需登录 |
| POST | `/api/v1/teams/:id/leave` | 需登录 |
| PUT | `/api/v1/teams/:id/members/:uid` | 需登录 |
| DELETE | `/api/v1/teams/:id/members/:uid` | 需登录 |
| POST | `/api/v1/teams/:id/problem-copy` | 需登录 |
| GET | `/api/v1/teams/:id/problems` | 需登录 |
| POST | `/api/v1/teams/:id/problems` | 需登录 |
| PUT | `/api/v1/teams/:id/problems/:pid` | 需登录 |
| DELETE | `/api/v1/teams/:id/problems/:pid` | 需登录 |
| POST | `/api/v1/teams/:id/problems/:pid/checker` | 需登录 |
| POST | `/api/v1/teams/:id/problems/:pid/rejudge` | 需登录 |
| GET | `/api/v1/teams/:id/problems/:pid/testdata` | 需登录 |
| POST | `/api/v1/teams/:id/problems/:pid/testdata` | 需登录 |
| GET | `/api/v1/teams/:id/problems/:pid/testdata/:vid` | 需登录 |
| GET | `/api/v1/teams/:id/training` | 需登录 |
| POST | `/api/v1/teams/:id/training` | 需登录 |
| PUT | `/api/v1/teams/:id/training/:tid` | 需登录 |
| DELETE | `/api/v1/teams/:id/training/:tid` | 需登录 |
| PUT | `/api/v1/teams/:id/training/:tid/items` | 需登录 |
| POST | `/api/v1/teams/join` | 需登录 |
| GET | `/api/v1/teams/mine/assignments` | 需登录 |

### me（我的题库）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| POST | `/api/v1/me/problem-copy` | 需登录 |
| GET | `/api/v1/me/problems` | 需登录 |
| POST | `/api/v1/me/problems` | 需登录 |
| PUT | `/api/v1/me/problems/:id` | 需登录 |
| DELETE | `/api/v1/me/problems/:id` | 需登录 |
| POST | `/api/v1/me/problems/:id/checker` | 需登录 |
| POST | `/api/v1/me/problems/:id/rejudge` | 需登录 |
| GET | `/api/v1/me/problems/:id/testdata` | 需登录 |
| POST | `/api/v1/me/problems/:id/testdata` | 需登录 |
| GET | `/api/v1/me/problems/:id/testdata/:vid` | 需登录 |

### notifications（通知）

| 方法 | 路径 | 鉴权 |
|---|---|---|
| GET | `/api/v1/notifications` | 需登录 |
| GET | `/api/v1/notifications/detail/:id` | 需登录 |
| POST | `/api/v1/notifications/read` | 需登录 |
| GET | `/api/v1/notifications/unread` | 需登录 |

---

## 附录 B：几个常见调用

```bash
BASE=http://127.0.0.1:8080/api/v1

# 1. 登录拿 token
TOKEN=$(curl -s -X POST $BASE/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"FSOJ","password":"你的密码"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
echo $TOKEN

# 2. 带登录态取当前用户
curl -s $BASE/auth/me -H "Authorization: Bearer $TOKEN"

# 3. 题目列表（公开）
curl -s "$BASE/problems?page=1&pageSize=20&keyword=A%2BB"

# 4. 提交代码（problemId 是数据库 id，不是 P1001 这种展示号）
curl -s -X POST $BASE/submissions \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"problemId":1,"language":"cpp17","code":"#include <bits/stdc++.h>\nint main(){int a,b;std::cin>>a>>b;std::cout<<a+b;}"}'

# 5. 跟判题进度（SSE）
curl -N "$BASE/submissions/123/stream" -H "Authorization: Bearer $TOKEN"

# 6. 判题节点自检（client 模式）
curl -s $BASE/judge-node/ping -H "X-Judge-Token: 令牌"
```

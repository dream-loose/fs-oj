# 部署到 Render

这套是**单容器、前后端同源**：一个 Go 进程同时提供 API 和页面。
判题是**客户端模式**（`OJ_JUDGE_MODE=client`），云端只负责组卷、收提交、下发测试点输入、比对输出，
不编译、不跑沙箱，所以不需要 g++ 也不需要 `privileged`。

## 一、账号与仓库

1. Render 账号：用 `zczyyx.me@outlook.com` 注册（GitHub 一键登录最快）。
2. Render 只认 Git 仓库（GitHub / GitLab / Bitbucket），本机需要先推一个上去。

推送命令（本机已用便携版 git 初始化过，仓库根在 `J:\FSOJ\FS-OJ`）：

```bat
:: 在 GitHub 上先建一个空仓库（Private 也行），拿到地址后：
J:\FSOJ\_tmp\tools\git\cmd\git.exe -C J:\FSOJ\FS-OJ remote add origin https://github.com/<你的账号>/fs-oj.git
J:\FSOJ\_tmp\tools\git\cmd\git.exe -C J:\FSOJ\FS-OJ push -u origin main
```

## 二、开服务

仓库连上 Render 后，直接走 Blueprint：

1. Render 控制台 → **New → Blueprint**
2. 选刚推的仓库，Render 会读到 `render.yaml`，自动建 `fs-oj` 这个 web 服务
3. 点 **Apply / Deploy**，等构建（首次约 3–6 分钟）

也可以手动建：**New → Web Service → Docker**，Dockerfile 路径填 `./Dockerfile`，Plan 选 Free，
健康检查路径填 `/api/v1/health`，再按 `render.yaml` 里那几项环境变量加上。

## 三、环境变量（Blueprint 已自动生成，手动建时照抄）

| Key | 值 | 说明 |
| --- | --- | --- |
| `OJ_JUDGE_MODE` | `client` | 云端不编译 |
| `OJ_JWT_SECRET` | 随机串 | 登录令牌签名；换掉等于全站登出 |
| `OJ_JUDGE_TOKEN` | 随机串 | 判题节点连上来的令牌，要跟 `node-kit` 里的 `node.cfg` 一致 |
| `TZ` | `Asia/Shanghai` | 时间显示 |

`OJ_DB` / `OJ_WEB_DIR` / `OJ_UPLOAD_DIR` 镜像里已经写死，不用管。
**不要设 `OJ_ADDR`**，否则会盖掉 Render 注入的 `PORT`。

## 四、上线后第一件事

1. 打开 `https://<服务名>.onrender.com`，用 `FSOJ / FSOJ2026` 登录（空库首次启动会自动建这个超管 + 示例题）。
2. **马上改密码**（右上角 → 账号设置）。
3. 到后台「判题节点」页拿到令牌，跟 `OJ_JUDGE_TOKEN` 对上；学生机解压 `node-kit`，把 `node.cfg` 里的服务器地址改成 `https://<服务名>.onrender.com`，双击 `启动判题节点.cmd`。

## 五、免费层的两个硬限制（务必知道）

1. **磁盘是临时的**：休眠（15 分钟无请求）、重启、重新部署都会把 `/app/data` 清空 →
   `oj.db` 回到初始状态，交题记录、注册的新账号、发过的题解都会没。
   只适合演示和「跑通链路」。
2. **休眠冷启动**：闲置后第一个请求要等 30–60 秒才响应。

要长期用，两条路：

- **Render Starter（$7/月）+ 1GB 磁盘**：把 `render.yaml` 里 `plan` 改成 `starter`，打开注释掉的 `disk` 段，
  `OJ_DB` 指到 `/var/data/oj.db`，数据就持久了。
- **校内一台常开机器 + 局域网/内网穿透**：`start-oj-lan.cmd` 已经能跑，零成本，数据在自己手里。

## 六、本地自测（可选）

本机没装 Docker，没法在本地 build 镜像，但等价验证过：

- `CGO_ENABLED=0 GOOS=linux go build` 能出静态二进制（SQLite 用 `modernc.org/sqlite`，纯 Go）
- 同一份 `web/dist` 由单进程托管、`/api/v1/health` 正常
- 想本地跑容器的话装 Docker Desktop 后执行：
  ```bat
  cd /d J:\FSOJ\FS-OJ
  docker build -t fs-oj .
  docker run -p 8080:8080 -e OJ_JUDGE_MODE=client fs-oj
  ```

# FS OJ 云端部署（Sealos）

部署日期：2026-12-20

## 一、线上地址

```
http://120.26.162.94:36824
```

备用入口（同一集群，任意一个都能用）：

```
http://121.40.213.28:36824
http://223.4.211.186:36824
http://118.31.58.217:36824
http://47.98.36.227:36824
```

- 超级管理员：`FSOJ` / `FSOJ2026`（**登录后第一件事改密码**）
- 数据：SQLite 单文件，落在 2Gi 持久盘上，Pod 重建不丢
- 判题模式：`client`（服务端只收发，编译运行在学生机器上）

## 二、部署结构

| 资源 | 名称 | 说明 |
|---|---|---|
| Namespace | `ns-vpgq1c16` | Sealos 分配的命名空间 |
| 镜像 | `ghcr.io/dream-loose/fs-oj:latest` | GitHub Actions 自动构建，公开可拉 |
| Deployment | `fs-oj` | 1 副本，CPU 200m 起 / 上限 1 核，内存 256Mi 起 / 上限 1Gi |
| PVC | `fs-oj-data` | 2Gi，StorageClass `openebs-lvmpv`，挂到 `/app/data` |
| Service | `fs-oj` | NodePort，`8080 → 36824` |

环境变量：

| 变量 | 值 |
|---|---|
| `OJ_ADDR` | `0.0.0.0:8080`（**必须**，否则容器内只监听 127.0.0.1，外部进不来） |
| `OJ_JUDGE_MODE` | `client` |
| `OJ_JWT_SECRET` | 随机 64 位，存于本次部署记录，勿外泄 |
| `OJ_JUDGE_TOKEN` | 随机 32 位，已写入 `node-kit/node.cfg`；同时备份在 `J:\FSOJ\_tmp\judge_token_new.txt` |
| `TZ` | `Asia/Shanghai` |

## 三、镜像怎么来的

仓库根目录的 `Dockerfile` + `.github/workflows/docker.yml`：

- 多阶段构建：`golang:1.23-alpine` 编译后端 → `alpine:3.20` 运行
- 前端直接用仓库里已构建好的 `web/dist`，构建机不跑 Vite
- 镜像以非 root 用户 `oj`（uid 10001）运行
- 每次 push 到 `main` 分支自动构建并推 `ghcr.io/dream-loose/fs-oj:latest`

## 四、怎么更新线上

改了后端代码：

```powershell
$git='J:\FSOJ\_tmp\tools\git\cmd\git.exe'
& $git -C J:\FSOJ\FS-OJ add -A
& $git -C J:\FSOJ\FS-OJ commit -m "更新说明"
& $git -C J:\FSOJ\FS-OJ push
# 等 GitHub Actions 构建完成（约 3 分钟），然后滚动重启拉新镜像
J:\FSOJ\_tmp\tools\kubectl\kubectl.exe --kubeconfig J:\FSOJ\_tmp\kubeconfig.yaml rollout restart deploy/fs-oj
```

改了前端：先在 `source\frontend` 里 `npm run build`，把产物拷到 `web\dist`，再按上面流程推。

只想临时重启不换镜像：

```powershell
J:\FSOJ\_tmp\tools\kubectl\kubectl.exe --kubeconfig J:\FSOJ\_tmp\kubeconfig.yaml rollout restart deploy/fs-oj
```

看日志：

```powershell
J:\FSOJ\_tmp\tools\kubectl\kubectl.exe --kubeconfig J:\FSOJ\_tmp\kubeconfig.yaml logs deploy/fs-oj --tail=100 -f
```

## 五、判题节点（学生机）

`node-kit.zip` 已预置云端地址和令牌，学生解压后双击「启动判题节点.cmd」即可，不再需要手填。

注意：

- 机器必须装 `g++`（命令行 `g++ --version` 能出版本号）
- 窗口必须一直开着，关掉就退出判题
- 任务被领走后 10 分钟没回传会自动退回队列换台机器

## 六、已知限制

1. **没有 HTTPS、没有域名**：Sealos 的 ingress webhook 禁止使用 `*.hzh.sealos.run`，自定义域名需要在 Sealos 后台绑定自己的域名后才能走 Ingress。当前走 NodePort 直连 IP，登录密码是明文传输，校内使用可以接受，公网长期使用建议补域名 + 证书。
2. **单副本**：SQLite 单写，不能开多副本。Pod 重启约 10 秒不可用。
3. **计费**：Sealos 按量计费，当前规格（0.2~1 核 / 1Gi）整月常开大约几元到十几元，账户余额 5 元用完前记得充值。
4. **Kubeconfig 有效期**：本次部署用的凭证到 2026-12-21 12:56 过期，过期后重新在 Sealos 头像 → Kubeconfig 生成新的，替换 `J:\FSOJ\_tmp\kubeconfig.yaml` 即可。

## 七、本地文件索引

| 文件 | 用途 |
|---|---|
| `J:\FSOJ\_tmp\kubeconfig.yaml` | 集群访问凭证（含 token，勿外传，过期需重新生成） |
| `J:\FSOJ\_tmp\sealos-app.yaml` | 完整部署清单（PVC + Deployment + Service + Ingress），可重复 apply |
| `J:\FSOJ\_tmp\judge_token_new.txt` | 云端判题令牌 |
| `J:\FSOJ\_tmp\tools\kubectl\kubectl.exe` | kubectl 客户端 |
| `J:\FSOJ\FS-OJ\node-kit.zip` | 分发给学生机的判题节点包（已含地址与令牌） |

# FS OJ 云端镜像（单容器，前后端同源）
# 判题走客户端节点（oj-judge-node），云端只负责组卷/收发/比答案，不需要 g++ 和沙箱。
# 前端产物直接用仓库里的 web/dist（本机 npm run build 的结果），避免在构建机里跑 Vite。

FROM golang:1.23-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux
COPY source/backend/go.mod source/backend/go.sum ./
RUN go mod download
COPY source/backend/ ./
RUN go build -trimpath -ldflags "-s -w" -o /out/oj-backend .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 oj
WORKDIR /app
COPY --from=build /out/oj-backend /app/oj-backend
COPY web/dist /app/web/dist
RUN mkdir -p /app/data/uploads && chown -R oj:oj /app
USER oj

# 不设 OJ_ADDR：让平台注入的 PORT 生效（Render/Railway 都要求监听 0.0.0.0:$PORT）
ENV OJ_JUDGE_MODE=client \
    OJ_WEB_DIR=/app/web/dist \
    OJ_DB=/app/data/oj.db \
    OJ_UPLOAD_DIR=/app/data/uploads \
    TZ=Asia/Shanghai
EXPOSE 8080
CMD ["/app/oj-backend"]

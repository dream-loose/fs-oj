# FS OJ 云端镜像（单容器，前后端同源）
# 判题走客户端节点（oj-judge-node），云端只负责组卷/收发/比答案，不需要 g++ 和沙箱。
# 前端在镜像里直接用 Vite 构建，避免「本机忘了重新 build / 忘了提交 web/dist」导致线上还是旧页面。

# 1) 前端构建
FROM node:20-alpine AS web
WORKDIR /web
COPY source/frontend/package.json source/frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY source/frontend/ ./
RUN npm run build

# 2) 后端编译
FROM golang:1.23-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux
COPY source/backend/go.mod source/backend/go.sum ./
RUN go mod download
COPY source/backend/ ./
RUN go build -trimpath -ldflags "-s -w" -o /out/oj-backend .

# 3) 运行镜像
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 oj
WORKDIR /app
COPY --from=build /out/oj-backend /app/oj-backend
COPY --from=web /web/dist /app/web/dist
RUN mkdir -p /app/data/uploads && chown -R oj:oj /app
USER oj

ENV OJ_JUDGE_MODE=client \
    OJ_WEB_DIR=/app/web/dist \
    OJ_DB=/app/data/oj.db \
    OJ_UPLOAD_DIR=/app/data/uploads \
    TZ=Asia/Shanghai
EXPOSE 8080
CMD ["/app/oj-backend"]

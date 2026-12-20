# go-judge 沙箱镜像：官方镜像没带 C++ 编译器，这里补上 g++ 与静态库
# 构建：docker compose build   （首次要拉基础镜像，约 100MB + 编译器约 300MB）
FROM criyle/go-judge:latest

USER root

# 评测需要的工具链：g++ 编 C++17、prlimit 限制资源、timeout 兜底
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      g++ libstdc++-12-dev binutils util-linux ca-certificates \
 && rm -rf /var/lib/apt/lists/*

# 回到 go-judge 的默认启动方式（entrypoint 由基础镜像提供，监听 5050）
EXPOSE 5050

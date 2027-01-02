# FS OJ · 前端

Vue3 + VueRouter + Pinia + TailwindCSS + Monaco Editor + MarkdownIt，构建产物 `dist/` 由后端同源托管。

## 启动

```bash
npm install
npm run dev      # http://127.0.0.1:5173，接口代理到 127.0.0.1:8080
npm run build    # 产物在 dist/
```

## 目录

```
src/
├── api/          # 每个模块一个文件，统一走 http.ts
├── router/       # 路由表 + 登录/管理员守卫
├── stores/       # auth（token + 用户）、ui（toast）
├── components/   # common / editor / judge / contest
├── views/        # 页面；admin/ 为后台子路由
├── composables/  # usePolling：判题结果轮询
├── utils/        # markdown（KaTeX + highlight + DOMPurify）、verdict、difficulty、format
└── types/        # 与后端 DTO 对齐的类型
```

接口契约见 `source/backend` 的路由实现，路径前缀 `/api/v1`，响应统一 `{ code, message, data }`。

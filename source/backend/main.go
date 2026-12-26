// FS OJ 后端入口：加载配置 -> 打开 SQLite -> 自动迁移 -> 初始化种子数据 -> 启动判题队列 -> 启动 HTTP 服务
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fs-oj/backend/internal/api"
	"fs-oj/backend/internal/config"
	"fs-oj/backend/internal/judge"
	"fs-oj/backend/internal/store"
)

func main() {
	cfg := config.Load()

	db, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("[db] 打开数据库失败: %v", err)
	}
	defer db.Close()

	if err := store.Migrate(db); err != nil {
		log.Fatalf("[db] 自动迁移失败: %v", err)
	}
	if err := store.Seed(db, cfg); err != nil {
		log.Fatalf("[db] 初始化数据失败: %v", err)
	}
	// 训练路径的内置讲解：只在 chapters 表为空时导入一次
	if err := store.SeedChapters(db); err != nil {
		log.Printf("[db] 导入训练章节失败（不影响启动）: %v", err)
	}
	// 账号收口：只保留一个超级管理员 FSOJ，早期演示账号连同数据清掉
	if err := store.EnsureSoleAdmin(db); err != nil {
		log.Printf("[db] 清理演示账号失败（不影响启动）: %v", err)
	}

	// 判题环境自检：native 模式要能调起编译器，缺了会一路 CE，早点提示比事后猜好。
	// 顺序：OJ_CPP_COMPILER → PATH → 包内 toolchain → 各平台常见安装位置。
	if cfg.JudgeMode == "native" {
		if p, from := judge.ResolveCompiler(cfg.CPPCompiler); p != "" {
			cfg.CPPCompiler = p
			log.Printf("[judge] 编译器 %s（来自：%s）", p, from)
		} else {
			log.Printf("[judge] 警告：没找到 C++ 编译器（%s），提交会全部编译失败。", cfg.CPPCompiler)
			log.Printf("[judge]   Windows：双击「安装编译器.cmd」会自动下载 w64devkit 到 toolchain 目录；")
			log.Printf("[judge]   也可以自己装 MinGW-w64 后把 bin 加进 PATH，或设置 OJ_CPP_COMPILER 指向 g++.exe")
			log.Printf("[judge]   Linux：sudo apt install g++")
			log.Printf("[judge]   只想先看界面：把判题模式改成 mock（假判题，不编译不跑测试点）")
		}
	}

	// 上传目录（头像 / 题解配图）
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("[fs] 创建上传目录失败: %v", err)
	}

	engine := judge.New(db, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.NewRouter(cfg, db, engine),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("[api] 监听 http://%s", cfg.Addr)
		log.Printf("[api] 接口前缀 /api/v1，超级管理员 FSOJ / FSOJ2026（登录后请改密码）")
		log.Printf("[judge] 模式=%s，并发=%d", cfg.JudgeMode, cfg.Workers)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[api] 启动失败: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("[api] 正在关闭 ...")
	shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	_ = srv.Shutdown(shutdownCtx)
	cancel()
	engine.Wait()
	log.Println("[api] 已退出")
}

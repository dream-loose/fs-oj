package config

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Config 全部来自环境变量，带本地自用的默认值，开箱即可跑。
type Config struct {
	Addr          string        // OJ_ADDR，默认 127.0.0.1:8080；云平台自动读 PORT
	DBPath        string        // OJ_DB，默认 ./data/oj.db
	JWTSecret     string        // OJ_JWT_SECRET
	TokenTTL      time.Duration // OJ_TOKEN_DAYS，默认 7 天
	JudgeMode     string        // OJ_JUDGE_MODE: client | mock | native | gojudge
	GoJudgeURL    string        // OJ_GOJUDGE_URL，默认 http://127.0.0.1:5050
	CPPCompiler   string        // OJ_CPP_COMPILER，默认 g++
	Sandbox       string        // OJ_SANDBOX: auto|on|off，native 模式的 unshare 隔离
	UploadDir     string        // OJ_UPLOAD_DIR，头像与图片，默认 ./data/uploads
	WebDir        string        // OJ_WEB_DIR，前端静态目录，默认 ./web（有这个目录就不再需要 Node）
	Workers       int           // OJ_WORKERS，判题并发，默认按 CPU 核数自适应
	JudgeToken    string        // OJ_JUDGE_TOKEN，客户端判题节点的访问令牌
	NodeLease     time.Duration // OJ_JUDGE_LEASE_MIN，节点任务租约时长，默认 10 分钟
	AllowOrigins  string        // OJ_ALLOW_ORIGINS，CORS，默认 http://localhost:5173,http://127.0.0.1:5173
	MaxCodeBytes  int           // 代码长度上限，默认 64000
	MaxVideoMB    int           // OJ_MAX_VIDEO_MB，正文插视频的上传上限，默认 512
	MaxUploadMB   int           // OJ_MAX_UPLOAD_MB，普通用户上传上限（MB），管理员与超管不限制
	CompileTimeMs int           // 编译时限，默认 10000
}

func Load() *Config {
	c := &Config{
		Addr:          listenAddr(),
		DBPath:        env("OJ_DB", filepath.Join(".", "data", "oj.db")),
		JWTSecret:     env("OJ_JWT_SECRET", ""),
		TokenTTL:      time.Duration(envInt("OJ_TOKEN_DAYS", 7)) * 24 * time.Hour,
		JudgeMode:     env("OJ_JUDGE_MODE", "client"),
		GoJudgeURL:    env("OJ_GOJUDGE_URL", "http://127.0.0.1:5050"),
		CPPCompiler:   env("OJ_CPP_COMPILER", "g++"),
		Sandbox:       env("OJ_SANDBOX", "auto"),
		UploadDir:     env("OJ_UPLOAD_DIR", filepath.Join(".", "data", "uploads")),
		WebDir:        env("OJ_WEB_DIR", filepath.Join(".", "web", "dist")),
		Workers:       envInt("OJ_WORKERS", 0),
		JudgeToken:    env("OJ_JUDGE_TOKEN", ""),
		NodeLease:     time.Duration(envInt("OJ_JUDGE_LEASE_MIN", 10)) * time.Minute,
		AllowOrigins:  env("OJ_ALLOW_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost:4173,http://127.0.0.1:4173"),
		MaxCodeBytes:  envInt("OJ_MAX_CODE_BYTES", 64000),
		MaxVideoMB:    envInt("OJ_MAX_VIDEO_MB", 512),
		MaxUploadMB:   envInt("OJ_MAX_UPLOAD_MB", 512),
		CompileTimeMs: envInt("OJ_COMPILE_TIME_MS", 10000),
	}

	if c.JWTSecret == "" {
		c.JWTSecret = "local-oj-dev-secret-change-me"
		log.Println("[config] 未设置 OJ_JWT_SECRET，使用开发默认密钥（本机自用可忽略）")
	}
	switch c.JudgeMode {
	case "client", "native", "gojudge", "mock":
	default:
		c.JudgeMode = "client"
	}
	if c.JudgeMode == "client" && strings.TrimSpace(c.JudgeToken) == "" {
		c.JudgeToken = loadOrCreateToken(filepath.Join(filepath.Dir(c.DBPath), "judge_token.txt"))
		if c.JudgeToken != "" {
			log.Printf("[config] 判题节点令牌已就绪（%s），分发节点程序时把里面的内容填进 -token",
				filepath.Join(filepath.Dir(c.DBPath), "judge_token.txt"))
		}
	}
	switch c.Sandbox {
	case "on", "off":
	default:
		c.Sandbox = "auto"
	}
	if c.Workers <= 0 {
		c.Workers = defaultWorkers()
	}
	if c.Workers > 32 {
		c.Workers = 32
	}
	return c
}

// listenAddr 决定监听地址：优先 OJ_ADDR；其次云平台注入的 PORT（Render / Railway 等要求绑 0.0.0.0）；
// 都没有就只听本机 8080。
func listenAddr() string {
	if v := strings.TrimSpace(os.Getenv("OJ_ADDR")); v != "" {
		return v
	}
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		return "0.0.0.0:" + p
	}
	return "127.0.0.1:8080"
}

// loadOrCreateToken 读判题节点令牌；没有就生成一个 16 字节的十六进制串存盘（0600），重启不变。
// 只打日志说文件在哪，不把令牌打到控制台，免得日志里泄露。
func loadOrCreateToken(path string) string {
	if b, err := os.ReadFile(path); err == nil {
		if s := strings.TrimSpace(string(b)); s != "" {
			return s
		}
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		log.Printf("[config] 生成判题令牌失败：%v", err)
		return ""
	}
	tok := hex.EncodeToString(buf)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Printf("[config] 建目录失败：%v", err)
		return tok
	}
	if err := os.WriteFile(path, []byte(tok+"\n"), 0o600); err != nil {
		log.Printf("[config] 写判题令牌失败：%v（重启后会变，建议把令牌写进 OJ_JUDGE_TOKEN）", err)
	}
	return tok
}

// defaultWorkers 并发判题数默认值：跟着 CPU 核数走（同时判多题），上限 8。
// 单条提交在 native 模式下要占 1 个编译进程 + 1 个运行进程，开太多会互相拖慢。
func defaultWorkers() int {
	n := runtime.NumCPU() / 2
	if n < 2 {
		n = 2
	}
	if n > 8 {
		n = 8
	}
	return n
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

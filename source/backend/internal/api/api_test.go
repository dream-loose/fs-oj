package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/config"
	"fs-oj/backend/internal/judge"
	"fs-oj/backend/internal/store"
)

// 一套完整的后端：临时 SQLite + 迁移 + 种子 + mock 判题（不启动 worker，
// 提交只会落到 pending，不影响接口层的断言）。
type testEnv struct {
	srv   *gin.Engine
	db    *sql.DB
	admin string // admin 的 token
	demo  string // demo 的 token
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	cfg := &config.Config{
		DBPath:        filepath.Join(dir, "oj.db"),
		JWTSecret:     "test-secret",
		TokenTTL:      24 * 60 * 60 * 1e9,
		JudgeMode:     "mock",
		CPPCompiler:   "g++",
		Sandbox:       "off",
		UploadDir:     filepath.Join(dir, "uploads"),
		MaxCodeBytes:  64000,
		CompileTimeMs: 10000,
		Workers:       1,
		AllowOrigins:  "*",
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	if err := store.Seed(db, cfg); err != nil {
		t.Fatalf("种子失败: %v", err)
	}

	engine := judge.New(db, cfg)
	env := &testEnv{srv: NewRouter(cfg, db, engine), db: db}
	env.admin = env.login(t, "FSOJ", "FSOJ2026")
	// 普通用户不再由种子创建，测试里自己注册一个
	if code, body := env.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"username": "tester", "password": "tester123", "nickname": "测试用户", "email": "tester@local.oj",
	}); code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("注册测试用户失败（%d）: %v", code, body)
	}
	env.demo = env.login(t, "tester", "tester123")

	// 种子那场比赛里的题目需要报名才能看/交，测试用户直接补一条报名记录
	var uid, cid int64
	_ = env.db.QueryRow(`SELECT id FROM users WHERE username='tester'`).Scan(&uid)
	_ = env.db.QueryRow(`SELECT id FROM contests ORDER BY id LIMIT 1`).Scan(&cid)
	if uid > 0 && cid > 0 {
		_, _ = env.db.Exec(`INSERT OR IGNORE INTO contest_participants(contest_id, user_id, registered_at) VALUES(?,?,datetime('now'))`, cid, uid)
	}
	return env
}

func (e *testEnv) do(t *testing.T, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("序列化请求体失败: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.srv.ServeHTTP(w, req)

	var payload map[string]any
	if w.Body.Len() > 0 {
		_ = json.Unmarshal(w.Body.Bytes(), &payload)
	}
	return w.Code, payload
}

func (e *testEnv) login(t *testing.T, username, password string) string {
	t.Helper()
	code, body := e.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": username, "password": password,
	})
	if code != http.StatusOK {
		t.Fatalf("登录 %s 失败（%d）: %v", username, code, body)
	}
	data, _ := body["data"].(map[string]any)
	token, _ := data["token"].(string)
	if token == "" {
		t.Fatalf("登录 %s 没有拿到 token", username)
	}
	return token
}

/* ------------------------------ 基础 ------------------------------ */

func TestHealth(t *testing.T) {
	env := newTestEnv(t)
	code, body := env.do(t, http.MethodGet, "/api/v1/health", "", nil)
	if code != 200 || body["code"].(float64) != 0 {
		t.Fatalf("健康检查异常: %d %v", code, body)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	env := newTestEnv(t)
	code, body := env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "demo", "password": "wrong-password",
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("错误密码应返回 401，得到 %d %v", code, body)
	}
}

func TestMeReturnsRole(t *testing.T) {
	env := newTestEnv(t)
	code, body := env.do(t, http.MethodGet, "/api/v1/auth/me", env.admin, nil)
	if code != 200 {
		t.Fatalf("/auth/me 失败: %d %v", code, body)
	}
	data := body["data"].(map[string]any)
	if data["role"] != "admin" {
		t.Fatalf("admin 的 role 应为 admin，得到 %v", data["role"])
	}
	if _, ok := data["passwordHash"]; ok {
		t.Fatal("用户信息里不应出现 passwordHash")
	}
}

/* ------------------------------ 权限 ------------------------------ */

func TestAnonymousCannotSubmit(t *testing.T) {
	env := newTestEnv(t)
	code, _ := env.do(t, http.MethodPost, "/api/v1/submissions", "", map[string]any{
		"problemId": 1, "language": "cpp17", "code": "int main(){}",
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("未登录提交应 401，得到 %d", code)
	}
}

func TestNormalUserCannotReachAdmin(t *testing.T) {
	env := newTestEnv(t)
	for _, path := range []string{"/api/v1/admin/users", "/api/v1/admin/problems", "/api/v1/admin/plagiarism"} {
		code, _ := env.do(t, http.MethodGet, path, env.demo, nil)
		if code != http.StatusForbidden {
			t.Fatalf("%s 普通用户应 403，得到 %d", path, code)
		}
	}
}

/* --------------------------- 题库与提交 --------------------------- */

func TestProblemListAndDetail(t *testing.T) {
	env := newTestEnv(t)
	code, body := env.do(t, http.MethodGet, "/api/v1/problems?pageSize=50", "", nil)
	if code != 200 {
		t.Fatalf("题目列表失败: %d", code)
	}
	data := body["data"].(map[string]any)
	list := data["list"].([]any)
	if len(list) < 4 {
		t.Fatalf("种子题目应有 4 道以上，实际 %d", len(list))
	}

	// 这道题在种子那场比赛里，未登录会被锁，这里用已报名的测试用户访问
	code, body = env.do(t, http.MethodGet, "/api/v1/problems/P10001", env.demo, nil)
	if code != 200 {
		t.Fatalf("题目详情失败: %d %v", code, body)
	}
	p := body["data"].(map[string]any)
	if p["displayId"] != "P10001" {
		t.Fatalf("详情返回的题号不对: %v", p["displayId"])
	}
	if _, ok := p["cases"]; ok {
		t.Fatal("题目详情不应直接暴露测试点")
	}
}

func TestSubmitAndReadBack(t *testing.T) {
	env := newTestEnv(t)
	code, body := env.do(t, http.MethodPost, "/api/v1/submissions", env.demo, map[string]any{
		"problemId": 1,
		"language":  "cpp17",
		"code":      "int main(){return 0;}",
	})
	if code != 200 {
		t.Fatalf("提交失败: %d %v", code, body)
	}
	id := int64(body["data"].(map[string]any)["id"].(float64))

	code, body = env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/submissions/%d", id), env.demo, nil)
	if code != 200 {
		t.Fatalf("提交详情失败: %d", code)
	}
	sub := body["data"].(map[string]any)
	if sub["status"] != "pending" {
		t.Fatalf("新提交状态应为 pending，得到 %v", sub["status"])
	}
	if sub["sourceCode"] == nil {
		t.Fatal("详情应带源码")
	}

	// 别人的提交也能看（公开记录），但测试点数据不行
	code, _ = env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/submissions/%d/cases/1", id), "", nil)
	if code != http.StatusForbidden {
		t.Fatalf("匿名看测试点应 403，得到 %d", code)
	}
}

func TestSubmissionNotFound(t *testing.T) {
	env := newTestEnv(t)
	code, _ := env.do(t, http.MethodGet, "/api/v1/submissions/999999", env.demo, nil)
	if code != http.StatusNotFound {
		t.Fatalf("不存在的提交应 404，得到 %d", code)
	}
}

/* --------------------------- 日历与查重 --------------------------- */

func TestUserCalendar(t *testing.T) {
	env := newTestEnv(t)
	code, body := env.do(t, http.MethodGet, "/api/v1/users/tester/calendar?days=180", "", nil)
	if code != 200 {
		t.Fatalf("日历接口失败: %d %v", code, body)
	}
	data := body["data"].(map[string]any)
	if _, ok := data["days"]; !ok {
		t.Fatal("日历应返回 days 字段")
	}
	if data["span"].(float64) != 180 {
		t.Fatalf("span 应回显请求的天数，得到 %v", data["span"])
	}

	code, _ = env.do(t, http.MethodGet, "/api/v1/users/nobody/calendar", "", nil)
	if code != http.StatusNotFound {
		t.Fatalf("不存在的用户应 404，得到 %d", code)
	}
}

func TestPlagiarismScanAndList(t *testing.T) {
	env := newTestEnv(t)
	// 两个用户交两份几乎一样的代码
	code1 := "int main(){int a,b;cin>>a>>b;cout<<a+b;}"
	code2 := "int main(){int x,y;cin>>x>>y;cout<<x+y;}"
	for _, item := range []struct {
		token string
		code  string
	}{{env.demo, code1}, {env.admin, code2}} {
		code, body := env.do(t, http.MethodPost, "/api/v1/submissions", item.token, map[string]any{
			"problemId": 1, "language": "cpp17", "code": item.code,
		})
		if code != 200 {
			t.Fatalf("准备提交失败: %d %v", code, body)
		}
	}

	code, body := env.do(t, http.MethodPost, "/api/v1/admin/problems/1/plagiarism", env.admin, map[string]any{
		"days": 30, "threshold": 0.5, "limit": 50,
	})
	if code != 200 {
		t.Fatalf("触发查重失败: %d %v", code, body)
	}
	data := body["data"].(map[string]any)
	if data["scanned"].(float64) < 2 {
		t.Fatalf("应至少扫到 2 条提交，实际 %v", data["scanned"])
	}

	code, body = env.do(t, http.MethodGet, "/api/v1/admin/plagiarism?problemId=1", env.admin, nil)
	if code != 200 {
		t.Fatalf("查重列表失败: %d", code)
	}
	list := body["data"].(map[string]any)["list"].([]any)
	if len(list) == 0 {
		t.Fatal("两份改名后的相同代码应被查出来")
	}
	first := list[0].(map[string]any)
	if first["similarity"].(float64) < 0.5 {
		t.Fatalf("相似度应超过阈值，得到 %v", first["similarity"])
	}

	// 详情能读到两份源码
	pid := int64(first["id"].(float64))
	code, body = env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/admin/plagiarism/%d", pid), env.admin, nil)
	if code != 200 {
		t.Fatalf("查重详情失败: %d", code)
	}
	detail := body["data"].(map[string]any)
	a := detail["a"].(map[string]any)
	if a["sourceCode"] == "" {
		t.Fatal("查重详情应返回源码")
	}

	// 误报可以删
	code, _ = env.do(t, http.MethodDelete, fmt.Sprintf("/api/v1/admin/plagiarism/%d", pid), env.admin, nil)
	if code != 200 {
		t.Fatalf("删除查重记录失败: %d", code)
	}
	_, body = env.do(t, http.MethodGet, "/api/v1/admin/plagiarism?problemId=1", env.admin, nil)
	if n := len(body["data"].(map[string]any)["list"].([]any)); n != 0 {
		t.Fatalf("删除后列表应为空，实际 %d 条", n)
	}
}

/* ---------------------------- 找回密码 ---------------------------- */

func TestForgotQuestionNotFound(t *testing.T) {
	env := newTestEnv(t)
	code, _ := env.do(t, http.MethodGet, "/api/v1/auth/forgot/question?username=nobody", "", nil)
	if code != http.StatusNotFound {
		t.Fatalf("不存在的用户应 404，得到 %d", code)
	}
}

// 管理员生成重置码，用户自己用码设新密码；旧密码随即失效
func TestResetCodeFlow(t *testing.T) {
	env := newTestEnv(t)
	var userID int64
	if err := env.db.QueryRow(`SELECT id FROM users WHERE username='tester'`).Scan(&userID); err != nil {
		t.Fatalf("查用户失败: %v", err)
	}

	code, body := env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/admin/users/%d/reset-code", userID), env.admin, map[string]any{})
	if code != 200 {
		t.Fatalf("生成重置码失败: %d %v", code, body)
	}
	codeText := body["data"].(map[string]any)["code"].(string)
	if len(codeText) != 8 {
		t.Fatalf("重置码应为 8 位，得到 %q", codeText)
	}

	code, body = env.do(t, http.MethodPost, "/api/v1/auth/forgot/reset", "", map[string]any{
		"username": "tester", "code": codeText, "newPassword": "new-pass-123", "mode": "code",
	})
	if code != 200 {
		t.Fatalf("用重置码改密失败: %d %v", code, body)
	}

	// 新密码能登录，旧密码不能
	code, _ = env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{"username": "tester", "password": "new-pass-123"})
	if code != 200 {
		t.Fatalf("新密码应能登录，得到 %d", code)
	}
	code, _ = env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{"username": "tester", "password": "tester123"})
	if code != http.StatusUnauthorized {
		t.Fatalf("旧密码应失效，得到 %d", code)
	}

	// 同一个码不能复用
	code, _ = env.do(t, http.MethodPost, "/api/v1/auth/forgot/reset", "", map[string]any{
		"username": "tester", "code": codeText, "newPassword": "another-123",
	})
	if code == 200 {
		t.Fatal("重置码用过一次就应该失效")
	}
}

// 已删除的旧接口：管理员不能再直接给用户设密码
func TestAdminResetPasswordRemoved(t *testing.T) {
	env := newTestEnv(t)
	var userID int64
	_ = env.db.QueryRow(`SELECT id FROM users WHERE username='tester'`).Scan(&userID)
	code, _ := env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/admin/users/%d/reset-password", userID), env.admin, map[string]any{})
	if code != http.StatusNotFound {
		t.Fatalf("重置密码接口应已下线（404），得到 %d", code)
	}
}

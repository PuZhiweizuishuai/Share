package controller

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	"github.com/gin-gonic/gin"

	"share-go/internal/cache"
	"share-go/internal/config"
	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/repository"
	"share-go/internal/service"
)

func init() {
	// memstore 深拷贝会话值依赖 gob 注册（与 main.init 保持一致）
	gob.Register(&model.User{})
}

func setupAuthLimitTest(t *testing.T) (*gin.Engine, *cache.AuthLimiter) {
	t.Helper()
	cfg := &config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.SQLite.Path = filepath.Join(t.TempDir(), "auth.db")
	db, err := repository.InitDB(cfg)
	if err != nil {
		t.Fatalf("init db failed: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	users := &service.UserService{DB: db}
	if _, err := users.CreateUserByAdmin("admin", "admin@example.com", "123456", model.UserRoleAdmin); err != nil {
		t.Fatalf("create admin failed: %v", err)
	}
	if err := users.SetRegistrationEnabled(true); err != nil {
		t.Fatalf("enable registration failed: %v", err)
	}

	limiter := cache.NewAuthLimiter(3, time.Hour, time.Hour)
	loginCtrl := &LoginController{IpCache: cache.NewIpCache(db), UserService: users, AuthLimiter: limiter}
	userCtrl := &UserController{Service: users, AuthLimiter: limiter}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	store := memstore.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	r.Use(sessions.Sessions("SHARE_SESSION", store))
	auth := middleware.AuthRateLimit(limiter, false)
	r.POST("/api/login", auth, loginCtrl.Login)
	r.POST("/api/register", auth, userCtrl.Register)
	return r, limiter
}

func doAuthRequest(t *testing.T, r http.Handler, path, remoteAddr, body string) (*httptest.ResponseRecorder, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var parsed map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &parsed)
	return rec, parsed
}

func TestLoginBlockedAfterThreeFailures(t *testing.T) {
	r, _ := setupAuthLimitTest(t)
	ip := "10.1.1.1:1234"
	wrong := `{"username":"admin","password":"wrong-password"}`

	for i := 1; i <= 3; i++ {
		rec, body := doAuthRequest(t, r, "/api/login", ip, wrong)
		if rec.Code != http.StatusOK {
			t.Fatalf("第 %d 次登录失败应返回 HTTP 200，实际 %d", i, rec.Code)
		}
		if body["status"].(float64) != 400 {
			t.Fatalf("第 %d 次登录失败 status 应为 400，实际 %v", i, body["status"])
		}
	}

	// 封禁期内即使密码正确也被拒绝
	rec, body := doAuthRequest(t, r, "/api/login", ip, `{"username":"admin","password":"123456"}`)
	if rec.Code != http.StatusTooManyRequests || body["status"].(float64) != 429 {
		t.Fatalf("第 4 次请求应被 429 拦截，实际 HTTP %d body %v", rec.Code, body)
	}

	// 同一 IP 访问注册接口也被拒绝
	rec, _ = doAuthRequest(t, r, "/api/register", ip, `{"email":"new@example.com","username":"newuser","password":"123456"}`)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("封禁期内注册接口应返回 429，实际 %d", rec.Code)
	}

	// 其他 IP 不受影响
	rec, body = doAuthRequest(t, r, "/api/login", "10.1.1.2:1234", `{"username":"admin","password":"123456"}`)
	if rec.Code != http.StatusOK || body["data"] == nil {
		t.Fatalf("其他 IP 正常登录应成功，实际 HTTP %d body %v", rec.Code, body)
	}
}

func TestRegisterBlockedAfterThreeFailures(t *testing.T) {
	r, _ := setupAuthLimitTest(t)
	ip := "10.2.2.2:5678"
	// 密码过短导致注册失败，累计三次
	bad := `{"email":"new@example.com","username":"newuser","password":"123"}`
	for i := 1; i <= 3; i++ {
		rec, body := doAuthRequest(t, r, "/api/register", ip, bad)
		if rec.Code != http.StatusOK || body["status"].(float64) != 400 {
			t.Fatalf("第 %d 次注册失败应返回 HTTP 200 / status 400，实际 HTTP %d body %v", i, rec.Code, body)
		}
	}

	// 第 4 次注册（即使参数合法）被拒绝
	rec, body := doAuthRequest(t, r, "/api/register", ip, `{"email":"new@example.com","username":"newuser","password":"123456"}`)
	if rec.Code != http.StatusTooManyRequests || body["status"].(float64) != 429 {
		t.Fatalf("第 4 次注册应被 429 拦截，实际 HTTP %d body %v", rec.Code, body)
	}

	// 登录与注册共用计数与封禁：该 IP 登录同样被拒绝
	rec, _ = doAuthRequest(t, r, "/api/login", ip, `{"username":"admin","password":"123456"}`)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("封禁期内登录接口应返回 429，实际 %d", rec.Code)
	}
}

func TestAuthSuccessResetsFailureCount(t *testing.T) {
	r, _ := setupAuthLimitTest(t)
	ip := "10.3.3.3:9012"
	wrong := `{"username":"admin","password":"wrong-password"}`
	right := `{"username":"admin","password":"123456"}`

	doAuthRequest(t, r, "/api/login", ip, wrong)
	doAuthRequest(t, r, "/api/login", ip, wrong)
	rec, body := doAuthRequest(t, r, "/api/login", ip, right)
	if rec.Code != http.StatusOK || body["data"] == nil {
		t.Fatalf("两次失败后正确登录应成功，实际 HTTP %d body %v", rec.Code, body)
	}

	// 成功登录清零计数：再错两次仍不应被封禁
	for i := 1; i <= 2; i++ {
		rec, _ = doAuthRequest(t, r, "/api/login", ip, wrong)
		if rec.Code != http.StatusOK {
			t.Fatalf("清零后第 %d 次失败不应被拦截，实际 HTTP %d", i, rec.Code)
		}
	}
	rec, body = doAuthRequest(t, r, "/api/login", ip, right)
	if rec.Code != http.StatusOK || body["data"] == nil {
		t.Fatalf("未达到三次失败前正确登录应成功，实际 HTTP %d body %v", rec.Code, body)
	}
}

func TestAuthLimitSeparateIPs(t *testing.T) {
	r, _ := setupAuthLimitTest(t)
	bad := `{"username":"admin","password":"wrong-password"}`
	for i := 1; i <= 3; i++ {
		doAuthRequest(t, r, "/api/login", "10.4.4.4:1111", bad)
	}
	// 10.4.4.4 已封禁，10.4.4.5 仍可注册并成功
	rec, _ := doAuthRequest(t, r, "/api/register", "10.4.4.5:2222", `{"email":"ok@example.com","username":"okuser","password":"123456"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("未失败过的 IP 应可正常注册，实际 HTTP %d", rec.Code)
	}
	rec, _ = doAuthRequest(t, r, "/api/login", "10.4.4.4:1111", `{"username":"admin","password":"123456"}`)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("失败三次的 IP 应被 429 拦截，实际 HTTP %d", rec.Code)
	}
}

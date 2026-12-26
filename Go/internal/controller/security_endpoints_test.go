package controller

import (
	"bytes"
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

// TestWhitelistAddValidationAndUpsert 白名单：非法 IP 拒绝、重复添加幂等、删除空 IP 拒绝
func TestWhitelistAddValidationAndUpsert(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.SQLite.Path = filepath.Join(t.TempDir(), "whitelist.db")
	db, err := repository.InitDB(cfg)
	if err != nil {
		t.Fatalf("init db failed: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	ipCache := cache.NewIpCache(db)
	ctrl := &LoginController{IpCache: ipCache}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextLoginUser, &model.User{ID: 1, Username: "admin", Role: model.UserRoleAdmin})
		c.Next()
	})
	r.POST("/add", ctrl.AddWhitelist)
	r.POST("/del", ctrl.DeleteWhitelist)

	// 非法 IP 拒绝且不落库
	for _, bad := range []string{`"not-an-ip"`, `"999.1.1.1"`, `"1.2.3.4; DROP TABLE"`, `""`} {
		_, body := doAuthRequest(t, r, "/add", "10.9.0.1:1", bad)
		if body["status"].(float64) != 400 {
			t.Fatalf("invalid ip %s should be rejected, got %v", bad, body)
		}
	}
	var cnt int64
	db.Model(&model.IpData{}).Count(&cnt)
	if cnt != 0 {
		t.Fatalf("invalid ips should not be persisted, got %d rows", cnt)
	}

	// 合法 IP 添加成功；重复添加不产生重复行
	for i := 0; i < 2; i++ {
		_, body := doAuthRequest(t, r, "/add", "10.9.0.1:1", `"1.2.3.4"`)
		if body["status"].(float64) == 400 {
			t.Fatalf("valid ip should be accepted, got %v", body)
		}
	}
	db.Model(&model.IpData{}).Where("ip = ?", "1.2.3.4").Count(&cnt)
	if cnt != 1 {
		t.Fatalf("repeated add should upsert to a single row, got %d", cnt)
	}
	if _, ok := ipCache.Get("1.2.3.4"); !ok {
		t.Fatalf("ip should be present in cache")
	}

	// 删除空 IP 拒绝；正常删除生效
	_, body := doAuthRequest(t, r, "/del", "10.9.0.1:1", `{"ip":""}`)
	if body["status"].(float64) != 400 {
		t.Fatalf("empty ip delete should be rejected, got %v", body)
	}
	_, body = doAuthRequest(t, r, "/del", "10.9.0.1:1", `{"ip":"1.2.3.4"}`)
	if body["status"].(float64) == 400 {
		t.Fatalf("valid ip delete should succeed, got %v", body)
	}
	if _, ok := ipCache.Get("1.2.3.4"); ok {
		t.Fatalf("ip should be removed from cache after delete")
	}
}

// TestChangePasswordWrongOldPasswordRateLimited 改密旧密码错误计入 IP 限流，三次后封禁
func TestChangePasswordWrongOldPasswordRateLimited(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.SQLite.Path = filepath.Join(t.TempDir(), "chpw.db")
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
	limiter := cache.NewAuthLimiter(3, time.Hour, time.Hour)
	loginCtrl := &LoginController{IpCache: cache.NewIpCache(db), UserService: users, AuthLimiter: limiter}
	userCtrl := &UserController{Service: users, AuthLimiter: limiter}

	r := gin.New()
	store := memstore.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	r.Use(sessions.Sessions("SHARE_SESSION", store))
	auth := middleware.AuthRateLimit(limiter, false)
	r.POST("/api/login", auth, loginCtrl.Login)
	r.POST("/api/user/change/password", auth, userCtrl.ChangePassword)

	ip := "10.9.1.1:1"
	rec, body := doAuthRequest(t, r, "/api/login", ip, `{"username":"admin","password":"123456"}`)
	if rec.Code != http.StatusOK || body["data"] == nil {
		t.Fatalf("login failed: HTTP %d body %v", rec.Code, body)
	}
	cookies := rec.Result().Cookies()

	doWithCookie := func(bodyStr string) (*httptest.ResponseRecorder, map[string]interface{}) {
		req := httptest.NewRequest(http.MethodPost, "/api/user/change/password", bytes.NewBufferString(bodyStr))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip
		for _, ck := range cookies {
			req.AddCookie(ck)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var parsed map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &parsed)
		return rec, parsed
	}

	wrong := `{"oldPassword":"wrong-old","password":"newpass123"}`
	for i := 1; i <= 3; i++ {
		rec, body := doWithCookie(wrong)
		if rec.Code != http.StatusOK || body["status"].(float64) != 400 {
			t.Fatalf("第 %d 次旧密码错误应返回 status 400，实际 HTTP %d body %v", i, rec.Code, body)
		}
	}
	// 第 4 次即使旧密码正确也被限流拦截
	rec, body = doWithCookie(`{"oldPassword":"123456","password":"newpass123"}`)
	if rec.Code != http.StatusTooManyRequests || body["status"].(float64) != 429 {
		t.Fatalf("第 4 次改密应被 429 拦截，实际 HTTP %d body %v", rec.Code, body)
	}
}
package middleware

import (
	"encoding/gob"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	"share-go/internal/config"
	"share-go/internal/model"
	"share-go/internal/repository"
)

// TestAuthContextSessionVersionInvalidation 会话版本比对：改密后旧会话失效；账号删除后会话失效
func TestAuthContextSessionVersionInvalidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gob.Register(&model.User{})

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

	user := model.User{Username: "sessiontester", Password: "hash", Role: model.UserRoleUser}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}
	InvalidateUserCache(user.ID)
	t.Cleanup(func() { InvalidateUserCache(user.ID) })

	store := cookie.NewStore([]byte("0123456789abcdef0123456789abcdef"), []byte("abcdef0123456789abcdef0123456789"))
	r := gin.New()
	r.Use(sessions.Sessions("test-session", store))
	r.Use(AuthContext(db))
	r.POST("/login", func(c *gin.Context) {
		sess := sessions.Default(c)
		sess.Set(SessionLoginUser, &user)
		_ = sess.Save()
		c.JSON(200, gin.H{"ok": true})
	})
	r.GET("/me", func(c *gin.Context) {
		c.JSON(200, gin.H{"loggedIn": CurrentUser(c) != nil})
	})

	do := func(method, path string, cookies []*http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		for _, ck := range cookies {
			req.AddCookie(ck)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	rec := do(http.MethodPost, "/login", nil)
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie issued")
	}
	if body := do(http.MethodGet, "/me", cookies).Body.String(); body != `{"loggedIn":true}` {
		t.Fatalf("expected logged in, got %s", body)
	}

	// 模拟改密：递增会话版本并失效缓存 → 旧 Cookie 立即失效
	if err := db.Model(&model.User{}).Where("id = ?", user.ID).
		Update("session_version", user.SessionVersion+1).Error; err != nil {
		t.Fatalf("bump session version failed: %v", err)
	}
	InvalidateUserCache(user.ID)
	if body := do(http.MethodGet, "/me", cookies).Body.String(); body != `{"loggedIn":false}` {
		t.Fatalf("old session should be invalidated after version bump, got %s", body)
	}

	// 重新登录（携带新版本）后删除账号 → 会话失效
	user.SessionVersion++
	rec = do(http.MethodPost, "/login", nil)
	cookies = rec.Result().Cookies()
	if body := do(http.MethodGet, "/me", cookies).Body.String(); body != `{"loggedIn":true}` {
		t.Fatalf("expected logged in with fresh version, got %s", body)
	}
	if err := db.Delete(&model.User{}, user.ID).Error; err != nil {
		t.Fatalf("delete user failed: %v", err)
	}
	InvalidateUserCache(user.ID)
	if body := do(http.MethodGet, "/me", cookies).Body.String(); body != `{"loggedIn":false}` {
		t.Fatalf("session of deleted user should be invalidated, got %s", body)
	}
}
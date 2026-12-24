package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"share-go/internal/cache"
	"share-go/internal/model"
)

func performAuthRequest(r http.Handler, path, remoteAddr, body string) (*httptest.ResponseRecorder, map[string]interface{}) {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var parsed map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &parsed)
	return rec, parsed
}

func TestAuthRateLimitBlocksAfterThreeFailures(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := cache.NewAuthLimiter(3, time.Hour, time.Hour)
	handled := 0
	r := gin.New()
	r.POST("/login", AuthRateLimit(limiter, false), func(c *gin.Context) {
		handled++
		blocked := MarkAuthFailure(c, limiter)
		c.JSON(200, model.OkWithCode(400, AuthFailureMessage("账号或密码错误", blocked)))
	})

	ip := "10.0.0.9:12345"
	for i := 1; i <= 3; i++ {
		rec, body := performAuthRequest(r, "/login", ip, `{"username":"a","password":"b"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("第 %d 次失败应返回 HTTP 200，实际 %d", i, rec.Code)
		}
		if body["status"].(float64) != 400 {
			t.Fatalf("第 %d 次失败 status 应为 400，实际 %v", i, body["status"])
		}
		msg, _ := body["message"].(string)
		if !strings.Contains(msg, "账号或密码错误") {
			t.Fatalf("第 %d 次失败提示缺少原始错误: %q", i, msg)
		}
		if i < 3 && strings.Contains(msg, "禁止访问") {
			t.Fatalf("第 %d 次失败不应提示封禁: %q", i, msg)
		}
		if i == 3 && !strings.Contains(msg, "禁止访问 1 小时") {
			t.Fatalf("第 3 次失败应提示已禁止访问: %q", msg)
		}
	}
	if handled != 3 {
		t.Fatalf("前三次请求都应进入 handler，实际 %d", handled)
	}

	// 第 4 次请求在中间件被拦截，不再进入 handler
	rec, body := performAuthRequest(r, "/login", ip, `{"username":"a","password":"b"}`)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("封禁期内应返回 HTTP 429，实际 %d", rec.Code)
	}
	if body["status"].(float64) != 429 {
		t.Fatalf("封禁响应 status 应为 429，实际 %v", body["status"])
	}
	msg, _ := body["message"].(string)
	if !strings.Contains(msg, "分钟后再试") {
		t.Fatalf("封禁提示应包含剩余分钟数: %q", msg)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatalf("封禁响应应带 Retry-After 头")
	}
	if handled != 3 {
		t.Fatalf("封禁期内不应进入 handler，实际调用 %d 次", handled)
	}

	// 其他 IP 不受影响
	rec, _ = performAuthRequest(r, "/login", "10.0.0.10:12345", `{"username":"a","password":"b"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("其他 IP 应正常进入 handler，实际 HTTP %d", rec.Code)
	}
	if handled != 4 {
		t.Fatalf("其他 IP 应进入 handler 一次，实际 %d", handled)
	}
}

func TestAuthRateLimitSuccessResetsFailures(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := cache.NewAuthLimiter(3, time.Hour, time.Hour)
	shouldFail := true
	r := gin.New()
	r.POST("/login", AuthRateLimit(limiter, false), func(c *gin.Context) {
		if shouldFail {
			MarkAuthFailure(c, limiter)
			c.JSON(200, model.OkWithCode(400, "账号或密码错误"))
			return
		}
		MarkAuthSuccess(c, limiter)
		c.JSON(200, model.Ok())
	})

	ip := "10.0.0.11:12345"
	performAuthRequest(r, "/login", ip, `{}`)
	performAuthRequest(r, "/login", ip, `{}`)
	shouldFail = false
	rec, _ := performAuthRequest(r, "/login", ip, `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("成功请求应返回 HTTP 200，实际 %d", rec.Code)
	}
	shouldFail = true
	// 成功后计数清零，再失败两次不应被封禁
	for i := 1; i <= 2; i++ {
		rec, _ = performAuthRequest(r, "/login", ip, `{}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("清零后第 %d 次失败不应被拦截，实际 HTTP %d", i, rec.Code)
		}
	}
}

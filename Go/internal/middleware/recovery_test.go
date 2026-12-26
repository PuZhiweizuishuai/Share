package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestRecoveryHidesPanicDetails panic 详情只进服务端日志，对外返回 500 通用错误
func TestRecoveryHidesPanicDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Recovery())
	r.GET("/boom", func(c *gin.Context) {
		panic("secret-internal-detail: nil DB pointer at 0xdeadbeef")
	})

	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected HTTP 500, got %d", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "secret-internal-detail") || strings.Contains(body, "0xdeadbeef") {
		t.Fatalf("panic details leaked to client: %s", body)
	}
	if !strings.Contains(body, "服务内部错误") {
		t.Fatalf("expected generic error message, got %s", body)
	}
}
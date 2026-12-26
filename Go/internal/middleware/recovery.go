package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"share-go/internal/model"
)

// Recovery panic 恢复：堆栈与 panic 详情只记录到服务端日志，
// 对外统一返回 500 通用错误，避免泄露内部实现细节（路径、SQL、指针地址等）。
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.Printf("[ERROR] [Recovery] panic recovered: %v\nmethod=%s path=%s\n%s",
			recovered, c.Request.Method, c.Request.URL.Path, debug.Stack())
		c.AbortWithStatusJSON(http.StatusInternalServerError,
			model.OkWithCode(500, "服务内部错误，请稍后重试"))
	})
}
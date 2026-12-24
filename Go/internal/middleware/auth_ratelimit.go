package middleware

import (
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"share-go/internal/cache"
	"share-go/internal/model"
	"share-go/internal/utils"
)

// CtxAuthIPKey 中间件存入 gin.Context 的客户端 IP 键，供 handler 记录失败 / 成功
const CtxAuthIPKey = "share.auth.client.ip"

// AuthBlockedStatus 登录 / 注册接口 IP 被封禁时返回的 HTTP 状态码
const AuthBlockedStatus = http.StatusTooManyRequests

// AuthRateLimit 登录 / 注册接口基于 IP 的失败限流中间件：
//   - 进入 handler 前检查 IP 是否因失败次数超限被封禁，封禁期内直接返回 429；
//   - 未封禁时把客户端 IP 写入上下文，handler 通过 MarkAuthFailure / MarkAuthSuccess 上报结果。
//
// 同一 IP 在统计窗口内失败达到阈值后封禁一小时（阈值与时长由 cache.AuthLimiter 控制）。
func AuthRateLimit(limiter *cache.AuthLimiter, isProxy bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := utils.GetIpAddr(c.Request, isProxy)
		if blocked, remaining := limiter.Blocked(ip); blocked {
			retryAfter := int(math.Ceil(remaining.Seconds()))
			if retryAfter < 1 {
				retryAfter = 1
			}
			minutes := (retryAfter + 59) / 60
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.AbortWithStatusJSON(AuthBlockedStatus,
				model.OkWithCode(AuthBlockedStatus, fmt.Sprintf("失败次数过多，请 %d 分钟后再试", minutes)))
			return
		}
		c.Set(CtxAuthIPKey, ip)
		c.Next()
	}
}

// MarkAuthFailure 记录一次登录 / 注册失败，返回本次失败是否触发封禁。
func MarkAuthFailure(c *gin.Context, limiter *cache.AuthLimiter) bool {
	ip := authClientIP(c)
	if ip == "" || limiter == nil {
		return false
	}
	return limiter.Fail(ip)
}

// MarkAuthSuccess 登录 / 注册成功后清零该 IP 的失败计数。
func MarkAuthSuccess(c *gin.Context, limiter *cache.AuthLimiter) {
	ip := authClientIP(c)
	if ip == "" || limiter == nil {
		return
	}
	limiter.Reset(ip)
}

// AuthFailureMessage 生成失败提示；本次失败触发封禁时附带封禁说明。
func AuthFailureMessage(base string, blocked bool) string {
	if !blocked {
		return base
	}
	if base == "" {
		return "失败次数过多，当前 IP 已被禁止访问 1 小时"
	}
	return base + "，失败次数过多，当前 IP 已被禁止访问 1 小时"
}

func authClientIP(c *gin.Context) string {
	v, ok := c.Get(CtxAuthIPKey)
	if !ok {
		return ""
	}
	ip, _ := v.(string)
	return ip
}

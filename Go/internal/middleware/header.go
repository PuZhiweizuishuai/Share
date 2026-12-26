package middleware

import "github.com/gin-gonic/gin"

// contentSecurityPolicy 兼容现有前端的 CSP：
//   - index.html 含内联浏览器版本检测脚本与 onload 属性，script/style 暂保留 'unsafe-inline'
//     （收紧需先移除内联脚本，属独立的 XSS 加固项）；
//   - 字体走 fonts.font.im / fonts.gstatic.font.im CDN；
//   - connect/img/media 允许外部 http(s)：AI 接口直连与分享正文中的外链图片/媒体。
const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline' https://fonts.font.im; " +
	"font-src 'self' data: https://fonts.gstatic.font.im; " +
	"img-src 'self' data: blob: https: http:; " +
	"media-src 'self' blob: data: https: http:; " +
	"connect-src 'self' https: http:; " +
	"object-src 'self'; " +
	"frame-ancestors 'self'; " +
	"base-uri 'self'; " +
	"form-action 'self'"

// Header 安全响应头：防点击劫持、MIME 嗅探、Referrer 泄露，并下发兼容型 CSP
func Header() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", "SAMEORIGIN")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", contentSecurityPolicy)
		c.Next()
	}
}
package middleware

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"share-go/internal/model"
)

// AuthContext 全局认证上下文中间件：
// 每次请求若携带登录 session，则从数据库重新加载最新用户信息（角色变更、账号被删除立即生效）。
func AuthContext(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if db == nil {
			c.Next()
			return
		}
		sess := sessions.Default(c)
		v := sess.Get(SessionLoginUser)
		if v == nil {
			c.Next()
			return
		}
		sessionUser, ok := v.(*model.User)
		if !ok || sessionUser == nil {
			c.Next()
			return
		}
		var fresh model.User
		if err := db.First(&fresh, sessionUser.ID).Error; err != nil {
			// 用户已被删除：清理失效 session，视为未登录
			sess.Delete(SessionLoginUser)
			_ = sess.Save()
			c.Next()
			return
		}
		fresh.Password = ""
		fresh.OldPassword = ""
		fresh.NewUsername = ""
		if fresh.Role == "" {
			fresh.Role = model.UserRoleUser
		}
		c.Set(ContextLoginUser, &fresh)
		c.Next()
	}
}

// Login 对齐 Spring LoginInterceptor：仅检查 session 是否登录（AuthContext 已完成数据库校验）
func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		if CurrentUser(c) != nil {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(401, model.OkWithCode(0, "no login!"))
	}
}

// Admin 管理员权限校验：必须已登录且角色为管理员
func Admin() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := CurrentUser(c)
		if u == nil {
			c.AbortWithStatusJSON(401, model.OkWithCode(0, "no login!"))
			return
		}
		if !u.IsAdmin() {
			c.AbortWithStatusJSON(403, model.OkWithCode(403, "需要管理员权限"))
			return
		}
		c.Next()
	}
}

// CurrentUser 从上下文取当前登录用户（AuthContext 已刷新），未登录返回 nil
func CurrentUser(c *gin.Context) *model.User {
	if v, exists := c.Get(ContextLoginUser); exists {
		if u, ok := v.(*model.User); ok && u != nil {
			return u
		}
	}
	sess := sessions.Default(c)
	if u := sess.Get(SessionLoginUser); u != nil {
		if user, ok := u.(*model.User); ok && user != nil {
			return user
		}
	}
	return nil
}

// ClientIP 从上下文取客户端 IP
func ClientIP(c *gin.Context) string {
	if v, exists := c.Get(ContextClientIP); exists {
		if ip, ok := v.(string); ok {
			return ip
		}
	}
	return ""
}

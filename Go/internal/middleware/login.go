package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"share-go/internal/model"
)

// userCacheTTL 登录用户信息的进程内缓存时长：
// 避免每个请求都查库刷新用户，角色变更 / 账号删除 / 会话版本失效在 TTL 内近实时生效。
const userCacheTTL = 5 * time.Second

type cachedUser struct {
	user    model.User
	expires time.Time
}

var userCache sync.Map // userID -> cachedUser

// InvalidateUserCache 用户信息变更（改密、角色调整、删除）后主动失效缓存，使变更立即生效
func InvalidateUserCache(userID int64) {
	userCache.Delete(userID)
}

// AuthContext 全局认证上下文中间件：
// 携带登录 session 的请求按 TTL 缓存刷新用户信息（角色变更、账号删除近实时生效），
// 并比对会话版本号：修改密码 / 管理员重置密码后，该用户旧会话全部失效。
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
		fresh, found := loadFreshUser(db, sessionUser.ID)
		if !found {
			// 用户已被删除：清理失效 session 与缓存，视为未登录
			InvalidateUserCache(sessionUser.ID)
			sess.Delete(SessionLoginUser)
			_ = sess.Save()
			c.Next()
			return
		}
		if fresh.SessionVersion != sessionUser.SessionVersion {
			// 密码已修改 / 被重置：旧会话失效
			sess.Delete(SessionLoginUser)
			_ = sess.Save()
			c.Next()
			return
		}
		c.Set(ContextLoginUser, fresh)
		c.Next()
	}
}

// loadFreshUser 按 TTL 缓存读取最新用户信息（已清除敏感字段）
func loadFreshUser(db *gorm.DB, id int64) (*model.User, bool) {
	if v, ok := userCache.Load(id); ok {
		if cu, ok := v.(cachedUser); ok && time.Now().Before(cu.expires) {
			u := cu.user
			return &u, true
		}
	}
	var fresh model.User
	if err := db.First(&fresh, id).Error; err != nil {
		return nil, false
	}
	fresh.Password = ""
	fresh.OldPassword = ""
	fresh.NewUsername = ""
	if fresh.Role == "" {
		fresh.Role = model.UserRoleUser
	}
	userCache.Store(id, cachedUser{user: fresh, expires: time.Now().Add(userCacheTTL)})
	u := fresh
	return &u, true
}

// SessionOptions 会话 Cookie 选项：HttpOnly + SameSite=Lax + 7 天有效期；
// 检测到 HTTPS（直连 TLS 或可信代理的 X-Forwarded-Proto）时追加 Secure。
func SessionOptions(c *gin.Context, isProxy bool) sessions.Options {
	secure := c.Request.TLS != nil
	if !secure && isProxy && strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
		secure = true
	}
	return sessions.Options{
		Path:     "/",
		HttpOnly: true,
		MaxAge:   7 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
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
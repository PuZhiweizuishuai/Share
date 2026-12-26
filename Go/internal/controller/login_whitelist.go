package controller

import (
	"io"
	"log"
	"net"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"share-go/internal/cache"
	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
	"share-go/internal/utils"
)

// LoginController 对齐 Spring LoginAndWhitelistController
type LoginController struct {
	IpCache       *cache.IpCache
	UserService   *service.UserService
	AuthLimiter   *cache.AuthLimiter
	SearchIp      func(string) string
	OpenIpAddress bool
	IsProxy       bool
}

// GetIp GET /api/ip
func (l *LoginController) GetIp(c *gin.Context) {
	ip := utils.GetIpAddr(c.Request, l.IsProxy)
	m := map[string]string{"ip": ip}
	if l.OpenIpAddress {
		if l.SearchIp != nil {
			if addr := l.SearchIp(ip); addr != "" {
				m["address"] = addr
			} else {
				m["address"] = "未查询到具体地理位置！"
			}
		}
	}
	c.JSON(200, model.Ok().Put("data", m))
}

// LoginCheck GET /api/login/check
func (l *LoginController) LoginCheck(c *gin.Context) {
	// 附带当前 IP 是否在白名单内：前端据此决定未登录访客是否展示上传 / 新建文件夹等写操作入口
	ip := utils.GetIpAddr(c.Request, l.IsProxy)
	_, ipWhitelisted := l.IpCache.Get(ip)
	if u := middleware.CurrentUser(c); u != nil {
		c.JSON(200, model.Ok().Put("data", u).Put("ipWhitelisted", ipWhitelisted))
		return
	}
	c.JSON(200, model.OkWithCode(0, "no login!").Put("ipWhitelisted", ipWhitelisted))
}

// Login POST /api/login
// 登录失败按 IP 计数（与注册共用同一限流器），失败次数超限后该 IP 被禁止访问一小时。
func (l *LoginController) Login(c *gin.Context) {
	var u model.User
	if err := c.ShouldBindJSON(&u); err != nil {
		blocked := middleware.MarkAuthFailure(c, l.AuthLimiter)
		c.JSON(200, model.OkWithCode(400, middleware.AuthFailureMessage("请求格式错误", blocked)))
		return
	}
	login, err := l.UserService.Login(&u)
	if err != nil {
		// 服务内部异常不计入 IP 失败次数，避免系统故障时误封正常用户
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	if login != nil {
		middleware.MarkAuthSuccess(c, l.AuthLimiter)
		// 登录成功重生成会话：清空旧会话内容后签发全新 Cookie，
		// 防止会话固定攻击（旧 Cookie 不含登录态，立即失效）
		sess := sessions.Default(c)
		sess.Clear()
		sess.Options(middleware.SessionOptions(c, l.IsProxy))
		sess.Set(middleware.SessionLoginUser, login)
		_ = sess.Save()
		c.JSON(200, model.Ok().Put("data", login))
		return
	}
	blocked := middleware.MarkAuthFailure(c, l.AuthLimiter)
	c.JSON(200, model.OkWithCode(400, middleware.AuthFailureMessage("账号或密码错误", blocked)))
}

// Logout POST /api/logout 退出登录
func (l *LoginController) Logout(c *gin.Context) {
	sess := sessions.Default(c)
	sess.Delete(middleware.SessionLoginUser)
	_ = sess.Save()
	c.JSON(200, model.Ok())
}

// AddWhitelist POST /api/admin/whitelist/add （body 为 JSON 字符串 IP）
func (l *LoginController) AddWhitelist(c *gin.Context) {
	user := middleware.CurrentUser(c)
	if user == nil {
		c.JSON(200, model.OkWithCode(401, "no power!"))
		return
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 4096))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, "请求格式错误"))
		return
	}
	ip := strings.TrimSpace(strings.ReplaceAll(string(body), "\"", ""))
	if net.ParseIP(ip) == nil {
		c.JSON(200, model.OkWithCode(400, "IP 地址格式不正确"))
		return
	}
	if err := l.IpCache.SaveIp(ip, user.Username); err != nil {
		log.Printf("[ERROR] [AddWhitelist] ip=%s err=%v", ip, err)
		c.JSON(200, model.OkWithCode(500, "保存白名单失败"))
		return
	}
	log.Printf("[INFO] [AddWhitelist] operator=%s ip=%s", user.Username, ip)
	c.JSON(200, model.Ok())
}

// DeleteWhitelist POST /api/admin/whitelist/delete
func (l *LoginController) DeleteWhitelist(c *gin.Context) {
	var ip model.IpData
	if err := c.ShouldBindJSON(&ip); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求格式错误"))
		return
	}
	if strings.TrimSpace(ip.Ip) == "" {
		c.JSON(200, model.OkWithCode(400, "IP 地址不能为空"))
		return
	}
	if err := l.IpCache.DeleteIp(ip); err != nil {
		log.Printf("[ERROR] [DeleteWhitelist] ip=%s err=%v", ip.Ip, err)
		c.JSON(200, model.OkWithCode(500, "删除白名单失败"))
		return
	}
	c.JSON(200, model.Ok())
}

// GetWhitelist GET /api/admin/whitelist
func (l *LoginController) GetWhitelist(c *gin.Context) {
	c.JSON(200, model.Ok().Put("data", l.IpCache.All()))
}

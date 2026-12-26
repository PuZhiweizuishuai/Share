package controller

import (
	"log"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"share-go/internal/cache"
	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
)

// UserController 用户注册、管理员账号管理与个人密码修改接口
type UserController struct {
	Service     *service.UserService
	AuthLimiter *cache.AuthLimiter
}

type registerReq struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type adminUserCreateReq struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type adminUserUpdateReq struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

type adminUserDeleteReq struct {
	ID int64 `json:"id"`
}

type registrationReq struct {
	Enabled bool `json:"enabled"`
}

type changePasswordReq struct {
	OldPassword string `json:"oldPassword"`
	Password    string `json:"password"`
	NewUsername string `json:"newUsername"`
}

// RegisterConfig GET /api/register/config （公开）返回是否开放注册
func (u *UserController) RegisterConfig(c *gin.Context) {
	enabled, err := u.Service.RegistrationEnabled()
	if err != nil {
		log.Printf("[ERROR] [RegisterConfig] err=%v", err)
		c.JSON(200, model.OkWithCode(500, "获取注册配置失败"))
		return
	}
	c.JSON(200, model.Ok().Put("data", gin.H{"registerEnabled": enabled}))
}

// Register POST /api/register （公开）用户自助注册
// 注册失败按 IP 计数（与登录共用同一限流器），失败次数超限后该 IP 被禁止访问一小时。
func (u *UserController) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		blocked := middleware.MarkAuthFailure(c, u.AuthLimiter)
		c.JSON(200, model.OkWithCode(400, middleware.AuthFailureMessage("请求参数格式错误", blocked)))
		return
	}
	user, err := u.Service.Register(req.Email, req.Username, req.Password)
	if err != nil {
		blocked := middleware.MarkAuthFailure(c, u.AuthLimiter)
		c.JSON(200, model.OkWithCode(400, middleware.AuthFailureMessage(err.Error(), blocked)))
		return
	}
	middleware.MarkAuthSuccess(c, u.AuthLimiter)
	log.Printf("[INFO] [Register] username=%s email=%s success", user.Username, user.Email)
	c.JSON(200, model.Ok().Put("data", user))
}

// GetRegistration GET /api/admin/registration
func (u *UserController) GetRegistration(c *gin.Context) {
	enabled, err := u.Service.RegistrationEnabled()
	if err != nil {
		c.JSON(200, model.OkWithCode(500, "获取注册配置失败"))
		return
	}
	c.JSON(200, model.Ok().Put("data", gin.H{"enabled": enabled}))
}

// SetRegistration POST /api/admin/registration
func (u *UserController) SetRegistration(c *gin.Context) {
	var req registrationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	if err := u.Service.SetRegistrationEnabled(req.Enabled); err != nil {
		c.JSON(200, model.OkWithCode(500, "保存注册配置失败"))
		return
	}
	operator := middleware.CurrentUser(c)
	log.Printf("[INFO] [SetRegistration] admin=%s enabled=%v", operatorUsername(operator), req.Enabled)
	c.JSON(200, model.Ok().Put("data", gin.H{"registerEnabled": req.Enabled}))
}

// ListUsers GET /api/admin/users
func (u *UserController) ListUsers(c *gin.Context) {
	users, err := u.Service.ListUsers()
	if err != nil {
		c.JSON(200, model.OkWithCode(500, "获取用户列表失败"))
		return
	}
	c.JSON(200, model.Ok().Put("data", users))
}

// CreateUser POST /api/admin/users/create
func (u *UserController) CreateUser(c *gin.Context) {
	var req adminUserCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	user, err := u.Service.CreateUserByAdmin(req.Username, req.Email, req.Password, req.Role)
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	log.Printf("[INFO] [CreateUser] operator=%s username=%s role=%s", operatorUsername(middleware.CurrentUser(c)), user.Username, user.Role)
	c.JSON(200, model.Ok().Put("data", user))
}

// UpdateUser POST /api/admin/users/update
func (u *UserController) UpdateUser(c *gin.Context) {
	var req adminUserUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	user, err := u.Service.UpdateUserByAdmin(req.ID, req.Email, req.Role, req.Password)
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	log.Printf("[INFO] [UpdateUser] operator=%s target=%d username=%s role=%s", operatorUsername(middleware.CurrentUser(c)), user.ID, user.Username, user.Role)
	c.JSON(200, model.Ok().Put("data", user))
}

// DeleteUser POST /api/admin/users/delete
func (u *UserController) DeleteUser(c *gin.Context) {
	var req adminUserDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	operator := middleware.CurrentUser(c)
	if err := u.Service.DeleteUser(req.ID, operator.ID); err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	log.Printf("[INFO] [DeleteUser] operator=%s target=%d", operatorUsername(operator), req.ID)
	c.JSON(200, model.Ok())
}

// ChangePassword POST /api/user/change/password 当前登录用户修改自己的密码
func (u *UserController) ChangePassword(c *gin.Context) {
	current := middleware.CurrentUser(c)
	if current == nil {
		c.JSON(200, model.OkWithCode(401, "请先登录"))
		return
	}
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求格式错误"))
		return
	}
	updated, err := u.Service.ChangePassword(current.ID, req.OldPassword, req.Password, req.NewUsername)
	if err != nil {
		// 旧密码错误计入 IP 失败限流，防止持有会话者暴力猜测旧密码
		if strings.Contains(err.Error(), "旧密码不正确") {
			blocked := middleware.MarkAuthFailure(c, u.AuthLimiter)
			c.JSON(200, model.OkWithCode(400, middleware.AuthFailureMessage(err.Error(), blocked)))
			return
		}
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	middleware.MarkAuthSuccess(c, u.AuthLimiter)
	sess := sessions.Default(c)
	sess.Delete(middleware.SessionLoginUser)
	_ = sess.Save()
	c.JSON(200, model.Ok().Put("data", updated))
}

func operatorUsername(user *model.User) string {
	if user == nil {
		return ""
	}
	return user.Username
}

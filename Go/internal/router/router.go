package router

import (
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	"github.com/gin-gonic/gin"
	"io/fs"

	"share-go/internal/assets"
	"share-go/internal/cache"
	"share-go/internal/config"
	"share-go/internal/controller"
	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
	"share-go/internal/utils"
)

// Deps 路由依赖，由 main.go 装配后传入
type Deps struct {
	Config        *config.Config
	IpCache       *cache.IpCache
	TagCache      *cache.TagCache
	AiConfigCache *cache.AiConfigCache
	AuthLimiter   *cache.AuthLimiter
	PublicLimiter *cache.Limiter
	IpSearcher    *utils.IpSearcher
	IsProxy       bool
	OpenIpAddr    bool

	UserService     *service.UserService
	ShareService    *service.ShareService
	FileService     *service.FileService
	PublicShareSvc  *service.PublicShareService
	ViewCountSvc    *service.ViewCountService
	MoveService     *service.MoveService
	FolderService   *service.FolderService
	FileTagService  *service.FileTagService
	ShareTagService *service.ShareTagService
}

// New 构建 gin 引擎，注册全部路由与中间件，对齐 Spring WebConfig 拦截器与各 Controller
func New(d *Deps) *gin.Engine {
	r := gin.New()
	// 全局中间件：panic 恢复 + X-Frame-Options + session
	r.Use(middleware.Recovery())
	r.Use(middleware.Header())

	store := memstore.NewStore([]byte(utils.NewUUID()))
	store.Options(sessions.Options{Path: "/", HttpOnly: true, MaxAge: 0, SameSite: http.SameSiteLaxMode})
	r.Use(sessions.Sessions(d.Config.Session.CookieName, store))
	// 全局刷新登录态：会话用户每次从数据库校验（账号删除、角色变更立即生效）
	r.Use(middleware.AuthContext(d.UserService.DB))
	r.Use(middleware.Csrf())

	// 构造控制器
	testCtrl := &controller.TestController{}
	loginCtrl := &controller.LoginController{
		IpCache:       d.IpCache,
		UserService:   d.UserService,
		AuthLimiter:   d.AuthLimiter,
		SearchIp:      nil,
		OpenIpAddress: d.OpenIpAddr,
		IsProxy:       d.IsProxy,
	}
	if d.IpSearcher != nil {
		loginCtrl.SearchIp = d.IpSearcher.Search
	}
	userCtrl := &controller.UserController{Service: d.UserService, AuthLimiter: d.AuthLimiter}
	shareCtrl := &controller.ShareController{ShareService: d.ShareService}
	fileCtrl := &controller.FileController{FileService: d.FileService, IpCache: d.IpCache, IsProxy: d.IsProxy}
	tagCtrl := &controller.TagController{Cache: d.TagCache}
	folderCtrl := &controller.FolderController{Service: d.FolderService}
	fileTagCtrl := &controller.FileTagController{Service: d.FileTagService}
	shareTagCtrl := &controller.ShareTagController{Service: d.ShareTagService}
	viewCtrl := &controller.ViewCountController{Service: d.ViewCountSvc}
	moveCtrl := &controller.MoveController{DB: nil, MoveService: d.MoveService}
	pubShareCtrl := &controller.PublicShareController{Service: d.PublicShareSvc, IsProxy: d.IsProxy}
	aiCtrl := &controller.AiController{
		Cache:     d.AiConfigCache,
		ViewCount: d.ViewCountSvc,
		IsProxy:   d.IsProxy,
	}

	// ===== 公开接口（不经过 SecurityInterceptor）=====
	// 对齐 Spring excludePathPatterns: /api/login, /api/ip, /api/upload/disk,
	// /api/upload/file/**, /api/public/**, /api/login/check, /api/ai/config, /api/ai/check
	pub := r.Group("/api")
	{
		pub.GET("/test", testCtrl.Name)
		pub.GET("/ip", loginCtrl.GetIp)
		// 登录与注册共用基于 IP 的失败限流：失败 3 次后该 IP 被禁止访问这两个接口 1 小时
		authLimit := middleware.AuthRateLimit(d.AuthLimiter, d.IsProxy)
		pub.GET("/login/check", loginCtrl.LoginCheck)
		pub.POST("/login", authLimit, loginCtrl.Login)
		pub.POST("/logout", loginCtrl.Logout)
		// 用户注册（公开），接口限流防止批量注册
		pub.GET("/register/config", userCtrl.RegisterConfig)
		registerGroup := pub.Group("/register", middleware.RateLimit(d.PublicLimiter, d.IsProxy), authLimit)
		{
			registerGroup.POST("", userCtrl.Register)
		}
		pub.GET("/upload/disk", fileCtrl.DiskMessage)
		// 文件下载 /api/upload/file/:date/*filename，对齐 {date}/{filename:.+}
		pub.GET("/upload/file/:date/*filename", fileCtrl.Get)
		// AI 公开接口
		pub.POST("/ai/config", aiCtrl.GetAiConfig)
		pub.GET("/ai/check", aiCtrl.CheckAiPower)
		// 公开分享：限流，阻止提取码暴力破解与匿名刷接口
		pubShare := pub.Group("/public", middleware.RateLimit(d.PublicLimiter, d.IsProxy))
		{
			pubShare.POST("/share", pubShareCtrl.CreatePublicShare)
			pubShare.POST("/file", pubShareCtrl.CreatePublicFile)
			pubShare.POST("/share/cancel", pubShareCtrl.CancelPublicShare)
			pubShare.POST("/file/cancel", pubShareCtrl.CancelPublicFile)
			pubShare.POST("/share/get", pubShareCtrl.GetShare)
			pubShare.POST("/file/get", pubShareCtrl.GetFile)
			pubShare.GET("/share/check", pubShareCtrl.CheckShare)
			pubShare.GET("/file/check", pubShareCtrl.CheckFile)
		}
	}

	// ===== Security 拦截接口（IP 白名单或登录）=====
	sec := r.Group("/api", middleware.Security(d.IpCache, d.IsProxy))
	{
		sec.GET("/share/list", shareCtrl.List)
		sec.POST("/share/save", shareCtrl.Save)
		sec.POST("/share/delete", shareCtrl.Delete)
		sec.POST("/share/update", shareCtrl.Update)
		// 文本分享标签（查询标签允许白名单访客用于筛选，管理操作必须登录）
		sec.GET("/share/tags", shareTagCtrl.List)
		shareTagWrite := sec.Group("", middleware.Login())
		{
			shareTagWrite.POST("/share/tags/create", shareTagCtrl.Create)
			shareTagWrite.POST("/share/tags/update", shareTagCtrl.Update)
			shareTagWrite.DELETE("/share/tags/delete", shareTagCtrl.Delete)
			shareTagWrite.POST("/share/tags/apply", shareTagCtrl.Apply)
		}

		sec.POST("/upload/setting/filemax", fileCtrl.UploadFileMax)
		sec.POST("/upload", fileCtrl.Upload)
		sec.GET("/file/list", fileCtrl.LoadAll)
		sec.DELETE("/file/delete", fileCtrl.Delete)
		sec.POST("/file/rename", fileCtrl.Rename)
		// 文件管理：批量操作
		sec.POST("/file/batch/delete", fileCtrl.BatchDelete)
		sec.POST("/file/batch/move", fileCtrl.BatchMove)
		// 文件管理：文件夹
		sec.GET("/folder/list", folderCtrl.List)
		sec.GET("/folder/tree", folderCtrl.Tree)
		sec.POST("/folder/create", folderCtrl.Create)
		sec.POST("/folder/rename", folderCtrl.Rename)
		sec.POST("/folder/move", folderCtrl.Move)
		sec.DELETE("/folder/delete", folderCtrl.Delete)
		// 文件管理：文件标签（查询标签允许白名单访客用于筛选，管理操作必须登录）
		sec.GET("/file/tags", fileTagCtrl.List)
		tagWrite := sec.Group("", middleware.Login())
		{
			tagWrite.POST("/file/tags/create", fileTagCtrl.Create)
			tagWrite.POST("/file/tags/update", fileTagCtrl.Update)
			tagWrite.DELETE("/file/tags/delete", fileTagCtrl.Delete)
			tagWrite.POST("/file/tags/apply", fileTagCtrl.Apply)
		}

		sec.GET("/tag/list", tagCtrl.GetTagList)
		sec.POST("/tag/save", tagCtrl.Save)

		// ===== 登录用户自有接口（普通用户与管理员均可用）=====
		userGroup := sec.Group("/user", middleware.Login())
		{
			userGroup.POST("/change/password", userCtrl.ChangePassword)
		}

		// ===== 已共享管理接口（必须登录）=====
		sharedLogin := sec.Group("/shared", middleware.Login())
		{
			sharedLogin.GET("/share/list", shareCtrl.ListPublic)
			sharedLogin.GET("/file/list", fileCtrl.ListPublic)
		}

		// ===== 管理员接口（必须登录且角色为管理员）=====
		admin := sec.Group("/admin", middleware.Login(), middleware.Admin())
		{
			// 用户管理
			admin.GET("/users", userCtrl.ListUsers)
			admin.POST("/users/create", userCtrl.CreateUser)
			admin.POST("/users/update", userCtrl.UpdateUser)
			admin.POST("/users/delete", userCtrl.DeleteUser)
			admin.GET("/registration", userCtrl.GetRegistration)
			admin.POST("/registration", userCtrl.SetRegistration)
			// 白名单管理
			admin.POST("/whitelist/add", loginCtrl.AddWhitelist)
			admin.POST("/whitelist/delete", loginCtrl.DeleteWhitelist)
			admin.GET("/whitelist", loginCtrl.GetWhitelist)
			admin.GET("/viewlog/list", viewCtrl.GetViewCountLog)
			// 数据迁移
			admin.GET("/move/share", moveCtrl.MoveShare)
			admin.GET("/move/file", moveCtrl.MoveFile)
			admin.POST("/move/share/save", moveCtrl.SaveShare)
			admin.POST("/move/file/save", moveCtrl.SaveFile)
			admin.GET("/move/all", moveCtrl.MoveAll)
			admin.POST("/move/all/save", moveCtrl.SaveAll)
			// AI 配置管理
			admin.POST("/ai/save", aiCtrl.SetAiConfig)
			admin.POST("/ai/invitation", aiCtrl.CreateAiInvitationCode)
			admin.GET("/ai/invitation/list", aiCtrl.ListAiInvitationCode)
			admin.POST("/ai/invitation/delete", aiCtrl.DeleteAiInvitationCode)
		}
	}

	// ===== 前端静态资源（内嵌 web/dist）=====
	registerStatic(r)

	return r
}

// registerStatic 注册前端静态资源与 SPA 回退，对齐 Spring 404→/index.html 行为。
// 全部通过 NoRoute 处理：/api/* 返回 JSON 404，存在的静态文件直接服务，其余回退 index.html。
func registerStatic(r *gin.Engine) {
	webFS, err := fs.Sub(assets.WebFS, "web")
	if err != nil {
		r.NoRoute(func(c *gin.Context) {
			c.JSON(http.StatusNotFound, model.OkWithCode(404, "前端资源未内嵌，请先运行构建脚本"))
		})
		return
	}

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		// API 未匹配路由返回 JSON 404
		if strings.HasPrefix(path, "/api/") {
			c.JSON(http.StatusNotFound, model.OkWithCode(404, "no such route"))
			return
		}
		// 尝试从内嵌前端资源服务对应文件（/assets/*, /emoji/*, /favicon.ico, /move.html …）
		name := strings.TrimPrefix(path, "/")
		if name != "" {
			if f, err := webFS.Open(name); err == nil {
				stat, sErr := f.Stat()
				f.Close()
				if sErr == nil && !stat.IsDir() {
					http.ServeFileFS(c.Writer, c.Request, webFS, name)
					return
				}
			}
		}
		// SPA 回退到 index.html，对齐 Spring ErrorPage(404, "/index.html")
		http.ServeFileFS(c.Writer, c.Request, webFS, "index.html")
	})
}

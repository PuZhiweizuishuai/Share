package controller

import (
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"share-go/internal/cache"
	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
	"share-go/internal/utils"
)

// FileController 对齐 Spring FileController
type FileController struct {
	FileService *service.FileService
	IpCache     *cache.IpCache
	IsProxy     bool
}

// actor 返回当前请求的操作者标识：已登录返回用户名，未登录用户名为空；同时返回客户端 IP
func (f *FileController) actor(c *gin.Context) (username, ip string) {
	ip = utils.GetIpAddr(c.Request, f.IsProxy)
	if user := middleware.CurrentUser(c); user != nil {
		username = user.Username
	}
	return
}

// DiskMessage GET /api/upload/disk
func (f *FileController) DiskMessage(c *gin.Context) {
	dm, err := f.FileService.DiskMessage()
	if err != nil {
		log.Printf("[ERROR] [DiskMessage] %v", err)
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	// 隐私保护：未登录且非白名单 IP 的访客不返回磁盘已用/剩余空间
	if !middleware.Trusted(c, f.IpCache, f.IsProxy) {
		log.Printf("[INFO] [DiskMessage] guest ip=%s, hide disk usage", utils.GetIpAddr(c.Request, f.IsProxy))
		dm.UserDisk = new(int64)
		dm.AvailableDisk = new(int64)
	}
	c.JSON(200, model.Ok().Put("data", dm))
}

// UploadFileMax POST /api/upload/setting/filemax?type=
func (f *FileController) UploadFileMax(c *gin.Context) {
	var body model.DiskMessage
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(200, model.OkWithMessage("提交数据错误，请检查后重试！"))
		return
	}
	typ := c.Query("type")
	ip := utils.GetIpAddr(c.Request, f.IsProxy)
	disked, err := f.FileService.DiskMessage()
	if err != nil {
		log.Printf("[ERROR] [UploadFileMax] ip=%s %v", ip, err)
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	user := middleware.CurrentUser(c)
	username := ""
	if user != nil {
		username = user.Username
	}
	if typ == "setting" {
		disked.EditType = body.EditType
		msg := f.FileService.UploadFileMax(disked)
		log.Printf("[INFO] [UploadFileMax] user=%s ip=%s type=setting result=%s", username, ip, msg)
		c.JSON(200, model.OkWithMessage(msg))
		return
	}
	if user != nil && user.IsAdmin() {
		disked.UploadFileMax = body.UploadFileMax
		msg := f.FileService.UploadFileMax(disked)
		log.Printf("[INFO] [UploadFileMax] user=%s ip=%s type=filemax result=%s", username, ip, msg)
		c.JSON(200, model.OkWithMessage(msg))
		return
	}
	log.Printf("[WARN] [UploadFileMax] user=%s ip=%s no permission or no-op", username, ip)
	c.JSON(200, model.Ok().Put("data", disked))
}

// Upload POST /api/upload （multipart files[]，type 默认 0，folderId 默认 0 根目录）
func (f *FileController) Upload(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		log.Printf("[WARN] [Upload] ip=%s parse form failed: %v", utils.GetIpAddr(c.Request, f.IsProxy), err)
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	files := form.File["files"]
	typeStr := c.DefaultPostForm("type", "0")
	tp, _ := strconv.Atoi(typeStr)
	folderID, _ := strconv.ParseInt(strings.TrimSpace(c.DefaultPostForm("folderId", "0")), 10, 64)
	if folderID < 0 {
		folderID = 0
	}

	username, ip := f.actor(c)
	vditor := f.FileService.Save(files, folderID, middleware.CurrentUser(c))
	succMap, _ := vditor.Data["succMap"].(map[string]string)
	errFiles, _ := vditor.Data["errFiles"].([]string)
	log.Printf("[INFO] [Upload] user=%s ip=%s total=%d success=%d failed=%d type=%d folderId=%d",
		username, ip, len(files), len(succMap), len(errFiles), tp, folderID)
	if tp == 1 {
		// wangeditor 格式
		data := map[string]string{}
		for name, u := range succMap {
			data["url"] = u
			data["alt"] = name
			data["href"] = u
		}
		c.JSON(200, gin.H{"errno": 0, "data": data})
		return
	}
	c.JSON(200, vditor)
}

// LoadAll GET /api/file/list
// 兼容原有 page/size/key 参数，新增 folderId/tagIds/untagged/type/shared/sort/order 筛选与排序
func (f *FileController) LoadAll(c *gin.Context) {
	q := &service.FileQuery{
		Page:   atoiDefault(c.Query("page"), 1),
		Size:   atoiDefault(c.Query("size"), 20),
		Key:    c.Query("key"),
		Type:   strings.ToLower(strings.TrimSpace(c.Query("type"))),
		Sort:   c.Query("sort"),
		Order:  c.Query("order"),
		Viewer: middleware.CurrentUser(c),
	}
	if !service.IsValidFileType(q.Type) {
		c.JSON(200, model.OkWithCode(400, "文件类型筛选参数错误"))
		return
	}
	if v := strings.TrimSpace(c.Query("folderId")); v != "" && v != "all" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			c.JSON(200, model.OkWithCode(400, "文件夹参数错误"))
			return
		}
		if id < 0 {
			id = 0
		}
		q.FolderID = &id
	}
	tagIDs, err := parseIDList(c.QueryArray("tagIds"))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, "标签筛选参数错误"))
		return
	}
	q.TagIDs = tagIDs
	if v := strings.TrimSpace(c.Query("untagged")); v == "1" || strings.EqualFold(v, "true") {
		q.Untagged = true
	}
	if v := strings.TrimSpace(c.Query("shared")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			c.JSON(200, model.OkWithCode(400, "共享状态筛选参数错误"))
			return
		}
		q.Shared = &b
	}

	res, err := f.FileService.ListFiles(q)
	if err != nil {
		log.Printf("[ERROR] [LoadAll] query=%+v err=%v", q, err)
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("page", res))
}

// BatchDelete POST /api/file/batch/delete
func (f *FileController) BatchDelete(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(200, model.OkWithCode(400, "请选择要删除的文件"))
		return
	}
	username, ip := f.actor(c)
	deleted, err := f.FileService.DeleteByIDs(req.IDs, middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[ERROR] [BatchDelete] user=%s ip=%s ids=%v err=%v", username, ip, req.IDs, err)
		c.JSON(200, model.OkWithCode(500, "批量删除失败"))
		return
	}
	log.Printf("[INFO] [BatchDelete] user=%s ip=%s requested=%d deleted=%d", username, ip, len(req.IDs), deleted)
	c.JSON(200, model.Ok().Put("data", gin.H{"deleted": deleted}))
}

// BatchMove POST /api/file/batch/move
func (f *FileController) BatchMove(c *gin.Context) {
	var req struct {
		IDs      []int64 `json:"ids"`
		FolderID int64   `json:"folderId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(200, model.OkWithCode(400, "请选择要移动的文件"))
		return
	}
	username, ip := f.actor(c)
	moved, err := f.FileService.MoveFiles(req.IDs, req.FolderID, middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[WARN] [BatchMove] user=%s ip=%s ids=%v folderId=%d err=%v", username, ip, req.IDs, req.FolderID, err)
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	log.Printf("[INFO] [BatchMove] user=%s ip=%s requested=%d moved=%d folderId=%d", username, ip, len(req.IDs), moved, req.FolderID)
	c.JSON(200, model.Ok().Put("data", gin.H{"moved": moved}))
}

// ListPublic GET /api/shared/file/list 已共享文件列表（需登录）
func (f *FileController) ListPublic(c *gin.Context) {
	page := atoiDefault(c.Query("page"), 1)
	size := atoiDefault(c.Query("size"), 20)
	res, err := f.FileService.LoadPublicFiles(page, size, middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[ERROR] [ListPublic] page=%d size=%d %v", page, size, err)
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("page", res))
}

// Delete DELETE /api/file/delete
func (f *FileController) Delete(c *gin.Context) {
	var fm model.FileMessage
	if err := c.ShouldBindJSON(&fm); err != nil {
		log.Printf("[WARN] [Delete] ip=%s bind failed: %v", utils.GetIpAddr(c.Request, f.IsProxy), err)
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	username, ip := f.actor(c)
	status := f.FileService.Delete(&fm, middleware.CurrentUser(c))
	log.Printf("[INFO] [Delete] user=%s ip=%s id=%v name=%s status=%d", username, ip, fm.ID, fm.UploadFilename, status)
	c.JSON(200, model.OkStatus(status))
}

// Rename POST /api/file/rename
func (f *FileController) Rename(c *gin.Context) {
	var fm model.FileMessage
	if err := c.ShouldBindJSON(&fm); err != nil {
		log.Printf("[WARN] [Rename] ip=%s bind failed: %v", utils.GetIpAddr(c.Request, f.IsProxy), err)
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	fm.UploadFilename = strings.TrimSpace(fm.UploadFilename)
	if fm.UploadFilename == "" {
		c.JSON(200, model.OkWithCode(400, "文件名不能为空"))
		return
	}
	if len([]rune(fm.UploadFilename)) > 255 || strings.ContainsAny(fm.UploadFilename, `\/:*?"<>|`) {
		c.JSON(200, model.OkWithCode(400, "文件名不合法或过长"))
		return
	}
	username, ip := f.actor(c)
	status := f.FileService.Rename(&fm, middleware.CurrentUser(c))
	log.Printf("[INFO] [Rename] user=%s ip=%s id=%v name=%s status=%d", username, ip, fm.ID, fm.UploadFilename, status)
	c.JSON(200, model.OkStatus(status))
}

// parseInt64Query 解析整型 query 参数，缺省或空字符串返回默认值
func parseInt64Query(c *gin.Context, key string, def int64) (int64, error) {
	v := strings.TrimSpace(c.Query(key))
	if v == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, err
	}
	return n, nil
}

// parseIDList 解析逗号分隔或重复参数形式的 ID 列表
func parseIDList(values []string) ([]int64, error) {
	ids := make([]int64, 0)
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			n, err := strconv.ParseInt(part, 10, 64)
			if err != nil || n <= 0 {
				return nil, strconv.ErrSyntax
			}
			ids = append(ids, n)
		}
	}
	return ids, nil
}

// Get GET /api/upload/file/:date/*filename
func (f *FileController) Get(c *gin.Context) {
	date := c.Param("date")
	filename := strings.TrimPrefix(c.Param("filename"), "/")
	name := c.Query("filename")
	typ := c.Query("type")
	key := c.Query("key")

	log.Printf("[INFO] [Get] date=%s file=%s name=%s type=%s key=%s", date, filename, name, typ, key)

	ip := utils.GetIpAddr(c.Request, f.IsProxy)
	user := middleware.CurrentUser(c)
	loggedIn := user != nil
	username := ""
	if user != nil {
		username = user.Username
	}

	if !utils.IsValidDateDir(date) {
		log.Printf("[WARN] [Get] illegal date param user=%s ip=%s date=%s", username, ip, date)
		c.JSON(http.StatusNotFound, model.OkWithCode(404, "没有找到相应的资源！"))
		return
	}
	if !f.FileService.CheckSeePower(key, ip, loggedIn) {
		log.Printf("[WARN] [Get] access denied user=%s ip=%s date=%s file=%s", username, ip, date, filename)
		c.JSON(http.StatusNotFound, model.OkWithCode(404, "没有找到相应的资源！").Put("error", "no power!"))
		return
	}
	// 私有标签内容保护：带有私有标签的文件仅所有者与管理员可直接访问；
	// 其他访客必须持有该文件「密码分享」签发的文件级下载凭证（链接+密码验证通过后签发）
	if !f.FileService.CanAccessStoredFile(date, path.Base(filename), middleware.CurrentUser(c)) &&
		!f.FileService.CanAccessPrivateSharedFile(date, path.Base(filename), key, ip) {
		log.Printf("[WARN] [Get] private file denied user=%s ip=%s date=%s file=%s", username, ip, date, filename)
		c.JSON(http.StatusNotFound, model.OkWithCode(404, "没有找到相应的资源！"))
		return
	}
	// 解析并约束路径必须位于 file 根目录内，杜绝 ../ 路径穿越读取任意文件
	absPath, err := utils.ResolveUnderRoot(date, filename)
	if err != nil {
		log.Printf("[WARN] [Get] path traversal blocked user=%s ip=%s date=%s file=%s err=%v", username, ip, date, filename, err)
		c.JSON(http.StatusNotFound, model.OkWithCode(404, "没有找到相应的资源！"))
		return
	}
	if _, err := os.Stat(absPath); err != nil {
		log.Printf("[WARN] [Get] file not found user=%s ip=%s path=%s err=%v", username, ip, absPath, err)
		c.JSON(http.StatusNotFound, model.OkWithCode(404, "没有找到相应的资源！").Put("error", err.Error()))
		return
	}
	log.Printf("[INFO] [Get] user=%s ip=%s date=%s file=%s type=%s", username, ip, date, filename, typ)
	c.Header("Content-Type", service.ContentType(filename))
	// type 仅允许 inline / attachment，防止任意字符串进入响应头
	disposition := "inline"
	if typ == "attachment" {
		disposition = "attachment"
	}
	display := filename
	if name != "" {
		display = name
	}
	c.Header("Content-Disposition", service.ContentDisposition(disposition, display))
	// 上传文件以 date/filename 寻址，路径内容视为不可变，启用浏览器长缓存以避免每次重新拉取
	c.Header("Cache-Control", "public, max-age=604800")
	c.File(absPath)
}

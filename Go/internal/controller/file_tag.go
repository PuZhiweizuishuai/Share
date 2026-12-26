package controller

import (
	"log"

	"github.com/gin-gonic/gin"

	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
)

// FileTagController 文件标签接口（与旧的分享标签 /api/tag/* 相互独立）
type FileTagController struct {
	Service *service.FileTagService
}

type tagCreateReq struct {
	Name    string `json:"name"`
	Color   string `json:"color"`
	Private bool   `json:"private"`
}

type tagUpdateReq struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type tagDeleteReq struct {
	ID int64 `json:"id"`
}

type tagApplyReq struct {
	FileIDs []int64 `json:"fileIds"`
	TagIDs  []int64 `json:"tagIds"`
	Mode    string  `json:"mode"`
}

type folderTagApplyReq struct {
	FolderIDs []int64 `json:"folderIds"`
	TagIDs    []int64 `json:"tagIds"`
	Mode      string  `json:"mode"`
}

// List GET /api/file/tags
func (t *FileTagController) List(c *gin.Context) {
	tags, err := t.Service.List(middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[ERROR] [FileTagList] err=%v", err)
		c.JSON(200, model.OkWithCode(500, "获取标签列表失败"))
		return
	}
	c.JSON(200, model.Ok().Put("data", tags))
}

// Create POST /api/file/tags/create
func (t *FileTagController) Create(c *gin.Context) {
	var req tagCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	tag, err := t.Service.Create(req.Name, req.Color, req.Private, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", tag))
}

// Update POST /api/file/tags/update
func (t *FileTagController) Update(c *gin.Context) {
	var req tagUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	tag, err := t.Service.Update(req.ID, req.Name, req.Color, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", tag))
}

// Delete DELETE /api/file/tags/delete
func (t *FileTagController) Delete(c *gin.Context) {
	var req tagDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	if err := t.Service.Delete(req.ID, middleware.CurrentUser(c)); err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok())
}

// Apply POST /api/file/tags/apply
// 为文件批量追加(add) / 移除(remove) / 替换(replace)标签
func (t *FileTagController) Apply(c *gin.Context) {
	var req tagApplyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	affected, err := t.Service.Apply(req.FileIDs, req.TagIDs, req.Mode, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", gin.H{"affected": affected}))
}

// ApplyFolders POST /api/folder/tags/apply
// 为文件夹批量追加(add) / 移除(remove) / 替换(replace)标签；
// 文件夹标签对内部全部子文件夹与文件生效，私有标签使整个文件夹内容仅所有者可见
func (t *FileTagController) ApplyFolders(c *gin.Context) {
	var req folderTagApplyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	affected, err := t.Service.ApplyFolders(req.FolderIDs, req.TagIDs, req.Mode, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", gin.H{"affected": affected}))
}

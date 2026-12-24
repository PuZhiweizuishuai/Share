package controller

import (
	"log"

	"github.com/gin-gonic/gin"

	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
)

// ShareTagController 文本分享标签接口（与文件标签 /api/file/tags/*、旧版标签 /api/tag/* 相互独立）
type ShareTagController struct {
	Service *service.ShareTagService
}

type shareTagCreateReq struct {
	Name    string `json:"name"`
	Color   string `json:"color"`
	Private bool   `json:"private"`
}

type shareTagUpdateReq struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type shareTagDeleteReq struct {
	ID int64 `json:"id"`
}

type shareTagApplyReq struct {
	ShareIDs []int64 `json:"shareIds"`
	TagIDs   []int64 `json:"tagIds"`
	Mode     string  `json:"mode"`
}

// List GET /api/share/tags
func (t *ShareTagController) List(c *gin.Context) {
	tags, err := t.Service.List(middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[ERROR] [ShareTagList] err=%v", err)
		c.JSON(200, model.OkWithCode(500, "获取标签列表失败"))
		return
	}
	c.JSON(200, model.Ok().Put("data", tags))
}

// Create POST /api/share/tags/create
func (t *ShareTagController) Create(c *gin.Context) {
	var req shareTagCreateReq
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

// Update POST /api/share/tags/update
func (t *ShareTagController) Update(c *gin.Context) {
	var req shareTagUpdateReq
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

// Delete DELETE /api/share/tags/delete
func (t *ShareTagController) Delete(c *gin.Context) {
	var req shareTagDeleteReq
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

// Apply POST /api/share/tags/apply
// 为文本分享批量追加(add) / 移除(remove) / 替换(replace)标签
func (t *ShareTagController) Apply(c *gin.Context) {
	var req shareTagApplyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	affected, err := t.Service.Apply(req.ShareIDs, req.TagIDs, req.Mode, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", gin.H{"affected": affected}))
}

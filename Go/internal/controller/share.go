package controller

import (
	"strings"

	"github.com/gin-gonic/gin"

	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
)

// ShareController 对齐 Spring ShareController
type ShareController struct {
	ShareService *service.ShareService
}

// List GET /api/share/list
// 兼容原有 page/size/key 参数，新增 tagIds/untagged/sort/order 筛选与排序
func (s *ShareController) List(c *gin.Context) {
	q := &service.ShareQuery{
		Page:   atoiDefault(c.Query("page"), 1),
		Size:   atoiDefault(c.Query("size"), 20),
		Key:    c.Query("key"),
		Sort:   c.Query("sort"),
		Order:  c.Query("order"),
		Viewer: middleware.CurrentUser(c),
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
	res, err := s.ShareService.ListShares(q)
	if err != nil {
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("page", res))
}

// ListPublic GET /api/shared/share/list 已共享文本列表（需登录）
func (s *ShareController) ListPublic(c *gin.Context) {
	page := atoiDefault(c.Query("page"), 1)
	size := atoiDefault(c.Query("size"), 20)
	res, err := s.ShareService.FindPublicShareList(page, size, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("page", res))
}

// shareSaveReq 新建分享请求：在 Share 字段基础上支持携带标签 ID 列表
type shareSaveReq struct {
	model.Share
	TagIds []int64 `json:"tagIds"`
}

// Save POST /api/share/save
func (s *ShareController) Save(c *gin.Context) {
	var req shareSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	if err := s.ShareService.Save(&req.Share, req.TagIds, middleware.CurrentUser(c)); err != nil {
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", req.Share))
}

// Delete POST /api/share/delete
func (s *ShareController) Delete(c *gin.Context) {
	var sh model.Share
	if err := c.ShouldBindJSON(&sh); err != nil {
		c.JSON(200, model.OkWithCode(500, err.Error()))
		return
	}
	c.JSON(200, model.OkStatus(s.ShareService.Delete(&sh, middleware.CurrentUser(c))))
}

// Update POST /api/share/update （待完成，空实现）
func (s *ShareController) Update(c *gin.Context) {
	c.JSON(200, model.Ok())
}

package controller

import (
	"log"

	"github.com/gin-gonic/gin"

	"share-go/internal/middleware"
	"share-go/internal/model"
	"share-go/internal/service"
)

// FolderController 文件夹管理接口
type FolderController struct {
	Service *service.FolderService
}

type folderCreateReq struct {
	Name     string `json:"name"`
	ParentID int64  `json:"parentId"`
}

type folderRenameReq struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type folderMoveReq struct {
	ID       int64 `json:"id"`
	ParentID int64 `json:"parentId"`
}

type folderDeleteReq struct {
	ID int64 `json:"id"`
}

// List GET /api/folder/list?parentId=0
// 返回当前目录下的直接子文件夹（含统计信息）与当前目录面包屑
func (f *FolderController) List(c *gin.Context) {
	parentID, err := parseInt64Query(c, "parentId", 0)
	if err != nil || parentID < 0 {
		c.JSON(200, model.OkWithCode(400, "文件夹参数错误"))
		return
	}
	folders, breadcrumb, err := f.Service.ListChildren(parentID, middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[WARN] [FolderList] parentId=%d err=%v", parentID, err)
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", gin.H{
		"folders":    folders,
		"breadcrumb": breadcrumb,
	}))
}

// Tree GET /api/folder/tree
// 返回全部文件夹的扁平列表（带深度与路径），用于移动目标选择
func (f *FolderController) Tree(c *gin.Context) {
	list, err := f.Service.AllFoldersFlat(middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[ERROR] [FolderTree] err=%v", err)
		c.JSON(200, model.OkWithCode(500, "获取文件夹列表失败"))
		return
	}
	c.JSON(200, model.Ok().Put("data", list))
}

// Create POST /api/folder/create
func (f *FolderController) Create(c *gin.Context) {
	var req folderCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	folder, err := f.Service.Create(req.ParentID, req.Name, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", folder))
}

// Rename POST /api/folder/rename
func (f *FolderController) Rename(c *gin.Context) {
	var req folderRenameReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	folder, err := f.Service.Rename(req.ID, req.Name, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", folder))
}

// Move POST /api/folder/move
func (f *FolderController) Move(c *gin.Context) {
	var req folderMoveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	folder, err := f.Service.Move(req.ID, req.ParentID, middleware.CurrentUser(c))
	if err != nil {
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", folder))
}

// Delete DELETE /api/folder/delete
// 递归删除文件夹及其下全部内容（文件会连同磁盘文件一起删除）
func (f *FolderController) Delete(c *gin.Context) {
	var req folderDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, model.OkWithCode(400, "请求参数格式错误"))
		return
	}
	files, folders, err := f.Service.Delete(req.ID, middleware.CurrentUser(c))
	if err != nil {
		log.Printf("[WARN] [FolderDelete] id=%d err=%v", req.ID, err)
		c.JSON(200, model.OkWithCode(400, err.Error()))
		return
	}
	c.JSON(200, model.Ok().Put("data", gin.H{
		"deletedFiles":   files,
		"deletedFolders": folders,
	}))
}

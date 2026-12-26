package service

import (
	"path/filepath"
	"testing"

	"share-go/internal/config"
	"share-go/internal/model"
	"share-go/internal/repository"
)

func setupFileManagerTest(t *testing.T) (*FileService, *FolderService, *FileTagService) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := repository.InitDB(testConfig(dbPath))
	if err != nil {
		t.Fatalf("init db failed: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	// 初始化磁盘单例
	if err := db.Create(&model.DiskMessage{ID: 1, UserDisk: int64Ptr(0), AvailableDisk: int64Ptr(1000000)}).Error; err != nil {
		t.Fatalf("init disk message failed: %v", err)
	}
	fs := &FileService{DB: db}
	return fs, &FolderService{DB: db, Files: fs}, &FileTagService{DB: db}
}

func testConfig(dbPath string) *config.Config {
	c := &config.Config{}
	c.Database.Driver = "sqlite"
	c.Database.SQLite.Path = dbPath
	return c
}

func int64Ptr(v int64) *int64 { return &v }
func boolPtr(v bool) *bool    { return &v }

// tagOperator 模拟已登录普通用户，用于标签管理操作测试
var tagOperator = &model.User{ID: 1, Username: "tester", Role: model.UserRoleUser}

func createFile(t *testing.T, fs *FileService, name string, size int64, folderID int64, shared bool, createTime int64) int64 {
	t.Helper()
	ct := createTime
	sz := size
	fm := model.FileMessage{
		UploadFilename: name,
		Filename:       name,
		Size:           &sz,
		Path:           "/api/upload/2026-12-23/" + name,
		Date:           "2026-12-23",
		CreateTime:     &ct,
		PublicUser:     boolPtr(shared),
		FolderID:       folderID,
	}
	if err := fs.DB.Create(&fm).Error; err != nil {
		t.Fatalf("create file failed: %v", err)
	}
	return *fm.ID
}

func TestFolderLifecycle(t *testing.T) {
	fs, folders, _ := setupFileManagerTest(t)

	root, err := folders.Create(0, "资料", nil)
	if err != nil {
		t.Fatalf("create root folder failed: %v", err)
	}
	child, err := folders.Create(root.ID, "2026", nil)
	if err != nil {
		t.Fatalf("create child folder failed: %v", err)
	}
	// 同名（大小写不敏感）冲突
	if _, err := folders.Create(0, "资料", nil); err == nil {
		t.Fatalf("expected duplicate folder name error")
	}
	if _, err := folders.Create(0, "DATA", nil); err != nil {
		t.Fatalf("create DATA failed: %v", err)
	}
	if _, err := folders.Create(0, "data", nil); err == nil {
		t.Fatalf("expected case-insensitive duplicate folder name error")
	}
	// 非法名称
	for _, bad := range []string{"", "  ", "a/b", "..", "a:b"} {
		if _, err := folders.Create(0, bad, nil); err == nil {
			t.Fatalf("expected invalid folder name %q rejected", bad)
		}
	}

	// 列表与面包屑
	kids, crumbs, err := folders.ListChildren(root.ID, nil)
	if err != nil {
		t.Fatalf("list children failed: %v", err)
	}
	if len(kids) != 1 || kids[0].ID != child.ID {
		t.Fatalf("expected 1 child folder, got %+v", kids)
	}
	if len(crumbs) != 2 || crumbs[0].ID != 0 || crumbs[1].Name != "资料" {
		t.Fatalf("unexpected breadcrumb for root: %+v", crumbs)
	}
	_, deepCrumbs, err := folders.ListChildren(child.ID, nil)
	if err != nil || len(deepCrumbs) != 3 || deepCrumbs[2].Name != "2026" {
		t.Fatalf("unexpected deep breadcrumb: %+v err=%v", deepCrumbs, err)
	}

	// 重命名
	renamed, err := folders.Rename(child.ID, "2027", nil)
	if err != nil || renamed.Name != "2027" {
		t.Fatalf("rename folder failed: %v %+v", err, renamed)
	}

	// 移动成环校验：不能移动父到子，也不能移动到自身
	if _, err := folders.Move(root.ID, child.ID, nil); err == nil {
		t.Fatalf("expected moving folder into descendant rejected")
	}
	if _, err := folders.Move(root.ID, root.ID, nil); err == nil {
		t.Fatalf("expected moving folder into itself rejected")
	}

	// 绑定文件与标签后递归删除
	fid := createFile(t, fs, "inside.txt", 100, child.ID, false, 1000)
	_, _ = fs.MoveFiles([]int64{fid}, child.ID, nil)
	tags := &FileTagService{DB: fs.DB}
	tag, err := tags.Create("重要", "#D32F2F", false, tagOperator)
	if err != nil {
		t.Fatalf("create tag failed: %v", err)
	}
	if _, err := tags.Apply([]int64{fid}, []int64{tag.ID}, "add", tagOperator); err != nil {
		t.Fatalf("apply tag failed: %v", err)
	}

	deletedFiles, deletedFolders, err := folders.Delete(root.ID, nil)
	if err != nil {
		t.Fatalf("delete folder failed: %v", err)
	}
	if deletedFiles != 1 || deletedFolders != 2 {
		t.Fatalf("expected deleted 1 file 2 folders, got %d %d", deletedFiles, deletedFolders)
	}
	var fileCount, relCount, folderCount int64
	fs.DB.Model(&model.FileMessage{}).Count(&fileCount)
	fs.DB.Model(&model.FileTagRel{}).Count(&relCount)
	fs.DB.Model(&model.FileFolder{}).Where("id IN ?", []int64{root.ID, child.ID}).Count(&folderCount)
	if fileCount != 0 || relCount != 0 || folderCount != 0 {
		t.Fatalf("folder delete should cascade, got files=%d rels=%d folders=%d", fileCount, relCount, folderCount)
	}
	// 磁盘占用应释放
	dm, _ := fs.DiskMessage()
	if dm.UserDisk == nil || *dm.UserDisk != 0 {
		t.Fatalf("expected disk usage released to 0, got %+v", dm.UserDisk)
	}
}

func TestTagLifecycleAndApply(t *testing.T) {
	fs, _, tagSvc := setupFileManagerTest(t)
	f1 := createFile(t, fs, "a.txt", 10, 0, false, 1000)
	f2 := createFile(t, fs, "b.txt", 20, 0, false, 2000)

	t1, err := tagSvc.Create("工作", "#1976D2", false, tagOperator)
	if err != nil {
		t.Fatalf("create tag failed: %v", err)
	}
	t2, err := tagSvc.Create("文档", "", false, tagOperator)
	if err != nil {
		t.Fatalf("create tag with default color failed: %v", err)
	}
	if t2.Color != defaultTagColor {
		t.Fatalf("expected default color %s, got %s", defaultTagColor, t2.Color)
	}
	if _, err := tagSvc.Create("工作", "#111111", false, tagOperator); err == nil {
		t.Fatalf("expected duplicate tag name rejected")
	}
	if _, err := tagSvc.Create("bad", "red", false, tagOperator); err == nil {
		t.Fatalf("expected invalid color rejected")
	}

	// add 幂等
	if _, err := tagSvc.Apply([]int64{f1, f2}, []int64{t1.ID}, "add", tagOperator); err != nil {
		t.Fatalf("add tag failed: %v", err)
	}
	if _, err := tagSvc.Apply([]int64{f1}, []int64{t1.ID}, "add", tagOperator); err != nil {
		t.Fatalf("add duplicate tag should be ignored: %v", err)
	}
	if _, err := tagSvc.Apply([]int64{f1}, []int64{t2.ID}, "add", tagOperator); err != nil {
		t.Fatalf("add second tag failed: %v", err)
	}
	list, _ := tagSvc.List(nil)
	counts := map[int64]int64{}
	for _, tg := range list {
		counts[tg.ID] = tg.FileCount
	}
	if counts[t1.ID] != 2 || counts[t2.ID] != 1 {
		t.Fatalf("unexpected tag counts: %+v", counts)
	}

	// replace 整体替换并支持清空
	if _, err := tagSvc.Apply([]int64{f1}, []int64{t2.ID}, "replace", tagOperator); err != nil {
		t.Fatalf("replace tag failed: %v", err)
	}
	res, _ := fs.ListFiles(&FileQuery{TagIDs: []int64{t1.ID}})
	if len(res.Content.([]model.FileItem)) != 1 {
		t.Fatalf("expected only f2 has tag1 after replace")
	}
	if _, err := tagSvc.Apply([]int64{f1}, nil, "replace", tagOperator); err != nil {
		t.Fatalf("clear tags failed: %v", err)
	}

	// remove
	if _, err := tagSvc.Apply([]int64{f2}, []int64{t1.ID}, "remove", tagOperator); err != nil {
		t.Fatalf("remove tag failed: %v", err)
	}
	res, _ = fs.ListFiles(&FileQuery{TagIDs: []int64{t1.ID}})
	if len(res.Content.([]model.FileItem)) != 0 {
		t.Fatalf("expected no files with tag1 after remove")
	}

	// 修改标签
	updated, err := tagSvc.Update(t2.ID, "资料", "#2E7D32", tagOperator)
	if err != nil || updated.Name != "资料" || updated.Color != "#2E7D32" {
		t.Fatalf("update tag failed: %v %+v", err, updated)
	}

	// 删除标签并清理关联
	if err := tagSvc.Delete(t2.ID, tagOperator); err != nil {
		t.Fatalf("delete tag failed: %v", err)
	}
	var relCount int64
	fs.DB.Model(&model.FileTagRel{}).Where("tag_id = ?", t2.ID).Count(&relCount)
	if relCount != 0 {
		t.Fatalf("expected tag rels cleaned after delete, got %d", relCount)
	}

	// 不存在的文件/标签报错
	if _, err := tagSvc.Apply([]int64{99999}, []int64{t1.ID}, "add", tagOperator); err == nil {
		t.Fatalf("expected nonexistent file rejected")
	}
	if _, err := tagSvc.Apply([]int64{f1}, []int64{99999}, "add", tagOperator); err == nil {
		t.Fatalf("expected nonexistent tag rejected")
	}
}

func TestListFilesSearchFilterSort(t *testing.T) {
	fs, folders, tagSvc := setupFileManagerTest(t)
	folderA, _ := folders.Create(0, "工作", nil)
	folderB, _ := folders.Create(0, "生活", nil)

	important, _ := tagSvc.Create("重要", "#D32F2F", false, tagOperator)
	urgent, _ := tagSvc.Create("紧急", "#EF6C00", false, tagOperator)

	f1 := createFile(t, fs, "项目计划.docx", 300, folderA.ID, true, 1000)
	f2 := createFile(t, fs, "照片.jpg", 900, folderB.ID, false, 3000)
	f3 := createFile(t, fs, "100%_备份.zip", 100, 0, false, 2000)
	f4 := createFile(t, fs, "unknown.bin", 50, folderA.ID, false, 4000)

	_, _ = tagSvc.Apply([]int64{f1, f2}, []int64{important.ID}, "add", tagOperator)
	_, _ = tagSvc.Apply([]int64{f1}, []int64{urgent.ID}, "add", tagOperator)

	itemsOf := func(q *FileQuery) []model.FileItem {
		t.Helper()
		res, err := fs.ListFiles(q)
		if err != nil {
			t.Fatalf("ListFiles failed: %v", err)
		}
		return res.Content.([]model.FileItem)
	}

	// 文件夹筛选
	if got := itemsOf(&FileQuery{FolderID: &folderA.ID}); len(got) != 2 {
		t.Fatalf("expected 2 files in folderA, got %d", len(got))
	}
	// 关键词搜索文件名
	if got := itemsOf(&FileQuery{Key: "计划"}); len(got) != 1 || *got[0].ID != f1 {
		t.Fatalf("keyword search by filename failed: %+v", got)
	}
	// 关键词搜索标签名
	if got := itemsOf(&FileQuery{Key: "紧急"}); len(got) != 1 || *got[0].ID != f1 {
		t.Fatalf("keyword search by tag name failed: %+v", got)
	}
	// LIKE 通配符按字面量匹配
	if got := itemsOf(&FileQuery{Key: "100%"}); len(got) != 1 || *got[0].ID != f3 {
		t.Fatalf("wildcard escaping failed: %+v", got)
	}
	if got := itemsOf(&FileQuery{Key: "%_"}); len(got) != 1 || *got[0].ID != f3 {
		t.Fatalf("wildcard escaping (_) failed: %+v", got)
	}
	// 标签 AND 筛选
	if got := itemsOf(&FileQuery{TagIDs: []int64{important.ID, urgent.ID}}); len(got) != 1 || *got[0].ID != f1 {
		t.Fatalf("tag AND filter failed: %+v", got)
	}
	// 未标签筛选
	if got := itemsOf(&FileQuery{Untagged: true}); len(got) != 2 {
		t.Fatalf("expected 2 untagged files, got %d", len(got))
	}
	// 类型筛选
	if got := itemsOf(&FileQuery{Type: "image"}); len(got) != 1 || *got[0].ID != f2 {
		t.Fatalf("image type filter failed: %+v", got)
	}
	if got := itemsOf(&FileQuery{Type: "doc"}); len(got) != 1 || *got[0].ID != f1 {
		t.Fatalf("doc type filter failed: %+v", got)
	}
	if got := itemsOf(&FileQuery{Type: "other"}); len(got) != 1 || *got[0].ID != f4 {
		t.Fatalf("expected 1 other file, got %d: %+v", len(got), got)
	}
	// 已共享筛选
	if got := itemsOf(&FileQuery{Shared: boolPtr(true)}); len(got) != 1 || *got[0].ID != f1 {
		t.Fatalf("shared filter failed: %+v", got)
	}
	// 默认按创建时间倒序
	got := itemsOf(&FileQuery{})
	if len(got) != 4 || *got[0].ID != f4 || *got[3].ID != f1 {
		t.Fatalf("default createTime desc sort failed: %+v", got)
	}
	// 按大小升序
	got = itemsOf(&FileQuery{Sort: "size", Order: "asc"})
	if *got[0].ID != f4 || *got[3].ID != f2 {
		t.Fatalf("size asc sort failed: %+v", got)
	}
	// 分页
	res, _ := fs.ListFiles(&FileQuery{Page: 2, Size: 2})
	if len(res.Content.([]model.FileItem)) != 2 || res.Page.TotalElements != 4 || res.Page.TotalPages != 2 || res.Page.Number != 1 {
		t.Fatalf("pagination failed: %+v", res.Page)
	}
	// 返回项包含标签与文件夹名
	got = itemsOf(&FileQuery{Key: "项目"})
	if len(got) != 1 || len(got[0].Tags) != 2 || got[0].FolderName != "工作" {
		t.Fatalf("expected tags and folder name attached, got %+v", got)
	}

	// 批量移动
	moved, err := fs.MoveFiles([]int64{f1, f2}, 0, nil)
	if err != nil || moved != 2 {
		t.Fatalf("move files failed: moved=%d err=%v", moved, err)
	}
	if _, err := fs.MoveFiles([]int64{f1}, 88888, nil); err == nil {
		t.Fatalf("expected move to nonexistent folder rejected")
	}

	// 批量删除同时清理标签关联并更新磁盘占用
	deleted, err := fs.DeleteByIDs([]int64{f1, f2}, nil)
	if err != nil || deleted != 2 {
		t.Fatalf("batch delete failed: deleted=%d err=%v", deleted, err)
	}
	var relCount, fileCount int64
	fs.DB.Model(&model.FileTagRel{}).Where("file_id IN ?", []int64{f1, f2}).Count(&relCount)
	fs.DB.Model(&model.FileMessage{}).Count(&fileCount)
	if relCount != 0 || fileCount != 2 {
		t.Fatalf("unexpected state after delete: rels=%d files=%d", relCount, fileCount)
	}
	dm, _ := fs.DiskMessage()
	// 初始 1000000，仅 DeleteByIDs 释放 300+900
	if dm.UserDisk == nil || *dm.UserDisk != 0 {
		t.Fatalf("expected disk usage 0 after deleting all data-created files, got %v", *dm.UserDisk)
	}
}

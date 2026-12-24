package service

import (
	"path/filepath"
	"testing"

	"share-go/internal/model"
	"share-go/internal/repository"
)

func setupShareTest(t *testing.T) (*ShareService, *ShareTagService) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "share_test.db")
	db, err := repository.InitDB(testConfig(dbPath))
	if err != nil {
		t.Fatalf("init db failed: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return &ShareService{DB: db}, &ShareTagService{DB: db}
}

func createShare(t *testing.T, svc *ShareService, data string, tagIDs []int64, createTime int64) int64 {
	t.Helper()
	et := 0
	sh := &model.Share{Data: data, EditType: &et}
	if err := svc.Save(sh, tagIDs, tagOperator); err != nil {
		t.Fatalf("save share failed: %v", err)
	}
	if sh.ID == nil || *sh.ID <= 0 {
		t.Fatalf("expected generated share id")
	}
	if createTime > 0 {
		svc.DB.Model(&model.Share{}).Where("id = ?", *sh.ID).Update("create_time", createTime)
	}
	return *sh.ID
}

func shareItemsOf(t *testing.T, svc *ShareService, q *ShareQuery) []model.ShareItem {
	t.Helper()
	res, err := svc.ListShares(q)
	if err != nil {
		t.Fatalf("ListShares failed: %v", err)
	}
	return res.Content.([]model.ShareItem)
}

func TestShareTagLifecycleAndFilter(t *testing.T) {
	shareSvc, tagSvc := setupShareTest(t)

	// 标签 CRUD 与校验
	t1, err := tagSvc.Create("工作", "#1976D2", false, tagOperator)
	if err != nil {
		t.Fatalf("create share tag failed: %v", err)
	}
	t2, err := tagSvc.Create("生活", "", false, tagOperator)
	if err != nil || t2.Color != defaultTagColor {
		t.Fatalf("expected default color, got %+v err=%v", t2, err)
	}
	if _, err := tagSvc.Create("工作", "#111111", false, tagOperator); err == nil {
		t.Fatalf("expected duplicate share tag name rejected")
	}
	if _, err := tagSvc.Create("bad", "red", false, tagOperator); err == nil {
		t.Fatalf("expected invalid color rejected")
	}

	s1 := createShare(t, shareSvc, "第一篇文章", []int64{t1.ID}, 1000)
	s2 := createShare(t, shareSvc, "第二篇文章", []int64{t1.ID, t2.ID}, 2000)
	s3 := createShare(t, shareSvc, "第三篇文章", nil, 3000)

	// 标签计数
	list, err := tagSvc.List(nil)
	if err != nil {
		t.Fatalf("list tags failed: %v", err)
	}
	counts := map[int64]int64{}
	for _, tg := range list {
		counts[tg.ID] = tg.ShareCount
	}
	if counts[t1.ID] != 2 || counts[t2.ID] != 1 {
		t.Fatalf("unexpected share tag counts: %+v", counts)
	}

	// 默认按创建时间倒序，且附带标签
	items := shareItemsOf(t, shareSvc, &ShareQuery{})
	if len(items) != 3 || *items[0].ID != s3 || *items[1].ID != s2 || *items[2].ID != s1 {
		t.Fatalf("unexpected default order: %+v", items)
	}
	if len(items[2].Tags) != 1 || items[2].Tags[0].ID != t1.ID {
		t.Fatalf("expected share tags attached, got %+v", items[2].Tags)
	}

	// 内容关键词搜索
	if got := shareItemsOf(t, shareSvc, &ShareQuery{Key: "第二篇"}); len(got) != 1 || *got[0].ID != s2 {
		t.Fatalf("keyword search by content failed: %+v", got)
	}
	// 按标签名搜索
	if got := shareItemsOf(t, shareSvc, &ShareQuery{Key: "生活"}); len(got) != 1 || *got[0].ID != s2 {
		t.Fatalf("keyword search by tag name failed: %+v", got)
	}
	// LIKE 通配符按字面量匹配
	createShare(t, shareSvc, "100%_说明", nil, 4000)
	if got := shareItemsOf(t, shareSvc, &ShareQuery{Key: "100%"}); len(got) != 1 {
		t.Fatalf("wildcard escaping failed: %+v", got)
	}
	// 标签 AND 筛选
	if got := shareItemsOf(t, shareSvc, &ShareQuery{TagIDs: []int64{t1.ID, t2.ID}}); len(got) != 1 || *got[0].ID != s2 {
		t.Fatalf("tag AND filter failed: %+v", got)
	}
	if got := shareItemsOf(t, shareSvc, &ShareQuery{TagIDs: []int64{t1.ID}}); len(got) != 2 {
		t.Fatalf("tag filter failed: expected 2 shares, got %d", len(got))
	}
	// 未标签筛选（含刚创建的 100% 分享）
	if got := shareItemsOf(t, shareSvc, &ShareQuery{Untagged: true}); len(got) != 2 {
		t.Fatalf("expected 2 untagged shares, got %d", len(got))
	}

	// apply add 幂等 / remove / replace / clear
	if _, err := tagSvc.Apply([]int64{s3}, []int64{t2.ID}, "add", tagOperator); err != nil {
		t.Fatalf("apply add failed: %v", err)
	}
	if _, err := tagSvc.Apply([]int64{s3}, []int64{t2.ID}, "add", tagOperator); err != nil {
		t.Fatalf("apply add duplicate should be ignored: %v", err)
	}
	if _, err := tagSvc.Apply([]int64{s3}, []int64{t2.ID}, "replace", tagOperator); err != nil {
		t.Fatalf("apply replace failed: %v", err)
	}
	items = shareItemsOf(t, shareSvc, &ShareQuery{TagIDs: []int64{t2.ID}})
	if len(items) != 2 {
		t.Fatalf("expected 2 shares with t2 after replace, got %d", len(items))
	}
	if _, err := tagSvc.Apply([]int64{s3}, []int64{t2.ID}, "remove", tagOperator); err != nil {
		t.Fatalf("apply remove failed: %v", err)
	}
	if got := shareItemsOf(t, shareSvc, &ShareQuery{TagIDs: []int64{t2.ID}}); len(got) != 1 || *got[0].ID != s2 {
		t.Fatalf("remove tag failed: %+v", got)
	}
	if _, err := tagSvc.Apply([]int64{s2}, nil, "replace", tagOperator); err != nil {
		t.Fatalf("clear tags failed: %v", err)
	}
	if got := shareItemsOf(t, shareSvc, &ShareQuery{TagIDs: []int64{t1.ID}}); len(got) != 1 || *got[0].ID != s1 {
		t.Fatalf("clear tags failed: %+v", got)
	}

	// 不存在的分享 / 标签报错
	if _, err := tagSvc.Apply([]int64{99999}, []int64{t1.ID}, "add", tagOperator); err == nil {
		t.Fatalf("expected nonexistent share rejected")
	}
	if _, err := tagSvc.Apply([]int64{s1}, []int64{99999}, "add", tagOperator); err == nil {
		t.Fatalf("expected nonexistent tag rejected")
	}
	if err := shareSvc.Save(&model.Share{Data: "坏标签", EditType: intPtr(0)}, []int64{99999}, tagOperator); err == nil {
		t.Fatalf("expected save with nonexistent tag rejected")
	}

	// 更新标签
	updated, err := tagSvc.Update(t2.ID, "随笔", "#2E7D32", tagOperator)
	if err != nil || updated.Name != "随笔" || updated.Color != "#2E7D32" {
		t.Fatalf("update share tag failed: %v %+v", err, updated)
	}

	// 删除标签清理关联
	if err := tagSvc.Delete(t1.ID, tagOperator); err != nil {
		t.Fatalf("delete share tag failed: %v", err)
	}
	var relCount int64
	shareSvc.DB.Model(&model.ShareTagRel{}).Where("tag_id = ?", t1.ID).Count(&relCount)
	if relCount != 0 {
		t.Fatalf("expected rels cleaned after tag delete, got %d", relCount)
	}

	// 删除分享同时清理关联
	_, _ = tagSvc.Apply([]int64{s1, s2}, []int64{t2.ID}, "add", tagOperator)
	shareSvc.Delete(&model.Share{ID: &s2}, nil)
	shareSvc.DB.Model(&model.ShareTagRel{}).Where("share_id = ?", s2).Count(&relCount)
	if relCount != 0 {
		t.Fatalf("expected rels cleaned after share delete, got %d", relCount)
	}
}

func TestPublicShareListAttachesTags(t *testing.T) {
	shareSvc, tagSvc := setupShareTest(t)
	tag, err := tagSvc.Create("公开", "#1976D2", false, tagOperator)
	if err != nil {
		t.Fatalf("create tag failed: %v", err)
	}
	id := createShare(t, shareSvc, "公开内容", []int64{tag.ID}, 1000)
	shareSvc.DB.Model(&model.Share{}).Where("id = ?", id).Update("public_user", true)

	res, err := shareSvc.FindPublicShareList(1, 15, nil)
	if err != nil {
		t.Fatalf("FindPublicShareList failed: %v", err)
	}
	items := res.Content.([]model.ShareItem)
	if len(items) != 1 || len(items[0].Tags) != 1 || items[0].Tags[0].Name != "公开" {
		t.Fatalf("expected public share list with tags, got %+v", items)
	}
}

func intPtr(v int) *int { return &v }

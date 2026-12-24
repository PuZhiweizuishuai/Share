package service

import (
	"fmt"

	"gorm.io/gorm"

	"share-go/internal/model"
)

// 私有标签可见性规则：
//   - 管理员：可查看全部内容与标签；
//   - 登录用户：可查看公开内容、无私有标签的内容、以及包含自己创建的私有标签的内容；
//   - 未登录访客（含白名单 IP）：仅可查看不含任何私有标签的公开内容；
//   - 带有私有标签的文件 / 文本对非所有者不可读、不可操作，也不能被公开分享。

func isAdminViewer(v *model.User) bool {
	return v != nil && v.IsAdmin()
}

func tagVisibilitySQL(alias string, viewer *model.User) (string, []interface{}) {
	if isAdminViewer(viewer) {
		return "1=1", nil
	}
	if viewer == nil {
		return fmt.Sprintf("COALESCE(%s.is_private, 0) = 0", alias), nil
	}
	return fmt.Sprintf("(COALESCE(%s.is_private, 0) = 0 OR %s.owner_id = ?)", alias, alias), []interface{}{viewer.ID}
}

// applyTagVisibility 为标签查询追加可见性条件，table 为标签表名或别名
func applyTagVisibility(q *gorm.DB, table string, viewer *model.User) *gorm.DB {
	cond, args := tagVisibilitySQL(table, viewer)
	return q.Where(cond, args...)
}

func contentVisibilitySQL(kind, alias string, viewer *model.User) (string, []interface{}) {
	if isAdminViewer(viewer) {
		return "", nil
	}
	relTable, tagTable, fk := "file_tag_rel_table", "file_tag_table", "file_id"
	if kind == "share" {
		relTable, tagTable, fk = "share_tag_rel_table", "share_tag_table", "share_id"
	}
	hasPrivate := fmt.Sprintf(`EXISTS (
		SELECT 1 FROM %s pr
		JOIN %s pt ON pt.id = pr.tag_id
		WHERE pr.%s = %s.id AND COALESCE(pt.is_private, 0) = 1
	)`, relTable, tagTable, fk, alias)
	if viewer == nil {
		return "NOT " + hasPrivate, nil
	}
	ownsPrivate := fmt.Sprintf(`EXISTS (
		SELECT 1 FROM %s pr
		JOIN %s pt ON pt.id = pr.tag_id
		WHERE pr.%s = %s.id AND COALESCE(pt.is_private, 0) = 1 AND pt.owner_id = ?
	)`, relTable, tagTable, fk, alias)
	return fmt.Sprintf("(NOT %s OR %s)", hasPrivate, ownsPrivate), []interface{}{viewer.ID}
}

// applyFileVisibility 为文件查询追加可见性条件，alias 为 file_table 或其别名
func applyFileVisibility(q *gorm.DB, alias string, viewer *model.User) *gorm.DB {
	cond, args := contentVisibilitySQL("file", alias, viewer)
	if cond == "" {
		return q
	}
	return q.Where(cond, args...)
}

// applyShareVisibility 为文本分享查询追加可见性条件，alias 为 share_table 或其别名
func applyShareVisibility(q *gorm.DB, alias string, viewer *model.User) *gorm.DB {
	cond, args := contentVisibilitySQL("share", alias, viewer)
	if cond == "" {
		return q
	}
	return q.Where(cond, args...)
}

// canViewFile 判断指定文件对 viewer 是否可见（同时用于确认文件存在）
func canViewFile(db *gorm.DB, id int64, viewer *model.User) (bool, error) {
	if id <= 0 {
		return false, nil
	}
	q := db.Model(&model.FileMessage{}).Where("file_table.id = ?", id)
	q = applyFileVisibility(q, "file_table", viewer)
	var cnt int64
	if err := q.Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// canViewShare 判断指定文本分享对 viewer 是否可见（同时用于确认分享存在）
func canViewShare(db *gorm.DB, id int64, viewer *model.User) (bool, error) {
	if id <= 0 {
		return false, nil
	}
	q := db.Model(&model.Share{}).Where("share_table.id = ?", id)
	q = applyShareVisibility(q, "share_table", viewer)
	var cnt int64
	if err := q.Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// fileHasPrivateTags 文件是否带有任意私有标签
func fileHasPrivateTags(db *gorm.DB, id int64) (bool, error) {
	if id <= 0 {
		return false, nil
	}
	var cnt int64
	err := db.Table("file_tag_rel_table AS r").
		Joins("JOIN file_tag_table t ON t.id = r.tag_id").
		Where("r.file_id = ? AND COALESCE(t.is_private, 0) = 1", id).
		Count(&cnt).Error
	return cnt > 0, err
}

// shareHasPrivateTags 文本分享是否带有任意私有标签
func shareHasPrivateTags(db *gorm.DB, id int64) (bool, error) {
	if id <= 0 {
		return false, nil
	}
	var cnt int64
	err := db.Table("share_tag_rel_table AS r").
		Joins("JOIN share_tag_table t ON t.id = r.tag_id").
		Where("r.share_id = ? AND COALESCE(t.is_private, 0) = 1", id).
		Count(&cnt).Error
	return cnt > 0, err
}

// canManageTag 判断当前用户能否编辑/删除标签：
// 标签管理操作必须登录后进行；私有标签仅所有者与管理员可管理，公开标签登录用户可协作管理。
func canManageTag(private bool, ownerID int64, viewer *model.User) bool {
	if viewer == nil {
		return false
	}
	if !private {
		return true
	}
	if viewer.IsAdmin() {
		return true
	}
	return ownerID == viewer.ID
}

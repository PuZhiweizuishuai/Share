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
//   - 带有私有标签的文件 / 文件夹对非所有者不可读、不可操作；文件可通过「必须设置访问密码」
//     的分享链接定向给少数人查看，文本分享的私有内容仍禁止公开分享；
//   - 文件夹标签按祖先链继承：文件夹（含私有标签）自身及其全部子文件夹与文件，
//     对非所有者执行与文件私有标签完全一致的可见性规则。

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

// 文件夹祖先关系统一读取闭包表 folder_closure_table（含自身对），
// 由 FolderService 在创建 / 移动 / 删除文件夹的同一事务内维护，数据导入后整体重建。
// 相比每次查询递归展开祖先链，闭包表 JOIN 走索引，文件/文件夹规模增长后查询开销稳定。

// privateFileIDsSQL 返回带私有标签的文件 ID 集合（含直接标签与祖先文件夹继承标签）。
// ownedOnly=true 时仅统计 owner_id = ? 的私有标签（每个 UNION 分支各一个占位符，共 2 个）。
func privateFileIDsSQL(ownedOnly bool) string {
	ownerCond := ""
	if ownedOnly {
		ownerCond = " AND pt.owner_id = ?"
	}
	return `(
	SELECT r.file_id FROM file_tag_rel_table r
	JOIN file_tag_table pt ON pt.id = r.tag_id
	WHERE COALESCE(pt.is_private, 0) = 1` + ownerCond + `
	UNION
	SELECT f.id FROM file_table f
	JOIN folder_closure_table fa ON fa.folder_id = f.folder_id
	JOIN folder_tag_rel_table fr ON fr.folder_id = fa.ancestor_id
	JOIN file_tag_table pt ON pt.id = fr.tag_id
	WHERE COALESCE(pt.is_private, 0) = 1` + ownerCond + `)`
}

// privateFolderIDsSQL 返回带私有标签的文件夹 ID 集合（自身或任一祖先带私有标签即视为私有）。
// ownedOnly=true 时仅统计 owner_id = ? 的私有标签（1 个占位符）。
func privateFolderIDsSQL(ownedOnly bool) string {
	ownerCond := ""
	if ownedOnly {
		ownerCond = " AND pt.owner_id = ?"
	}
	return `(
	SELECT fa.folder_id FROM folder_closure_table fa
	JOIN folder_tag_rel_table fr ON fr.folder_id = fa.ancestor_id
	JOIN file_tag_table pt ON pt.id = fr.tag_id
	WHERE COALESCE(pt.is_private, 0) = 1` + ownerCond + `)`
}

// fileEffectiveTagPairsSQL 文件有效标签对 (file_id, tag_id)：直接标签 ∪ 祖先文件夹继承标签。
// 用于标签筛选、关键词搜索、未标签筛选与标签计数，保证文件夹标签对内部文件同样生效。
const fileEffectiveTagPairsSQL = `(
	SELECT r.file_id AS file_id, r.tag_id AS tag_id FROM file_tag_rel_table r
	UNION
	SELECT f.id AS file_id, fr.tag_id AS tag_id FROM file_table f
	JOIN folder_closure_table fa ON fa.folder_id = f.folder_id
	JOIN folder_tag_rel_table fr ON fr.folder_id = fa.ancestor_id
)`

func contentVisibilitySQL(kind, alias string, viewer *model.User) (string, []interface{}) {
	if isAdminViewer(viewer) {
		return "", nil
	}
	if kind == "share" {
		hasPrivate := `EXISTS (
			SELECT 1 FROM share_tag_rel_table pr
			JOIN share_tag_table pt ON pt.id = pr.tag_id
			WHERE pr.share_id = ` + alias + `.id AND COALESCE(pt.is_private, 0) = 1
		)`
		if viewer == nil {
			return "NOT " + hasPrivate, nil
		}
		ownsPrivate := `EXISTS (
			SELECT 1 FROM share_tag_rel_table pr
			JOIN share_tag_table pt ON pt.id = pr.tag_id
			WHERE pr.share_id = ` + alias + `.id AND COALESCE(pt.is_private, 0) = 1 AND pt.owner_id = ?
		)`
		return fmt.Sprintf("(NOT %s OR %s)", hasPrivate, ownsPrivate), []interface{}{viewer.ID}
	}
	// 文件：私有判定同时覆盖直接私有标签与祖先文件夹继承的私有标签
	if viewer == nil {
		return alias + ".id NOT IN " + privateFileIDsSQL(false), nil
	}
	return fmt.Sprintf("(%s.id NOT IN %s OR %s.id IN %s)",
		alias, privateFileIDsSQL(false), alias, privateFileIDsSQL(true)),
		[]interface{}{viewer.ID, viewer.ID}
}

// applyFileVisibility 为文件查询追加可见性条件，alias 为 file_table 或其别名
func applyFileVisibility(q *gorm.DB, alias string, viewer *model.User) *gorm.DB {
	cond, args := contentVisibilitySQL("file", alias, viewer)
	if cond == "" {
		return q
	}
	return q.Where(cond, args...)
}

// applyFolderVisibility 为文件夹查询追加可见性条件，alias 为 file_folder_table 或其别名。
// 文件夹自身或任一祖先带有他人私有标签时，对该访问者整体不可见。
func applyFolderVisibility(q *gorm.DB, alias string, viewer *model.User) *gorm.DB {
	if isAdminViewer(viewer) {
		return q
	}
	if viewer == nil {
		return q.Where(alias + ".id NOT IN " + privateFolderIDsSQL(false))
	}
	return q.Where(fmt.Sprintf("(%s.id NOT IN %s OR %s.id IN %s)",
		alias, privateFolderIDsSQL(false), alias, privateFolderIDsSQL(true)),
		viewer.ID)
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

// canViewFolder 判断指定文件夹对 viewer 是否可见（同时用于确认文件夹存在）；根目录 0 恒可见
func canViewFolder(db *gorm.DB, id int64, viewer *model.User) (bool, error) {
	if id <= 0 {
		return id == 0, nil
	}
	q := db.Model(&model.FileFolder{}).Where("file_folder_table.id = ?", id)
	q = applyFolderVisibility(q, "file_folder_table", viewer)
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

// folderHasPrivateTags 文件夹自身或任一祖先是否带有任意私有标签
func folderHasPrivateTags(db *gorm.DB, id int64) (bool, error) {
	if id <= 0 {
		return false, nil
	}
	var cnt int64
	err := db.Table("folder_closure_table AS fa").
		Joins("JOIN folder_tag_rel_table fr ON fr.folder_id = fa.ancestor_id").
		Joins("JOIN file_tag_table pt ON pt.id = fr.tag_id").
		Where("fa.folder_id = ? AND COALESCE(pt.is_private, 0) = 1", id).
		Count(&cnt).Error
	return cnt > 0, err
}

// fileHasPrivateTags 文件是否带有任意私有标签（含祖先文件夹继承的私有标签）
func fileHasPrivateTags(db *gorm.DB, id int64) (bool, error) {
	if id <= 0 {
		return false, nil
	}
	var cnt int64
	err := db.Table("file_tag_rel_table AS r").
		Joins("JOIN file_tag_table t ON t.id = r.tag_id").
		Where("r.file_id = ? AND COALESCE(t.is_private, 0) = 1", id).
		Count(&cnt).Error
	if err != nil || cnt > 0 {
		return cnt > 0, err
	}
	var folderIDs []int64
	if err := db.Model(&model.FileMessage{}).Where("id = ?", id).Limit(1).Pluck("folder_id", &folderIDs).Error; err != nil {
		return false, err
	}
	if len(folderIDs) == 0 {
		return false, nil
	}
	return folderHasPrivateTags(db, folderIDs[0])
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

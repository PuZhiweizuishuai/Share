package repository

import (
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"

	"share-go/internal/model"
)

// schemaMigration 记录已执行的数据库迁移版本，保证迁移幂等且可追溯。
type schemaMigration struct {
	Version     string `gorm:"primaryKey;column:version;size:64"`
	Description string `gorm:"column:description;size:255"`
	AppliedAt   int64  `gorm:"column:applied_at"`
}

func (schemaMigration) TableName() string { return "schema_migration" }

const (
	migrationFileManagerV2 = "20261223_01_file_manager_v2"
	migrationShareTagsV3   = "20261224_01_share_tags"
	migrationMultiUserV4   = "20261224_02_multiuser"
	migrationFolderTagsV5  = "20261226_01_folder_tags"
	migrationSecurityV6    = "20261226_02_security_hardening"
	migrationClosureV7     = "20261226_03_folder_closure"
)

type migration struct {
	Version     string
	Description string
	Apply       func(db *gorm.DB, driver string) error
}

// migrations 按版本顺序排列；新增迁移只能追加，不能修改已发布的迁移内容。
var migrations = []migration{
	{
		Version:     migrationFileManagerV2,
		Description: "文件管理重构：新增文件夹表、文件标签表与关联表，file_table 增加 folder_id 字段并回填旧数据",
		Apply:       applyFileManagerV2,
	},
	{
		Version:     migrationShareTagsV3,
		Description: "文本分享标签：新增分享标签表与分享-标签关联表，清理孤儿关联数据",
		Apply:       applyShareTagsV3,
	},
	{
		Version:     migrationMultiUserV4,
		Description: "多用户体系：用户表增加角色字段并提升管理员，标签表增加所有者与私有标记，调整标签索引",
		Apply:       applyMultiUserV4,
	},
	{
		Version:     migrationFolderTagsV5,
		Description: "文件夹标签：新增文件夹-标签关联表，文件夹标签（含私有）对内部全部文件生效",
		Apply:       applyFolderTagsV5,
	},
	{
		Version:     migrationSecurityV6,
		Description: "会话安全：user_table 增加 session_version 字段，改密后旧会话全部失效",
		Apply:       applySecurityV6,
	},
	{
		Version:     migrationClosureV7,
		Description: "性能优化：新增文件夹祖先闭包表并回填，私有继承查询改为索引 JOIN",
		Apply:       applyFolderClosureV7,
	},
}

// baselineModels 全新数据库需要创建的完整表结构
func baselineModels() []interface{} {
	return []interface{}{
		&model.User{},
		&model.Share{},
		&model.Tag{},
		&model.FileFolder{},
		&model.FileTag{},
		&model.FileMessage{},
		&model.FileTagRel{},
		&model.FolderTagRel{},
		&model.FolderClosure{},
		&model.ShareTag{},
		&model.ShareTagRel{},
		&model.DiskMessage{},
		&model.IpData{},
		&model.ConfigData{},
		&model.ViewCountLog{},
	}
}

// Migrate 执行数据库结构初始化与版本化迁移。
//   - 全新数据库：按当前模型创建全部表，再执行迁移并记录版本；
//   - 旧版数据库：保留全部旧表与旧数据，只做幂等的增量变更（新增表/列/索引、数据回填）；
//   - SQLite 在真正发生迁移前会通过 VACUUM INTO 生成一份完整备份（含 WAL 中的数据）。
func Migrate(db *gorm.DB, driver string, sqlitePath string, sqliteExisted bool) error {
	if err := ensureMigrationTable(db); err != nil {
		return fmt.Errorf("创建迁移记录表失败: %w", err)
	}
	applied, err := loadAppliedVersions(db)
	if err != nil {
		return fmt.Errorf("读取迁移记录失败: %w", err)
	}

	pending := make([]migration, 0, len(migrations))
	for _, m := range migrations {
		if !applied[m.Version] {
			pending = append(pending, m)
		}
	}

	// 旧库存在待执行迁移时，先做安全备份
	if len(pending) > 0 && driver != "mysql" && sqliteExisted && sqlitePath != "" {
		backupPath, bErr := backupSQLite(db, sqlitePath)
		if bErr != nil {
			return fmt.Errorf("迁移前备份 SQLite 数据库失败，已中止迁移: %w", bErr)
		}
		log.Printf("数据库迁移前已备份：%s", backupPath)
	} else if len(pending) > 0 && driver == "mysql" {
		log.Printf("提示：MySQL 数据库即将执行结构迁移，建议提前使用 mysqldump 备份")
	}

	// 补齐缺失的基础表：新库会创建全部表；旧库仅补建后来新增、尚不存在的表
	for _, m := range baselineModels() {
		if db.Migrator().HasTable(m) {
			continue
		}
		if err := db.Migrator().CreateTable(m); err != nil {
			return fmt.Errorf("创建数据表 %T 失败: %w", m, err)
		}
	}

	// 按顺序执行尚未应用的迁移
	for _, m := range pending {
		start := time.Now()
		log.Printf("开始执行数据库迁移 %s：%s", m.Version, m.Description)
		if err := m.Apply(db, driver); err != nil {
			return fmt.Errorf("数据库迁移 %s 失败: %w", m.Version, err)
		}
		rec := schemaMigration{
			Version:     m.Version,
			Description: m.Description,
			AppliedAt:   time.Now().UnixMilli(),
		}
		if err := db.Create(&rec).Error; err != nil {
			return fmt.Errorf("记录迁移版本 %s 失败: %w", m.Version, err)
		}
		log.Printf("数据库迁移 %s 完成，耗时 %s", m.Version, time.Since(start).Round(time.Millisecond))
	}
	return nil
}

func ensureMigrationTable(db *gorm.DB) error {
	if db.Migrator().HasTable("schema_migration") {
		return nil
	}
	// 使用两种数据库都支持的通用 DDL
	return db.Exec(`CREATE TABLE IF NOT EXISTS schema_migration (
		version VARCHAR(64) NOT NULL PRIMARY KEY,
		description VARCHAR(255),
		applied_at BIGINT NOT NULL DEFAULT 0
	)`).Error
}

func loadAppliedVersions(db *gorm.DB) (map[string]bool, error) {
	var rows []schemaMigration
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}
	applied := make(map[string]bool, len(rows))
	for _, r := range rows {
		applied[r.Version] = true
	}
	return applied, nil
}

// backupSQLite 使用 VACUUM INTO 生成一致性快照（会自动包含 WAL 中尚未落盘的数据）
func backupSQLite(db *gorm.DB, dbPath string) (string, error) {
	backupPath := fmt.Sprintf("%s.bak-%s", dbPath, time.Now().Format("20060102-150405"))
	// 优先使用参数绑定；个别驱动不支持时退回转义字面量
	if err := db.Exec("VACUUM INTO ?", backupPath).Error; err != nil {
		escaped := strings.ReplaceAll(backupPath, "'", "''")
		if err2 := db.Exec("VACUUM INTO '" + escaped + "'").Error; err2 != nil {
			return "", fmt.Errorf("%v (fallback: %v)", err, err2)
		}
	}
	return backupPath, nil
}

// applyFileManagerV2 执行文件管理重构的结构与数据迁移（可重复执行）
func applyFileManagerV2(db *gorm.DB, driver string) error {
	// 1. 新增文件夹 / 标签 / 关联表（已存在则跳过）
	for _, m := range []interface{}{&model.FileFolder{}, &model.FileTag{}, &model.FileTagRel{}} {
		if db.Migrator().HasTable(m) {
			continue
		}
		if err := db.Migrator().CreateTable(m); err != nil {
			return fmt.Errorf("创建表 %T 失败: %w", m, err)
		}
	}

	// 2. file_table 增加 folder_id 列；旧数据默认归入根目录 0
	if !db.Migrator().HasColumn(&model.FileMessage{}, "folder_id") {
		colType := "INTEGER NOT NULL DEFAULT 0"
		if driver == "mysql" {
			colType = "BIGINT NOT NULL DEFAULT 0"
		}
		if err := db.Exec("ALTER TABLE file_table ADD COLUMN folder_id " + colType).Error; err != nil {
			return fmt.Errorf("为 file_table 增加 folder_id 字段失败: %w", err)
		}
	}

	// 3. 补齐索引（已存在则跳过）
	indexes := []struct {
		model interface{}
		name  string
	}{
		{&model.FileMessage{}, "idx_file_folder_id"},
		{&model.FileFolder{}, "idx_folder_parent_id"},
		{&model.FileFolder{}, "uniq_folder_parent_name"},
		{&model.FileTagRel{}, "idx_file_tag_rel_file"},
		{&model.FileTagRel{}, "idx_file_tag_rel_tag"},
		{&model.FileTagRel{}, "uniq_file_tag_rel"},
	}
	for _, idx := range indexes {
		if db.Migrator().HasIndex(idx.model, idx.name) {
			continue
		}
		if err := db.Migrator().CreateIndex(idx.model, idx.name); err != nil {
			return fmt.Errorf("创建索引 %s 失败: %w", idx.name, err)
		}
	}

	// 4. 数据规范化：旧文件归入根目录，清理孤儿目录引用与孤儿标签关联
	return db.Transaction(func(tx *gorm.DB) error {
		var folderIDs []int64
		if err := tx.Model(&model.FileFolder{}).Pluck("id", &folderIDs).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.FileFolder{}).
			Where("parent_id IS NULL OR parent_id < 0").
			Update("parent_id", 0).Error; err != nil {
			return err
		}
		if len(folderIDs) > 0 {
			if err := tx.Model(&model.FileFolder{}).
				Where("parent_id <> 0 AND parent_id NOT IN ?", folderIDs).
				Update("parent_id", 0).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&model.FileFolder{}).Where("parent_id <> 0").Update("parent_id", 0).Error; err != nil {
				return err
			}
		}

		if err := tx.Model(&model.FileMessage{}).
			Where("folder_id IS NULL OR folder_id < 0").
			Update("folder_id", 0).Error; err != nil {
			return err
		}
		if len(folderIDs) > 0 {
			if err := tx.Model(&model.FileMessage{}).
				Where("folder_id <> 0 AND folder_id NOT IN ?", folderIDs).
				Update("folder_id", 0).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&model.FileMessage{}).Where("folder_id <> 0").Update("folder_id", 0).Error; err != nil {
				return err
			}
		}

		if err := tx.Exec(`DELETE FROM file_tag_rel_table
			WHERE NOT EXISTS (SELECT 1 FROM file_table f WHERE f.id = file_tag_rel_table.file_id)
			   OR NOT EXISTS (SELECT 1 FROM file_tag_table t WHERE t.id = file_tag_rel_table.tag_id)`).Error; err != nil {
			return err
		}
		return nil
	})
}

// applyShareTagsV3 执行文本分享标签迁移：创建标签表与关联表、补齐索引并清理孤儿关联（可重复执行）
func applyShareTagsV3(db *gorm.DB, driver string) error {
	// 1. 新增分享标签 / 关联表（已存在则跳过）
	for _, m := range []interface{}{&model.ShareTag{}, &model.ShareTagRel{}} {
		if db.Migrator().HasTable(m) {
			continue
		}
		if err := db.Migrator().CreateTable(m); err != nil {
			return fmt.Errorf("创建表 %T 失败: %w", m, err)
		}
	}

	// 2. 补齐索引（已存在则跳过）
	indexes := []struct {
		model interface{}
		name  string
	}{
		{&model.ShareTagRel{}, "idx_share_tag_rel_share"},
		{&model.ShareTagRel{}, "idx_share_tag_rel_tag"},
		{&model.ShareTagRel{}, "uniq_share_tag_rel"},
	}
	for _, idx := range indexes {
		if db.Migrator().HasIndex(idx.model, idx.name) {
			continue
		}
		if err := db.Migrator().CreateIndex(idx.model, idx.name); err != nil {
			return fmt.Errorf("创建索引 %s 失败: %w", idx.name, err)
		}
	}

	// 3. 清理孤儿关联：分享或标签已被删除的关联记录
	return db.Exec(`DELETE FROM share_tag_rel_table
		WHERE NOT EXISTS (SELECT 1 FROM share_table s WHERE s.id = share_tag_rel_table.share_id)
		   OR NOT EXISTS (SELECT 1 FROM share_tag_table t WHERE t.id = share_tag_rel_table.tag_id)`).Error
}

// applyMultiUserV4 执行多用户体系迁移：
//  1. user_table 增加 role 字段，并将原有 admin 账号提升为管理员；
//  2. file_tag_table / share_tag_table 增加 owner_id、is_private 字段，支持私有标签；
//  3. 用普通索引替换原全局唯一标签名索引（不同用户允许拥有同名私有标签）。
func applyMultiUserV4(db *gorm.DB, driver string) error {
	// 1. 用户角色字段
	if !db.Migrator().HasColumn(&model.User{}, "role") {
		colType := "VARCHAR(20) NOT NULL DEFAULT 'user'"
		if driver != "mysql" {
			colType = "TEXT NOT NULL DEFAULT 'user'"
		}
		if err := db.Exec("ALTER TABLE user_table ADD COLUMN role " + colType).Error; err != nil {
			return fmt.Errorf("为 user_table 增加 role 字段失败: %w", err)
		}
	}
	if err := db.Exec(`UPDATE user_table SET role = 'admin'
		WHERE (id = 1 OR LOWER(username) = 'admin')
		  AND (role IS NULL OR role = '' OR role = 'user')`).Error; err != nil {
		return fmt.Errorf("提升原有管理员账号角色失败: %w", err)
	}

	// 2. 标签所有者与私有标记字段
	ownerType, boolType := "INTEGER NOT NULL DEFAULT 0", "INTEGER NOT NULL DEFAULT 0"
	if driver == "mysql" {
		ownerType, boolType = "BIGINT NOT NULL DEFAULT 0", "TINYINT(1) NOT NULL DEFAULT 0"
	}
	for _, item := range []struct {
		model interface{}
		table string
	}{
		{&model.FileTag{}, "file_tag_table"},
		{&model.ShareTag{}, "share_tag_table"},
	} {
		if !db.Migrator().HasColumn(item.model, "owner_id") {
			if err := db.Exec("ALTER TABLE " + item.table + " ADD COLUMN owner_id " + ownerType).Error; err != nil {
				return fmt.Errorf("为 %s 增加 owner_id 字段失败: %w", item.table, err)
			}
		}
		if !db.Migrator().HasColumn(item.model, "is_private") {
			if err := db.Exec("ALTER TABLE " + item.table + " ADD COLUMN is_private " + boolType).Error; err != nil {
				return fmt.Errorf("为 %s 增加 is_private 字段失败: %w", item.table, err)
			}
		}
	}

	// 3. 补齐索引（含模型声明的用户与标签索引）
	for _, idx := range []struct {
		model interface{}
		name  string
	}{
		{&model.User{}, "uniq_user_username"},
		{&model.User{}, "idx_user_email"},
		{&model.FileTag{}, "idx_file_tag_owner"},
		{&model.ShareTag{}, "idx_share_tag_owner"},
	} {
		if db.Migrator().HasIndex(idx.model, idx.name) {
			continue
		}
		if err := db.Migrator().CreateIndex(idx.model, idx.name); err != nil {
			return fmt.Errorf("创建索引 %s 失败: %w", idx.name, err)
		}
	}

	// 4. 移除旧的全局唯一标签名索引，允许不同用户创建同名私有标签
	for _, old := range []struct {
		model interface{}
		table string
		name  string
	}{
		{&model.FileTag{}, "file_tag_table", "uniq_file_tag_name"},
		{&model.ShareTag{}, "share_tag_table", "uniq_share_tag_name"},
	} {
		if !db.Migrator().HasIndex(old.model, old.name) {
			continue
		}
		if err := dropIndexSQL(db, driver, old.table, old.name); err != nil {
			return fmt.Errorf("删除旧唯一索引 %s 失败: %w", old.name, err)
		}
	}
	return nil
}

func dropIndexSQL(db *gorm.DB, driver, table, index string) error {
	if driver == "mysql" {
		return db.Exec("ALTER TABLE " + table + " DROP INDEX " + index).Error
	}
	return db.Exec("DROP INDEX IF EXISTS " + index).Error
}

// applyFolderTagsV5 执行文件夹标签迁移：创建文件夹-标签关联表、补齐索引并清理孤儿关联（可重复执行）
func applyFolderTagsV5(db *gorm.DB, driver string) error {
	// 1. 新增文件夹-标签关联表（已存在则跳过）
	if !db.Migrator().HasTable(&model.FolderTagRel{}) {
		if err := db.Migrator().CreateTable(&model.FolderTagRel{}); err != nil {
			return fmt.Errorf("创建表 %T 失败: %w", &model.FolderTagRel{}, err)
		}
	}

	// 2. 补齐索引（已存在则跳过）
	for _, name := range []string{"idx_folder_tag_rel_folder", "idx_folder_tag_rel_tag", "uniq_folder_tag_rel"} {
		if db.Migrator().HasIndex(&model.FolderTagRel{}, name) {
			continue
		}
		if err := db.Migrator().CreateIndex(&model.FolderTagRel{}, name); err != nil {
			return fmt.Errorf("创建索引 %s 失败: %w", name, err)
		}
	}

	// 3. 清理孤儿关联：文件夹或标签已被删除的关联记录
	return db.Exec(`DELETE FROM folder_tag_rel_table
		WHERE NOT EXISTS (SELECT 1 FROM file_folder_table f WHERE f.id = folder_tag_rel_table.folder_id)
		   OR NOT EXISTS (SELECT 1 FROM file_tag_table t WHERE t.id = folder_tag_rel_table.tag_id)`).Error
}

// applySecurityV6 会话安全加固：user_table 增加 session_version 字段（可重复执行）
func applySecurityV6(db *gorm.DB, driver string) error {
	if !db.Migrator().HasColumn(&model.User{}, "session_version") {
		colType := "INTEGER NOT NULL DEFAULT 0"
		if driver == "mysql" {
			colType = "BIGINT NOT NULL DEFAULT 0"
		}
		if err := db.Exec("ALTER TABLE user_table ADD COLUMN session_version " + colType).Error; err != nil {
			return fmt.Errorf("为 user_table 增加 session_version 字段失败: %w", err)
		}
	}
	return nil
}

// folderAncestorsBackfillSQL 一次性递归展开全部文件夹祖先对（含自身），仅用于闭包表回填/重建，
// 日常查询不再使用递归 CTE。UNION 去重防止异常环形数据导致无限递归。
const folderAncestorsBackfillSQL = `WITH RECURSIVE folder_anc(folder_id, ancestor_id) AS (
	SELECT id, id FROM file_folder_table
	UNION
	SELECT fa.folder_id, f.parent_id
	FROM folder_anc fa
	JOIN file_folder_table f ON f.id = fa.ancestor_id
	WHERE f.parent_id <> 0
)`

// RebuildFolderClosure 全量重建文件夹祖先闭包表。
// 迁移回填与数据导入后调用；导入场景必须与导入处于同一事务，保证闭包与文件夹数据一致。
func RebuildFolderClosure(tx *gorm.DB) error {
	if err := tx.Exec("DELETE FROM folder_closure_table").Error; err != nil {
		return err
	}
	var pairs []model.FolderClosure
	if err := tx.Raw(folderAncestorsBackfillSQL + ` SELECT folder_id, ancestor_id FROM folder_anc`).Scan(&pairs).Error; err != nil {
		return err
	}
	if len(pairs) == 0 {
		return nil
	}
	return tx.CreateInBatches(&pairs, 500).Error
}

// applyFolderClosureV7 创建文件夹祖先闭包表并全量回填（可重复执行）
func applyFolderClosureV7(db *gorm.DB, driver string) error {
	if !db.Migrator().HasTable(&model.FolderClosure{}) {
		if err := db.Migrator().CreateTable(&model.FolderClosure{}); err != nil {
			return fmt.Errorf("创建表 %T 失败: %w", &model.FolderClosure{}, err)
		}
	}
	if !db.Migrator().HasIndex(&model.FolderClosure{}, "idx_folder_closure_ancestor") {
		if err := db.Migrator().CreateIndex(&model.FolderClosure{}, "idx_folder_closure_ancestor"); err != nil {
			return fmt.Errorf("创建索引 idx_folder_closure_ancestor 失败: %w", err)
		}
	}
	return RebuildFolderClosure(db)
}

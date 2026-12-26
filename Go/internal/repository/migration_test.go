package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"share-go/internal/config"
	"share-go/internal/model"
)

func closeGorm(t *testing.T, db *gorm.DB) {
	t.Helper()
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}

func openRawSQLite(t *testing.T, path string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	return db
}

// TestMigrateLegacySQLite 模拟旧版数据库：迁移后旧数据完整保留、新结构就绪、可重复执行且自动生成备份
func TestMigrateLegacySQLite(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "share.db")
	raw := openRawSQLite(t, dbPath)

	legacyDDL := []string{
		`CREATE TABLE file_table (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			upload_filename TEXT,
			filename TEXT,
			size INTEGER,
			path TEXT,
			date TEXT,
			create_time INTEGER,
			public_user NUMERIC,
			url TEXT,
			user_see_key TEXT,
			have_user_see_key NUMERIC DEFAULT false,
			create_public_share_user_id INTEGER
		)`,
		`CREATE TABLE tag_table (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT,
			lock INTEGER,
			password TEXT
		)`,
		`CREATE TABLE disk_message (
			id INTEGER PRIMARY KEY,
			user_disk INTEGER,
			available_disk INTEGER,
			upload_file_max INTEGER,
			edit_type INTEGER
		)`,
		`CREATE TABLE user_table (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT,
			password TEXT,
			nickname TEXT,
			email TEXT,
			create_time INTEGER
		)`,
		`INSERT INTO user_table (id, username, password, nickname, email, create_time)
			VALUES (1, 'admin', 'old-hash', 'admin', 'admin@example.com', 1700000000000)`,
		`INSERT INTO file_table (upload_filename, filename, size, path, date, create_time)
			VALUES ('旧文件A.pdf', 'a.pdf', 1024, '/api/upload/2026-01-01/a.pdf', '2026-01-01', 1700000000000)`,
		`INSERT INTO file_table (upload_filename, filename, size, path, date, create_time)
			VALUES ('旧文件B.zip', 'b.zip', 2048, '/api/upload/2026-01-02/b.zip', '2026-01-02', 1700000001000)`,
		`INSERT INTO disk_message (id, user_disk, available_disk, upload_file_max, edit_type) VALUES (1, 3072, 100000, 100, 0)`,
		`INSERT INTO tag_table (title, lock, password) VALUES ('旧分享标签', 0, '')`,
	}
	for _, stmt := range legacyDDL {
		if err := raw.Exec(stmt).Error; err != nil {
			t.Fatalf("prepare legacy schema failed: %v\nSQL: %s", err, stmt)
		}
	}

	sqlDB, _ := raw.DB()
	_ = sqlDB.Close()

	cfg := &config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.SQLite.Path = dbPath

	db, err := InitDB(cfg)
	if err != nil {
		t.Fatalf("InitDB on legacy db failed: %v", err)
	}
	t.Cleanup(func() { closeGorm(t, db) })

	// 1. 旧数据完整保留并回填 folder_id = 0
	var files []model.FileMessage
	if err := db.Order("id ASC").Find(&files).Error; err != nil {
		t.Fatalf("query files failed: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 legacy files, got %d", len(files))
	}
	if files[0].UploadFilename != "旧文件A.pdf" || files[1].UploadFilename != "旧文件B.zip" {
		t.Fatalf("legacy file data changed: %+v", files)
	}
	for _, f := range files {
		if f.FolderID != 0 {
			t.Fatalf("expected folder_id backfilled to 0, got %d", f.FolderID)
		}
	}

	// 旧分享标签不受影响
	var oldTags []model.Tag
	if err := db.Find(&oldTags).Error; err != nil || len(oldTags) != 1 {
		t.Fatalf("legacy share tags should be preserved, got %d err=%v", len(oldTags), err)
	}

	// 2. 新表、新列、索引、迁移记录就绪
	for _, m := range []interface{}{&model.FileFolder{}, &model.FileTag{}, &model.FileTagRel{}, &model.FolderTagRel{}, &model.FolderClosure{}, &model.ShareTag{}, &model.ShareTagRel{}} {
		if !db.Migrator().HasTable(m) {
			t.Fatalf("expected table for %T exists", m)
		}
	}
	for _, col := range []struct {
		m    interface{}
		name string
	}{
		{&model.FileMessage{}, "folder_id"},
		{&model.User{}, "role"},
		{&model.User{}, "session_version"},
		{&model.FileTag{}, "owner_id"},
		{&model.FileTag{}, "is_private"},
		{&model.ShareTag{}, "owner_id"},
		{&model.ShareTag{}, "is_private"},
	} {
		if !db.Migrator().HasColumn(col.m, col.name) {
			t.Fatalf("expected column %s exists", col.name)
		}
	}
	var admin model.User
	if err := db.First(&admin, 1).Error; err != nil || admin.Role != model.UserRoleAdmin {
		t.Fatalf("expected legacy admin promoted to admin role, got %+v err=%v", admin, err)
	}
	for _, idx := range []struct {
		m    interface{}
		name string
	}{
		{&model.FileMessage{}, "idx_file_folder_id"},
		{&model.FileFolder{}, "idx_folder_parent_id"},
		{&model.FileFolder{}, "uniq_folder_parent_name"},
		{&model.FileTag{}, "idx_file_tag_owner"},
		{&model.FileTagRel{}, "idx_file_tag_rel_file"},
		{&model.FileTagRel{}, "idx_file_tag_rel_tag"},
		{&model.FileTagRel{}, "uniq_file_tag_rel"},
		{&model.ShareTag{}, "idx_share_tag_owner"},
		{&model.ShareTagRel{}, "idx_share_tag_rel_share"},
		{&model.ShareTagRel{}, "idx_share_tag_rel_tag"},
		{&model.ShareTagRel{}, "uniq_share_tag_rel"},
		{&model.User{}, "uniq_user_username"},
		{&model.User{}, "idx_user_email"},
		{&model.FolderClosure{}, "idx_folder_closure_ancestor"},
	} {
		if !db.Migrator().HasIndex(idx.m, idx.name) {
			t.Fatalf("expected index %s exists", idx.name)
		}
	}
	if db.Migrator().HasIndex(&model.FileTag{}, "uniq_file_tag_name") ||
		db.Migrator().HasIndex(&model.ShareTag{}, "uniq_share_tag_name") {
		t.Fatalf("legacy global unique tag name indexes should be dropped")
	}
	var rec []schemaMigration
	if err := db.Order("version ASC").Find(&rec).Error; err != nil || len(rec) != 6 ||
		rec[0].Version != migrationFileManagerV2 || rec[1].Version != migrationShareTagsV3 ||
		rec[2].Version != migrationMultiUserV4 || rec[3].Version != migrationFolderTagsV5 ||
		rec[4].Version != migrationSecurityV6 || rec[5].Version != migrationClosureV7 {
		t.Fatalf("expected 6 migration records, got %+v err=%v", rec, err)
	}

	// 3. 迁移前自动生成 SQLite 备份
	entries, _ := os.ReadDir(dir)
	backupCount := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "share.db.bak-") {
			backupCount++
		}
	}
	if backupCount != 1 {
		t.Fatalf("expected 1 sqlite backup file, got %d", backupCount)
	}

	// 4. 重复执行幂等，不会再生成备份
	sqlDB, _ = db.DB()
	_ = sqlDB.Close()
	db2, err := InitDB(cfg)
	if err != nil {
		t.Fatalf("second InitDB failed: %v", err)
	}
	t.Cleanup(func() { closeGorm(t, db2) })
	entries, _ = os.ReadDir(dir)
	backupCount = 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "share.db.bak-") {
			backupCount++
		}
	}
	if backupCount != 1 {
		t.Fatalf("idempotent migration should not create extra backup, got %d", backupCount)
	}
	var count int64
	if err := db2.Model(&model.FileMessage{}).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("expected 2 files after second migrate, got %d err=%v", count, err)
	}
}

// TestMigrateFreshSQLite 全新数据库应直接创建完整表结构并记录迁移版本
func TestMigrateFreshSQLite(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "fresh.db")

	cfg := &config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.SQLite.Path = dbPath

	db, err := InitDB(cfg)
	if err != nil {
		t.Fatalf("InitDB on fresh db failed: %v", err)
	}
	t.Cleanup(func() { closeGorm(t, db) })
	for _, m := range baselineModels() {
		if !db.Migrator().HasTable(m) {
			t.Fatalf("expected table for %T exists on fresh db", m)
		}
	}
	if !db.Migrator().HasIndex(&model.FileMessage{}, "idx_file_folder_id") {
		t.Fatalf("expected index idx_file_folder_id on fresh db")
	}
	var rec []schemaMigration
	if err := db.Find(&rec).Error; err != nil || len(rec) != 6 {
		t.Fatalf("expected 6 migration records on fresh db, got %+v err=%v", rec, err)
	}
	// 全新库不应生成备份
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".bak-") {
			t.Fatalf("fresh db should not create backup, found %s", e.Name())
		}
	}
}

package repository

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"share-go/internal/config"
)

// InitDB 根据配置初始化 GORM DB 并执行版本化迁移
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	var db *gorm.DB
	var err error
	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	// 打开前判断 SQLite 文件是否已存在且非空（用于决定迁移前是否备份）
	sqliteExisted := false
	if cfg.Database.Driver != "mysql" {
		if st, statErr := os.Stat(cfg.Database.SQLite.Path); statErr == nil && st.Size() > 0 {
			sqliteExisted = true
		}
		// 确保 sqlite 数据目录存在
		if dir := filepath.Dir(cfg.Database.SQLite.Path); dir != "" && dir != "." {
			if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
				return nil, fmt.Errorf("创建 sqlite 目录失败: %w", mkErr)
			}
		}
		// WAL 模式 + busy_timeout 提升并发
		dsn := cfg.Database.SQLite.Path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
		db, err = gorm.Open(sqlite.Open(dsn), gormCfg)
	} else {
		db, err = gorm.Open(mysql.Open(cfg.Database.MySQL.DSN), gormCfg)
	}
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if cfg.Database.Driver != "mysql" {
		// SQLite 写串行，单连接避免 SQLITE_BUSY
		sqlDB.SetMaxOpenConns(1)
	} else {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
	}

	if err := Migrate(db, cfg.Database.Driver, cfg.Database.SQLite.Path, sqliteExisted); err != nil {
		return nil, err
	}
	return db, nil
}

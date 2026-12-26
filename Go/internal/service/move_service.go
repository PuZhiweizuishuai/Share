package service

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"share-go/internal/model"
	"share-go/internal/repository"
)

// MoveService 统一全表数据迁移，Spring 与 Go 两端对等
type MoveService struct {
	DB *gorm.DB
}

// ExportAll 导出全部数据库表，对齐 GET /api/admin/move/all
func (s *MoveService) ExportAll() (*model.MoveAllData, error) {
	data := &model.MoveAllData{}
	if err := s.DB.Find(&data.Users).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.Tags).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.Configs).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.Whitelist).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.ViewLogs).Error; err != nil {
		return nil, err
	}
	var dm model.DiskMessage
	if err := s.DB.First(&dm, 1).Error; err == nil {
		data.Disk = &dm
	}
	if err := s.DB.Find(&data.Share).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.File).Error; err != nil {
		return nil, err
	}
	// v2 文件管理数据（旧版本导入包不含这些字段，不影响兼容）
	if err := s.DB.Find(&data.Folders).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.FileTags).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.FileTagRels).Error; err != nil {
		return nil, err
	}
	// v4 文件夹标签数据（旧版本导入包不含该字段，不影响兼容）
	if err := s.DB.Find(&data.FolderTagRels).Error; err != nil {
		return nil, err
	}
	// v3 文本分享标签数据（旧版本导入包不含这些字段，不影响兼容）
	if err := s.DB.Find(&data.ShareTags).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Find(&data.ShareTagRels).Error; err != nil {
		return nil, err
	}
	return data, nil
}

// ImportAll 导入全部数据库表（upsert），整包事务；file 表导入后重算 userDisk。
// 对齐 POST /api/admin/move/all/save
func (s *MoveService) ImportAll(data *model.MoveAllData) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if len(data.Users) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.Users).Error; err != nil {
				return fmt.Errorf("users: %w", err)
			}
		}
		if len(data.Tags) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.Tags).Error; err != nil {
				return fmt.Errorf("tags: %w", err)
			}
		}
		if len(data.Configs) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.Configs).Error; err != nil {
				return fmt.Errorf("configs: %w", err)
			}
		}
		if len(data.Whitelist) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.Whitelist).Error; err != nil {
				return fmt.Errorf("whitelist: %w", err)
			}
		}
		if len(data.ViewLogs) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.ViewLogs).Error; err != nil {
				return fmt.Errorf("viewlogs: %w", err)
			}
		}
		if data.Disk != nil {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(data.Disk).Error; err != nil {
				return fmt.Errorf("disk: %w", err)
			}
		}
		if len(data.Share) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.Share).Error; err != nil {
				return fmt.Errorf("share: %w", err)
			}
		}
		if len(data.Folders) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.Folders).Error; err != nil {
				return fmt.Errorf("folders: %w", err)
			}
		}
		if len(data.FileTags) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.FileTags).Error; err != nil {
				return fmt.Errorf("file_tags: %w", err)
			}
		}
		if len(data.File) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.File).Error; err != nil {
				return fmt.Errorf("file: %w", err)
			}
		}
		if len(data.FileTagRels) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.FileTagRels).Error; err != nil {
				return fmt.Errorf("file_tag_rels: %w", err)
			}
		}
		if len(data.FolderTagRels) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.FolderTagRels).Error; err != nil {
				return fmt.Errorf("folder_tag_rels: %w", err)
			}
		}
		if len(data.ShareTags) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.ShareTags).Error; err != nil {
				return fmt.Errorf("share_tags: %w", err)
			}
		}
		if len(data.ShareTagRels) > 0 {
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&data.ShareTagRels).Error; err != nil {
				return fmt.Errorf("share_tag_rels: %w", err)
			}
		}
		// 重算 DiskMessage.userDisk = 全部文件 size 之和，对齐 /api/admin/move/file/save
		var sum int64
		for _, f := range data.File {
			if f.Size != nil {
				sum += *f.Size
			}
		}
		var dm model.DiskMessage
		if err := tx.First(&dm, 1).Error; err == nil {
			dm.UserDisk = &sum
			tx.Save(&dm)
		}
		// 文件夹层级可能整体变化，同一事务内全量重建祖先闭包表，保证私有继承查询正确
		if err := repository.RebuildFolderClosure(tx); err != nil {
			return fmt.Errorf("folder_closure: %w", err)
		}
		return nil
	})
}

// RecomputeUserDisk 重新计算磁盘已用空间（全表 size 求和）
func (s *MoveService) RecomputeUserDisk() error {
	var sum int64
	var files []model.FileMessage
	if err := s.DB.Find(&files).Error; err != nil {
		return err
	}
	for _, f := range files {
		if f.Size != nil {
			sum += *f.Size
		}
	}
	var dm model.DiskMessage
	if err := s.DB.First(&dm, 1).Error; err != nil {
		return err
	}
	dm.UserDisk = &sum
	return s.DB.Save(&dm).Error
}

package model

// FileMessage 对齐 Spring com.buguagaoshu.share.domain.FileMessage（表 file_table）
type FileMessage struct {
	ID                      *int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	UploadFilename          string `gorm:"column:upload_filename" json:"uploadFilename"`
	Filename                string `gorm:"column:filename" json:"filename"`
	Size                    *int64 `gorm:"column:size" json:"size"`
	Path                    string `gorm:"column:path" json:"path"`
	Date                    string `gorm:"column:date" json:"date"`
	CreateTime              *int64 `gorm:"column:create_time" json:"createTime"`
	PublicUser              *bool  `gorm:"column:public_user" json:"publicUser"`
	Url                     string `gorm:"column:url" json:"url"`
	UserSeeKey              string `gorm:"column:user_see_key" json:"userSeeKey"`
	HaveUserSeeKey          bool   `gorm:"column:have_user_see_key;default:false" json:"haveUserSeeKey"`
	CreatePublicShareUserId *int64 `gorm:"column:create_public_share_user_id" json:"createPublicShareUserId"`
	// FolderID 所属文件夹，0 表示根目录。v2 迁移新增，旧数据迁移后统一回填为 0
	FolderID int64 `gorm:"column:folder_id;not null;default:0;index:idx_file_folder_id" json:"folderId"`
}

func (FileMessage) TableName() string { return "file_table" }

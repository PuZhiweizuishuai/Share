package model

// FileTag 文件标签（表 file_tag_table），与旧的分享标签 tag_table 相互独立，避免破坏既有分享标签语义。
// Private=true 表示私有标签：仅创建者（及管理员）可见，带有该标签的文件对其他用户与白名单访客不可见。
type FileTag struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Name       string `gorm:"column:name;size:100;not null" json:"name"`
	Color      string `gorm:"column:color;size:16;not null;default:#1976D2" json:"color"`
	OwnerID    int64  `gorm:"column:owner_id;not null;default:0;index:idx_file_tag_owner" json:"ownerId"`
	Private    bool   `gorm:"column:is_private;not null;default:false" json:"private"`
	CreateTime int64  `gorm:"column:create_time;not null;default:0" json:"createTime"`
	UpdateTime int64  `gorm:"column:update_time;not null;default:0" json:"updateTime"`

	// 引用该标签的文件数（含通过文件夹标签继承的文件），查询时动态填充，不落库
	FileCount int64 `gorm:"-" json:"fileCount"`
	// 直接打上该标签的文件夹数，查询时动态填充，不落库
	FolderCount int64 `gorm:"-" json:"folderCount"`
	// Inherited 标记该标签在文件/文件夹上是否来自祖先文件夹继承（仅列表展示时填充）
	Inherited bool `gorm:"-" json:"inherited,omitempty"`
}

func (FileTag) TableName() string { return "file_tag_table" }

// FileTagRel 文件与标签的多对多关联（表 file_tag_rel_table）
type FileTagRel struct {
	ID         int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	FileID     int64 `gorm:"column:file_id;not null;index:idx_file_tag_rel_file;uniqueIndex:uniq_file_tag_rel" json:"fileId"`
	TagID      int64 `gorm:"column:tag_id;not null;index:idx_file_tag_rel_tag;uniqueIndex:uniq_file_tag_rel" json:"tagId"`
	CreateTime int64 `gorm:"column:create_time;not null;default:0" json:"createTime"`
}

func (FileTagRel) TableName() string { return "file_tag_rel_table" }

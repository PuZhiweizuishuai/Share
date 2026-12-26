package model

// FolderTagRel 文件夹与文件标签的多对多关联（表 folder_tag_rel_table）。
// 文件夹标签采用"查询时计算继承"：文件的有效标签 = 自身标签 ∪ 全部祖先文件夹标签，
// 私有标签打在文件夹上时，文件夹自身及其内部全部子文件夹与文件对非所有者不可见。
// 移动文件 / 上传新文件 / 调整文件夹标签时无需回填数据，可见性始终一致。
type FolderTagRel struct {
	ID         int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	FolderID   int64 `gorm:"column:folder_id;not null;index:idx_folder_tag_rel_folder;uniqueIndex:uniq_folder_tag_rel" json:"folderId"`
	TagID      int64 `gorm:"column:tag_id;not null;index:idx_folder_tag_rel_tag;uniqueIndex:uniq_folder_tag_rel" json:"tagId"`
	CreateTime int64 `gorm:"column:create_time;not null;default:0" json:"createTime"`
}

func (FolderTagRel) TableName() string { return "folder_tag_rel_table" }
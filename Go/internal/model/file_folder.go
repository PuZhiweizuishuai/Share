package model

// FileFolder 文件管理文件夹（表 file_folder_table）。
// 以 parent_id = 0 表示根目录（虚拟目录，不对应数据库记录），支持多级嵌套。
type FileFolder struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ParentID   int64  `gorm:"column:parent_id;not null;default:0;index:idx_folder_parent_id;uniqueIndex:uniq_folder_parent_name" json:"parentId"`
	Name       string `gorm:"column:name;size:191;not null;uniqueIndex:uniq_folder_parent_name" json:"name"`
	CreateTime int64  `gorm:"column:create_time;not null;default:0" json:"createTime"`
	UpdateTime int64  `gorm:"column:update_time;not null;default:0" json:"updateTime"`

	// 以下为查询时动态填充的统计字段，不落库
	FileCount   int64 `gorm:"-" json:"fileCount"`
	FolderCount int64 `gorm:"-" json:"folderCount"`
	TotalSize   int64 `gorm:"-" json:"totalSize"`

	// Tags 文件夹的有效标签（自身 + 祖先继承，继承项带 inherited 标记），查询时动态填充
	Tags []FileTag `gorm:"-" json:"tags"`
}

func (FileFolder) TableName() string { return "file_folder_table" }

// FolderNode 文件夹面包屑节点
type FolderNode struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// FolderFlat 扁平化的文件夹节点（用于移动目标选择）
type FolderFlat struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parentId"`
	Name     string `json:"name"`
	Depth    int    `json:"depth"`
	Path     string `json:"path"`
}

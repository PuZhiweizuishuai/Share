package model

// FolderClosure 文件夹祖先闭包表（表 folder_closure_table）。
// 每行 (folder_id, ancestor_id) 表示 ancestor_id 是 folder_id 的祖先（含自身对）。
// 由 FolderService 在创建 / 移动 / 删除文件夹的同一事务内维护，导入数据后整体重建；
// 私有标签继承、有效标签等查询直接 JOIN 本表，避免每次查询递归展开祖先链。
type FolderClosure struct {
	FolderID   int64 `gorm:"column:folder_id;not null;primaryKey" json:"folderId"`
	AncestorID int64 `gorm:"column:ancestor_id;not null;primaryKey;index:idx_folder_closure_ancestor" json:"ancestorId"`
}

func (FolderClosure) TableName() string { return "folder_closure_table" }
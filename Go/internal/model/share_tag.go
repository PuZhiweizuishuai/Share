package model

// ShareTag 文本分享标签（表 share_tag_table），与文件标签 file_tag_table、旧版分享标签 tag_table 相互独立。
// Private=true 表示私有标签：仅创建者（及管理员）可见，带有该标签的文本分享对其他用户与白名单访客不可见。
type ShareTag struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Name       string `gorm:"column:name;size:100;not null" json:"name"`
	Color      string `gorm:"column:color;size:16;not null;default:#1976D2" json:"color"`
	OwnerID    int64  `gorm:"column:owner_id;not null;default:0;index:idx_share_tag_owner" json:"ownerId"`
	Private    bool   `gorm:"column:is_private;not null;default:false" json:"private"`
	CreateTime int64  `gorm:"column:create_time;not null;default:0" json:"createTime"`
	UpdateTime int64  `gorm:"column:update_time;not null;default:0" json:"updateTime"`

	// 引用该标签的文本分享数，查询时动态填充，不落库
	ShareCount int64 `gorm:"-" json:"shareCount"`
}

func (ShareTag) TableName() string { return "share_tag_table" }

// ShareTagRel 文本分享与标签的多对多关联（表 share_tag_rel_table）
type ShareTagRel struct {
	ID         int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ShareID    int64 `gorm:"column:share_id;not null;index:idx_share_tag_rel_share;uniqueIndex:uniq_share_tag_rel" json:"shareId"`
	TagID      int64 `gorm:"column:tag_id;not null;index:idx_share_tag_rel_tag;uniqueIndex:uniq_share_tag_rel" json:"tagId"`
	CreateTime int64 `gorm:"column:create_time;not null;default:0" json:"createTime"`
}

func (ShareTagRel) TableName() string { return "share_tag_rel_table" }

package model

const (
	UserRoleAdmin = "admin"
	UserRoleUser  = "user"
)

// User 对齐 Spring com.buguagaoshu.share.domain.User（表 user_table），并扩展多用户角色。
type User struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Username   string `gorm:"column:username;size:64;not null;uniqueIndex:uniq_user_username" json:"username"`
	Password   string `gorm:"column:password" json:"password"`
	Nickname   string `gorm:"column:nickname" json:"nickname"`
	Email      string `gorm:"column:email;size:128;not null;default:'';index:idx_user_email" json:"email"`
	Role       string `gorm:"column:role;size:20;not null;default:user" json:"role"`
	CreateTime *int64 `gorm:"column:create_time" json:"createTime"`
	// SessionVersion 会话版本号：修改密码 / 管理员重置密码时递增，
	// 使该用户此前签发的全部会话立即失效（AuthContext 逐请求比对）。不对外序列化。
	SessionVersion int64 `gorm:"column:session_version;not null;default:0" json:"-"`
	// OldPassword 对齐 @Transient，不持久化但出现在 JSON 响应中
	OldPassword string `gorm:"-" json:"oldPassword"`
	// NewUsername 修改密码时可选的新用户名，不持久化，对齐 Spring newUsername
	NewUsername string `gorm:"-" json:"newUsername"`
}

func (User) TableName() string { return "user_table" }

// IsAdmin 是否为管理员（nil 安全）
func (u *User) IsAdmin() bool {
	return u != nil && u.Role == UserRoleAdmin
}

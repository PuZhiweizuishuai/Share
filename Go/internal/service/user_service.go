package service

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"share-go/internal/model"
	"share-go/internal/utils"
)

const (
	// registrationConfigName 注册开关在 config_table 中的配置名
	registrationConfigName = "site.register.enabled"
	minUsernameLen         = 2
	maxUsernameLen         = 32
	maxEmailLen            = 128
	minPasswordLen         = 6
	maxPasswordBytes       = 72
)

var emailPattern = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

// UserService 用户与认证相关业务：登录、注册、用户管理、注册开关
type UserService struct {
	DB *gorm.DB
}

// Save 新建用户（密码加密），对齐 UserServiceImpl.save
func (s *UserService) Save(u *model.User) error {
	if u.Role == "" {
		u.Role = model.UserRoleUser
	}
	u.Password = utils.Encode(u.Password)
	return s.DB.Create(u).Error
}

func sanitizeUser(u *model.User) *model.User {
	if u == nil {
		return nil
	}
	u.Password = ""
	u.OldPassword = ""
	u.NewUsername = ""
	return u
}

// FindByID 按 ID 查找用户
func (s *UserService) FindByID(id int64) (*model.User, error) {
	if id <= 0 {
		return nil, nil
	}
	var u model.User
	err := s.DB.First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByUsername 按用户名查找，未找到返回 nil
func (s *UserService) FindByUsername(username string) (*model.User, error) {
	var u model.User
	err := s.DB.Where("username = ?", username).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ListUsers 返回全部用户（已清除密码等敏感字段）
func (s *UserService) ListUsers() ([]model.User, error) {
	users := make([]model.User, 0)
	if err := s.DB.Order("id ASC").Find(&users).Error; err != nil {
		return nil, err
	}
	for i := range users {
		sanitizeUser(&users[i])
	}
	return users, nil
}

// Login 登录校验，成功返回 password 置空的用户
func (s *UserService) Login(u *model.User) (*model.User, error) {
	sys, err := s.FindByUsername(strings.TrimSpace(u.Username))
	if err != nil {
		return nil, err
	}
	if sys == nil {
		return nil, nil
	}
	if !utils.JudgePassword(u.Password, sys.Password) {
		return nil, nil
	}
	if sys.Role == "" {
		sys.Role = model.UserRoleUser
	}
	return sanitizeUser(sys), nil
}

func validateUsername(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", fmt.Errorf("账号不能为空")
	}
	n := utf8.RuneCountInString(name)
	if n < minUsernameLen || n > maxUsernameLen {
		return "", fmt.Errorf("账号长度需在 %d - %d 个字符之间", minUsernameLen, maxUsernameLen)
	}
	for _, r := range name {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", fmt.Errorf("账号不能包含空格或控制字符")
		}
	}
	return name, nil
}

func validateEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", fmt.Errorf("邮箱不能为空")
	}
	if len(email) > maxEmailLen || !emailPattern.MatchString(email) {
		return "", fmt.Errorf("邮箱格式不正确")
	}
	return email, nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordLen {
		return fmt.Errorf("密码长度不能少于 %d 位", minPasswordLen)
	}
	if len(password) > maxPasswordBytes {
		return fmt.Errorf("密码过长，请控制在 %d 个字节以内", maxPasswordBytes)
	}
	return nil
}

func (s *UserService) usernameExists(username string, excludeID int64) (bool, error) {
	q := s.DB.Model(&model.User{}).Where("LOWER(username) = ?", strings.ToLower(username))
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var cnt int64
	if err := q.Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func (s *UserService) emailExists(email string, excludeID int64) (bool, error) {
	q := s.DB.Model(&model.User{}).Where("LOWER(email) = ?", strings.ToLower(email))
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var cnt int64
	if err := q.Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func (s *UserService) countAdmins() (int64, error) {
	var cnt int64
	if err := s.DB.Model(&model.User{}).Where("role = ?", model.UserRoleAdmin).Count(&cnt).Error; err != nil {
		return 0, err
	}
	return cnt, nil
}

// RegistrationEnabled 查询当前是否开放用户注册（未配置时默认关闭）
func (s *UserService) RegistrationEnabled() (bool, error) {
	var cd model.ConfigData
	err := s.DB.Where("name = ?", registrationConfigName).First(&cd).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	enabled, err := strconv.ParseBool(strings.TrimSpace(cd.ConfigMessage))
	if err != nil {
		return false, nil
	}
	return enabled, nil
}

// SetRegistrationEnabled 设置是否开放用户注册
func (s *UserService) SetRegistrationEnabled(enabled bool) error {
	now := utils.NowMillis()
	value := strconv.FormatBool(enabled)
	var cd model.ConfigData
	err := s.DB.Where("name = ?", registrationConfigName).First(&cd).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		typ := 0
		cd = model.ConfigData{
			Name:          registrationConfigName,
			ConfigMessage: value,
			Type:          &typ,
			CreateTime:    &now,
			UpdateTime:    &now,
		}
		return s.DB.Create(&cd).Error
	}
	if err != nil {
		return err
	}
	cd.ConfigMessage = value
	cd.UpdateTime = &now
	return s.DB.Save(&cd).Error
}

// Register 用户自助注册（受注册开关控制），注册成功返回去除密码的用户信息
func (s *UserService) Register(email, username, password string) (*model.User, error) {
	enabled, err := s.RegistrationEnabled()
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, fmt.Errorf("当前未开放用户注册，请联系管理员")
	}
	return s.createUser(username, email, password, model.UserRoleUser)
}

// CreateUserByAdmin 管理员添加账号
func (s *UserService) CreateUserByAdmin(username, email, password, role string) (*model.User, error) {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		role = model.UserRoleUser
	}
	if role != model.UserRoleUser && role != model.UserRoleAdmin {
		return nil, fmt.Errorf("用户角色不合法")
	}
	return s.createUser(username, email, password, role)
}

func (s *UserService) createUser(username, email, password, role string) (*model.User, error) {
	username, err := validateUsername(username)
	if err != nil {
		return nil, err
	}
	email, err = validateEmail(email)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	if exists, err := s.usernameExists(username, 0); err != nil {
		return nil, err
	} else if exists {
		return nil, fmt.Errorf("账号「%s」已被使用", username)
	}
	if exists, err := s.emailExists(email, 0); err != nil {
		return nil, err
	} else if exists {
		return nil, fmt.Errorf("邮箱「%s」已被注册", email)
	}
	now := utils.NowMillis()
	u := &model.User{
		Username:   username,
		Password:   utils.Encode(password),
		Nickname:   username,
		Email:      email,
		Role:       role,
		CreateTime: &now,
	}
	if err := s.DB.Create(u).Error; err != nil {
		return nil, err
	}
	return sanitizeUser(u), nil
}

// UpdateUserByAdmin 管理员编辑用户：邮箱、角色、重置密码（密码留空表示不修改）
func (s *UserService) UpdateUserByAdmin(id int64, email, role, newPassword string) (*model.User, error) {
	user, err := s.FindByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("用户不存在或已被删除")
	}
	if e := strings.TrimSpace(email); e != "" {
		normalized, err := validateEmail(e)
		if err != nil {
			return nil, err
		}
		if exists, err := s.emailExists(normalized, id); err != nil {
			return nil, err
		} else if exists {
			return nil, fmt.Errorf("邮箱「%s」已被其他账号使用", normalized)
		}
		user.Email = normalized
	}
	if r := strings.ToLower(strings.TrimSpace(role)); r != "" {
		if r != model.UserRoleUser && r != model.UserRoleAdmin {
			return nil, fmt.Errorf("用户角色不合法")
		}
		if user.Role == model.UserRoleAdmin && r != model.UserRoleAdmin {
			cnt, err := s.countAdmins()
			if err != nil {
				return nil, err
			}
			if cnt <= 1 {
				return nil, fmt.Errorf("至少需要保留一个管理员账号")
			}
		}
		user.Role = r
	}
	if newPassword != "" {
		if err := validatePassword(newPassword); err != nil {
			return nil, err
		}
		user.Password = utils.Encode(newPassword)
	}
	if err := s.DB.Save(user).Error; err != nil {
		return nil, err
	}
	return sanitizeUser(user), nil
}

// DeleteUser 管理员删除账号（不能删除自己，且至少保留一个管理员）
func (s *UserService) DeleteUser(id, operatorID int64) error {
	if id == operatorID {
		return fmt.Errorf("不能删除当前登录的账号")
	}
	user, err := s.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return fmt.Errorf("用户不存在或已被删除")
	}
	if user.Role == model.UserRoleAdmin {
		cnt, err := s.countAdmins()
		if err != nil {
			return err
		}
		if cnt <= 1 {
			return fmt.Errorf("至少需要保留一个管理员账号")
		}
	}
	return s.DB.Delete(&model.User{}, id).Error
}

// ChangePassword 修改当前登录用户的密码（可选修改用户名），需校验旧密码
func (s *UserService) ChangePassword(userID int64, oldPassword, newPassword, newUsername string) (*model.User, error) {
	if strings.TrimSpace(newPassword) == "" {
		return nil, fmt.Errorf("新密码不能为空")
	}
	sys, err := s.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if sys == nil {
		return nil, fmt.Errorf("用户不存在或已被删除")
	}
	if !utils.JudgePassword(oldPassword, sys.Password) {
		return nil, fmt.Errorf("旧密码不正确")
	}
	if err := validatePassword(newPassword); err != nil {
		return nil, err
	}
	// 可选修改用户名：提供新用户名且非空时一并更新，提升安全性
	if name := strings.TrimSpace(newUsername); name != "" {
		validName, err := validateUsername(name)
		if err != nil {
			return nil, err
		}
		if strings.ToLower(validName) != strings.ToLower(sys.Username) {
			if exists, err := s.usernameExists(validName, sys.ID); err != nil {
				return nil, err
			} else if exists {
				return nil, fmt.Errorf("账号「%s」已被使用", validName)
			}
		}
		sys.Username = validName
	}
	sys.Password = utils.Encode(newPassword)
	if err := s.DB.Model(sys).Updates(map[string]interface{}{
		"username": sys.Username,
		"password": sys.Password,
	}).Error; err != nil {
		return nil, err
	}
	return sanitizeUser(sys), nil
}

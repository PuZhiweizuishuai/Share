package service

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"share-go/internal/model"
	"share-go/internal/utils"
)

// seeKeyMatches 常量时间比较提取码，杜绝按字符逐位比较产生的时序侧信道；
// 任一侧为空即视为不匹配，避免未设置提取码时被空密码绕过。
func seeKeyMatches(stored, input string) bool {
	if stored == "" || input == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(stored), []byte(input)) == 1
}

// PublicShareService 对齐 Spring PublicShareServiceImpl
type PublicShareService struct {
	DB           *gorm.DB
	ShareService *ShareService
	ViewCount    *ViewCountService
	AesKey       string
}

// PublicShare 创建公开分享，对齐 publicShare
func (s *PublicShareService) PublicShare(sh *model.Share, user *model.User) (*model.Share, error) {
	if sh.ID == nil {
		return nil, fmt.Errorf("分享不存在或已被删除")
	}
	shareById, err := s.ShareService.GetShareById(*sh.ID)
	if err != nil {
		return nil, err
	}
	if shareById == nil {
		return nil, nil
	}
	shareID := idOf(shareById.ID)
	if ok, err := canViewShare(s.DB, shareID, user); err != nil {
		return nil, err
	} else if !ok {
		return nil, fmt.Errorf("无权访问该内容")
	}
	if private, err := shareHasPrivateTags(s.DB, shareID); err != nil {
		return nil, err
	} else if private {
		return nil, fmt.Errorf("包含私有标签的内容不能公开分享")
	}
	shareById.CreatePublicShareUserId = &user.ID
	shareById.PublicUser = utils.BoolPtr(true)
	if sh.HaveUserSeeKey {
		shareById.UserSeeKey = sh.UserSeeKey
		shareById.HaveUserSeeKey = true
	} else {
		shareById.HaveUserSeeKey = false
		// 关闭密码保护时同步清空旧密码，避免残留凭证（与 PublicFile 行为一致）
		shareById.UserSeeKey = ""
	}
	shareById.Url = utils.NewUUID()
	if err := s.ShareService.Update(shareById); err != nil {
		return nil, err
	}
	shareById.UserSeeKey = ""
	return shareById, nil
}

// PublicFile 创建公开文件分享，对齐 publicFile。
// 带有私有标签（含文件夹继承）的文件允许分享，但必须设置访问密码，
// 便于所有者将私有内容定向分享给拿到链接和密码的少数人。
func (s *PublicShareService) PublicFile(fm *model.FileMessage, user *model.User) (*model.FileMessage, error) {
	if fm.ID == nil {
		return nil, fmt.Errorf("文件不存在或已被删除")
	}
	var file model.FileMessage
	if err := s.DB.First(&file, *fm.ID).Error; err != nil {
		return nil, err
	}
	fileID := idOf(file.ID)
	if ok, err := canViewFile(s.DB, fileID, user); err != nil {
		return nil, err
	} else if !ok {
		return nil, fmt.Errorf("无权访问该内容")
	}
	if private, err := fileHasPrivateTags(s.DB, fileID); err != nil {
		return nil, err
	} else if private && (!fm.HaveUserSeeKey || strings.TrimSpace(fm.UserSeeKey) == "") {
		return nil, fmt.Errorf("私有内容分享必须设置访问密码，仅拿到链接和密码的人可以查看")
	}
	file.PublicUser = utils.BoolPtr(true)
	file.CreatePublicShareUserId = &user.ID
	if fm.HaveUserSeeKey {
		file.UserSeeKey = fm.UserSeeKey
		file.HaveUserSeeKey = true
	} else {
		file.HaveUserSeeKey = false
		// 关闭密码保护时同步清空旧密码，避免残留凭证
		file.UserSeeKey = ""
	}
	file.Url = utils.NewUUID()
	if err := s.DB.Save(&file).Error; err != nil {
		return nil, err
	}
	file.UserSeeKey = ""
	return &file, nil
}

// GetPublicShare 获取公开分享，对齐 getPublicShare
func (s *PublicShareService) GetPublicShare(url, password, ip, ua string) (*model.Share, error) {
	sh, err := s.ShareService.GetShareByUrl(url)
	if err != nil {
		return nil, err
	}
	if sh == nil || sh.PublicUser == nil || !*sh.PublicUser {
		return nil, nil
	}
	if private, err := shareHasPrivateTags(s.DB, idOf(sh.ID)); err != nil || private {
		return nil, err
	}
	if sh.HaveUserSeeKey {
		if seeKeyMatches(sh.UserSeeKey, password) {
			s.ViewCount.AddViewCountLog(model.ViewLogTypeShare, idOf(sh.ID), ip, ua)
			sh.ID = nil
			sh.UserSeeKey = utils.Encrypt(utils.NowMillisStr()+"#"+ip, s.AesKey)
			return sh, nil
		}
		return nil, nil
	}
	s.ViewCount.AddViewCountLog(model.ViewLogTypeShare, idOf(sh.ID), ip, ua)
	sh.UserSeeKey = utils.Encrypt(utils.NowMillisStr()+"#"+ip, s.AesKey)
	sh.ID = nil
	return sh, nil
}

// GetPublicFile 获取公开文件，对齐 getPublicFile。
// 私有标签文件仅可通过「链接 + 访问密码」读取，并签发文件级下载凭证
func (s *PublicShareService) GetPublicFile(url, password, ip, ua string) (*model.FileMessage, error) {
	var file model.FileMessage
	err := s.DB.Where("url = ?", url).First(&file).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if file.PublicUser == nil || !*file.PublicUser {
		return nil, nil
	}
	private, perr := fileHasPrivateTags(s.DB, idOf(file.ID))
	if perr != nil {
		return nil, perr
	}
	if private && !file.HaveUserSeeKey {
		// 私有内容未设置访问密码：分享链接视为失效，避免私有内容被匿名读取
		return nil, nil
	}
	if file.HaveUserSeeKey {
		if seeKeyMatches(file.UserSeeKey, password) {
			s.ViewCount.AddViewCountLog(model.ViewLogTypeFile, idOf(file.ID), ip, ua)
			file.UserSeeKey = s.fileShareKey(ip, file.Url, private)
			file.ID = nil
			return &file, nil
		}
		return nil, nil
	}
	file.UserSeeKey = s.fileShareKey(ip, file.Url, private)
	s.ViewCount.AddViewCountLog(model.ViewLogTypeFile, idOf(file.ID), ip, ua)
	file.ID = nil
	return &file, nil
}

// fileShareKey 签发下载凭证：私有分享绑定分享 URL（时间#IP#URL），仅能下载对应文件；
// 普通分享保持通用格式（时间#IP）
func (s *PublicShareService) fileShareKey(ip, url string, private bool) string {
	if private {
		return utils.Encrypt(utils.NowMillisStr()+"#"+ip+"#"+url, s.AesKey)
	}
	return utils.Encrypt(utils.NowMillisStr()+"#"+ip, s.AesKey)
}

// CheckShare 检查公开分享是否存在，对齐 checkShare
func (s *PublicShareService) CheckShare(url string) (*model.Share, error) {
	sh, err := s.ShareService.GetShareByUrl(url)
	if err != nil {
		return nil, err
	}
	if sh == nil || sh.PublicUser == nil || !*sh.PublicUser {
		return nil, nil
	}
	if private, err := shareHasPrivateTags(s.DB, idOf(sh.ID)); err != nil || private {
		return nil, err
	}
	return sh, nil
}

// CheckFile 检查公开文件是否存在，对齐 checkFile。
// 私有分享仅在设置了访问密码时视为有效（访客端展示密码输入页）
func (s *PublicShareService) CheckFile(url string) (*model.FileMessage, error) {
	var file model.FileMessage
	err := s.DB.Where("url = ?", url).First(&file).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if file.PublicUser == nil || !*file.PublicUser {
		return nil, nil
	}
	if private, err := fileHasPrivateTags(s.DB, idOf(file.ID)); err != nil {
		return nil, err
	} else if private && !file.HaveUserSeeKey {
		return nil, nil
	}
	return &file, nil
}

// CancelPublicShare 取消公开分享，对齐 cancelpublicShare
func (s *PublicShareService) CancelPublicShare(sh *model.Share, user *model.User) (bool, error) {
	if sh.ID == nil {
		return false, nil
	}
	shareById, err := s.ShareService.GetShareById(*sh.ID)
	if err != nil {
		return false, err
	}
	if shareById == nil {
		return false, nil
	}
	if ok, err := canViewShare(s.DB, idOf(shareById.ID), user); err != nil {
		return false, err
	} else if !ok {
		return false, nil
	}
	shareById.PublicUser = utils.BoolPtr(false)
	shareById.Url = ""
	shareById.HaveUserSeeKey = false
	shareById.CreatePublicShareUserId = &user.ID
	shareById.UserSeeKey = ""
	if err := s.ShareService.Update(shareById); err != nil {
		return false, err
	}
	return true, nil
}

// CancelPublicFile 取消公开文件，对齐 cancelpublicFile
func (s *PublicShareService) CancelPublicFile(fm *model.FileMessage, user *model.User) (bool, error) {
	if fm.ID == nil {
		return false, nil
	}
	var file model.FileMessage
	if err := s.DB.First(&file, *fm.ID).Error; err != nil {
		return false, err
	}
	if ok, err := canViewFile(s.DB, idOf(file.ID), user); err != nil {
		return false, err
	} else if !ok {
		return false, nil
	}
	file.PublicUser = utils.BoolPtr(false)
	file.Url = ""
	file.HaveUserSeeKey = false
	file.CreatePublicShareUserId = &user.ID
	file.UserSeeKey = ""
	if err := s.DB.Save(&file).Error; err != nil {
		return false, err
	}
	return true, nil
}

func idOf(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

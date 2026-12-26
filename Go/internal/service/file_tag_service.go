package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"share-go/internal/model"
	"share-go/internal/utils"
)

const (
	defaultTagColor  = "#1976D2"
	maxTagNameLen    = 50
	maxTagBatchPairs = 20000
)

var tagColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// FileTagService 文件标签管理：标签 CRUD、文件打标签 / 移除标签、按标签筛选数据支撑
type FileTagService struct {
	DB *gorm.DB
}

func validateTagName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("标签名称不能为空")
	}
	if utf8.RuneCountInString(name) > maxTagNameLen {
		return "", fmt.Errorf("标签名称不能超过 %d 个字符", maxTagNameLen)
	}
	for _, r := range name {
		if r == '\n' || r == '\r' || r == '\t' {
			return "", fmt.Errorf("标签名称不能包含换行或制表符")
		}
	}
	return name, nil
}

func normalizeTagColor(color string) (string, error) {
	color = strings.TrimSpace(color)
	if color == "" {
		return defaultTagColor, nil
	}
	if !tagColorPattern.MatchString(color) {
		return "", fmt.Errorf("标签颜色格式不正确，应为 #RRGGBB")
	}
	return strings.ToUpper(color), nil
}

// tagNameConflict 判断标签名称是否冲突：
//   - 公开标签：只与公开标签比较，保证公开标签名称唯一；
//   - 私有标签：与公开标签及同一用户的私有标签比较，不同用户允许创建同名私有标签。
func tagNameConflict(db *gorm.DB, table string, name string, excludeID int64, private bool, ownerID int64) (bool, error) {
	q := db.Table(table).Where("LOWER(name) = ?", strings.ToLower(name))
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	if private {
		q = q.Where("(COALESCE(is_private, 0) = 0 OR owner_id = ?)", ownerID)
	} else {
		q = q.Where("COALESCE(is_private, 0) = 0")
	}
	var cnt int64
	if err := q.Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// List 返回当前用户可见的文件标签、可见文件数量（含文件夹标签继承的文件）与直接关联的文件夹数
func (s *FileTagService) List(viewer *model.User) ([]model.FileTag, error) {
	tags := make([]model.FileTag, 0)
	q := s.DB.Model(&model.FileTag{}).Order("id ASC")
	q = applyTagVisibility(q, "file_tag_table", viewer)
	if err := q.Find(&tags).Error; err != nil {
		return nil, err
	}
	type countRow struct {
		TagID int64
		Cnt   int64
	}
	rows := make([]countRow, 0)
	cq := s.DB.Table(fileEffectiveTagPairsSQL + " AS er").
		Select("er.tag_id AS tag_id, COUNT(*) AS cnt").
		Joins("JOIN file_table f ON f.id = er.file_id")
	cq = applyFileVisibility(cq, "f", viewer)
	if err := cq.Group("er.tag_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[int64]int64, len(rows))
	for _, r := range rows {
		counts[r.TagID] = r.Cnt
	}
	// 直接打上标签的可见文件夹数
	frows := make([]countRow, 0)
	fq := s.DB.Table("folder_tag_rel_table AS r").
		Select("r.tag_id AS tag_id, COUNT(*) AS cnt").
		Joins("JOIN file_folder_table fo ON fo.id = r.folder_id")
	fq = applyFolderVisibility(fq, "fo", viewer)
	if err := fq.Group("r.tag_id").Scan(&frows).Error; err != nil {
		return nil, err
	}
	folderCounts := make(map[int64]int64, len(frows))
	for _, r := range frows {
		folderCounts[r.TagID] = r.Cnt
	}
	for i := range tags {
		tags[i].FileCount = counts[tags[i].ID]
		tags[i].FolderCount = folderCounts[tags[i].ID]
	}
	return tags, nil
}

// Create 创建标签（需登录；private=true 时仅创建者与管理员可见）
func (s *FileTagService) Create(name, color string, private bool, viewer *model.User) (*model.FileTag, error) {
	if viewer == nil {
		return nil, fmt.Errorf("请先登录后再管理标签")
	}
	name, err := validateTagName(name)
	if err != nil {
		return nil, err
	}
	color, err = normalizeTagColor(color)
	if err != nil {
		return nil, err
	}
	ownerID := int64(0)
	if private {
		ownerID = viewer.ID
	}
	exists, err := tagNameConflict(s.DB, "file_tag_table", name, 0, private, ownerID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("标签「%s」已存在", name)
	}
	now := utils.NowMillis()
	tag := &model.FileTag{
		Name:       name,
		Color:      color,
		OwnerID:    ownerID,
		Private:    private,
		CreateTime: now,
		UpdateTime: now,
	}
	if err := s.DB.Create(tag).Error; err != nil {
		return nil, err
	}
	return tag, nil
}

// Update 修改标签名称与颜色（需登录）
func (s *FileTagService) Update(id int64, name, color string, viewer *model.User) (*model.FileTag, error) {
	if viewer == nil {
		return nil, fmt.Errorf("请先登录后再管理标签")
	}
	if id <= 0 {
		return nil, fmt.Errorf("标签不存在或已被删除")
	}
	var tag model.FileTag
	if err := s.DB.First(&tag, id).Error; err != nil {
		return nil, fmt.Errorf("标签不存在或已被删除")
	}
	if !canManageTag(tag.Private, tag.OwnerID, viewer) {
		return nil, fmt.Errorf("无权修改该标签")
	}
	name, err := validateTagName(name)
	if err != nil {
		return nil, err
	}
	color, err = normalizeTagColor(color)
	if err != nil {
		return nil, err
	}
	exists, err := tagNameConflict(s.DB, "file_tag_table", name, id, tag.Private, tag.OwnerID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("标签「%s」已存在", name)
	}
	tag.Name = name
	tag.Color = color
	tag.UpdateTime = utils.NowMillis()
	if err := s.DB.Save(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

// Delete 删除标签并解除其与全部文件、文件夹的关联（需登录）
func (s *FileTagService) Delete(id int64, viewer *model.User) error {
	if viewer == nil {
		return fmt.Errorf("请先登录后再管理标签")
	}
	if id <= 0 {
		return fmt.Errorf("标签不存在或已被删除")
	}
	var tag model.FileTag
	if err := s.DB.First(&tag, id).Error; err != nil {
		return fmt.Errorf("标签不存在或已被删除")
	}
	if !canManageTag(tag.Private, tag.OwnerID, viewer) {
		return fmt.Errorf("无权删除该标签")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tag_id = ?", id).Delete(&model.FileTagRel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("tag_id = ?", id).Delete(&model.FolderTagRel{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.FileTag{}, id).Error
	})
}

// Apply 批量调整文件标签。mode:
//   - add：为指定文件追加标签（已存在则忽略）
//   - remove：移除指定文件上的指定标签
//   - replace：用给定标签集合整体替换这些文件的标签（tagIDs 为空表示清空标签）
//
// 仅允许登录用户操作当前用户可见的文件，且只能使用当前用户可见的标签（私有标签仅所有者可用）。
// 返回受影响的文件数量。
func (s *FileTagService) Apply(fileIDs, tagIDs []int64, mode string, viewer *model.User) (int, error) {
	if viewer == nil {
		return 0, fmt.Errorf("请先登录后再管理标签")
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "add" && mode != "remove" && mode != "replace" {
		return 0, fmt.Errorf("不支持的标签操作类型")
	}
	fileIDs = dedupPositiveIDs(fileIDs)
	tagIDs = dedupPositiveIDs(tagIDs)
	if len(fileIDs) == 0 {
		return 0, fmt.Errorf("请选择要操作的文件")
	}
	if (mode == "add" || mode == "remove") && len(tagIDs) == 0 {
		return 0, fmt.Errorf("请选择标签")
	}
	if len(fileIDs)*max(1, len(tagIDs)) > maxTagBatchPairs {
		return 0, fmt.Errorf("单次批量操作数量过大，请分批操作")
	}

	if err := s.ensureFilesVisible(fileIDs, viewer); err != nil {
		return 0, err
	}
	if len(tagIDs) > 0 {
		if err := s.ensureTagsAssignable(tagIDs, viewer); err != nil {
			return 0, err
		}
	}

	now := utils.NowMillis()
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		switch mode {
		case "replace":
			for _, chunk := range chunkInt64(fileIDs, 400) {
				if err := tx.Where("file_id IN ?", chunk).Delete(&model.FileTagRel{}).Error; err != nil {
					return err
				}
			}
			return insertTagRels(tx, fileIDs, tagIDs, now)
		case "add":
			return insertTagRels(tx, fileIDs, tagIDs, now)
		case "remove":
			for _, chunk := range chunkInt64(fileIDs, 400) {
				if err := tx.Where("file_id IN ? AND tag_id IN ?", chunk, tagIDs).
					Delete(&model.FileTagRel{}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(fileIDs), nil
}

// ApplyFolders 批量调整文件夹标签。mode 语义与 Apply 一致（add / remove / replace）。
// 文件夹标签会沿祖先链被内部全部子文件夹与文件继承：私有标签使整个文件夹内容仅所有者可见。
// replace 仅替换文件夹自身的标签，不影响从上级文件夹继承的标签。
// 仅允许登录用户操作当前用户可见的文件夹与标签，返回受影响的文件夹数量。
func (s *FileTagService) ApplyFolders(folderIDs, tagIDs []int64, mode string, viewer *model.User) (int, error) {
	if viewer == nil {
		return 0, fmt.Errorf("请先登录后再管理标签")
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "add" && mode != "remove" && mode != "replace" {
		return 0, fmt.Errorf("不支持的标签操作类型")
	}
	folderIDs = dedupPositiveIDs(folderIDs)
	tagIDs = dedupPositiveIDs(tagIDs)
	if len(folderIDs) == 0 {
		return 0, fmt.Errorf("请选择要操作的文件夹")
	}
	if (mode == "add" || mode == "remove") && len(tagIDs) == 0 {
		return 0, fmt.Errorf("请选择标签")
	}
	if len(folderIDs)*max(1, len(tagIDs)) > maxTagBatchPairs {
		return 0, fmt.Errorf("单次批量操作数量过大，请分批操作")
	}

	if err := s.ensureFoldersVisible(folderIDs, viewer); err != nil {
		return 0, err
	}
	if len(tagIDs) > 0 {
		if err := s.ensureTagsAssignable(tagIDs, viewer); err != nil {
			return 0, err
		}
	}

	now := utils.NowMillis()
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		switch mode {
		case "replace":
			for _, chunk := range chunkInt64(folderIDs, 400) {
				if err := tx.Where("folder_id IN ?", chunk).Delete(&model.FolderTagRel{}).Error; err != nil {
					return err
				}
			}
			return insertFolderTagRels(tx, folderIDs, tagIDs, now)
		case "add":
			return insertFolderTagRels(tx, folderIDs, tagIDs, now)
		case "remove":
			for _, chunk := range chunkInt64(folderIDs, 400) {
				if err := tx.Where("folder_id IN ? AND tag_id IN ?", chunk, tagIDs).
					Delete(&model.FolderTagRel{}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(folderIDs), nil
}

func (s *FileTagService) ensureFoldersVisible(ids []int64, viewer *model.User) error {
	var found []int64
	for _, chunk := range chunkInt64(ids, 400) {
		var part []int64
		q := s.DB.Model(&model.FileFolder{}).Where("id IN ?", chunk)
		q = applyFolderVisibility(q, "file_folder_table", viewer)
		if err := q.Pluck("id", &part).Error; err != nil {
			return err
		}
		found = append(found, part...)
	}
	if len(found) != len(ids) {
		return fmt.Errorf("部分文件夹不存在或无权操作")
	}
	return nil
}

func (s *FileTagService) ensureFilesVisible(ids []int64, viewer *model.User) error {
	var found []int64
	for _, chunk := range chunkInt64(ids, 400) {
		var part []int64
		q := s.DB.Model(&model.FileMessage{}).Where("id IN ?", chunk)
		q = applyFileVisibility(q, "file_table", viewer)
		if err := q.Pluck("id", &part).Error; err != nil {
			return err
		}
		found = append(found, part...)
	}
	if len(found) != len(ids) {
		return fmt.Errorf("部分文件不存在或无权操作")
	}
	return nil
}

func (s *FileTagService) ensureTagsAssignable(ids []int64, viewer *model.User) error {
	var found []int64
	for _, chunk := range chunkInt64(ids, 400) {
		var part []int64
		q := s.DB.Model(&model.FileTag{}).Where("id IN ?", chunk)
		q = applyTagVisibility(q, "file_tag_table", viewer)
		if err := q.Pluck("id", &part).Error; err != nil {
			return err
		}
		found = append(found, part...)
	}
	if len(found) != len(ids) {
		return fmt.Errorf("部分标签不存在或无权使用")
	}
	return nil
}

func insertTagRels(tx *gorm.DB, fileIDs, tagIDs []int64, now int64) error {
	if len(tagIDs) == 0 {
		return nil
	}
	batch := make([]model.FileTagRel, 0, min(len(fileIDs)*len(tagIDs), 200))
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
			return err
		}
		batch = batch[:0]
		return nil
	}
	for _, fid := range fileIDs {
		for _, tid := range tagIDs {
			batch = append(batch, model.FileTagRel{FileID: fid, TagID: tid, CreateTime: now})
			if len(batch) >= 200 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	return flush()
}

func insertFolderTagRels(tx *gorm.DB, folderIDs, tagIDs []int64, now int64) error {
	if len(tagIDs) == 0 {
		return nil
	}
	batch := make([]model.FolderTagRel, 0, min(len(folderIDs)*len(tagIDs), 200))
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
			return err
		}
		batch = batch[:0]
		return nil
	}
	for _, fid := range folderIDs {
		for _, tid := range tagIDs {
			batch = append(batch, model.FolderTagRel{FolderID: fid, TagID: tid, CreateTime: now})
			if len(batch) >= 200 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	return flush()
}

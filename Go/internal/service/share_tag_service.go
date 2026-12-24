package service

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"share-go/internal/model"
	"share-go/internal/utils"
)

// ShareTagService 文本分享标签管理：标签 CRUD、分享打标签 / 移除标签、按标签筛选数据支撑
type ShareTagService struct {
	DB *gorm.DB
}

// List 返回当前用户可见的文本分享标签及可见分享数量
func (s *ShareTagService) List(viewer *model.User) ([]model.ShareTag, error) {
	tags := make([]model.ShareTag, 0)
	q := s.DB.Model(&model.ShareTag{}).Order("id ASC")
	q = applyTagVisibility(q, "share_tag_table", viewer)
	if err := q.Find(&tags).Error; err != nil {
		return nil, err
	}
	type countRow struct {
		TagID int64
		Cnt   int64
	}
	rows := make([]countRow, 0)
	cq := s.DB.Table("share_tag_rel_table AS r").
		Select("r.tag_id AS tag_id, COUNT(*) AS cnt").
		Joins("JOIN share_table s ON s.id = r.share_id")
	cq = applyShareVisibility(cq, "s", viewer)
	if err := cq.Group("r.tag_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[int64]int64, len(rows))
	for _, r := range rows {
		counts[r.TagID] = r.Cnt
	}
	for i := range tags {
		tags[i].ShareCount = counts[tags[i].ID]
	}
	return tags, nil
}

// Create 创建文本分享标签（需登录；private=true 时仅创建者与管理员可见）
func (s *ShareTagService) Create(name, color string, private bool, viewer *model.User) (*model.ShareTag, error) {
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
	exists, err := tagNameConflict(s.DB, "share_tag_table", name, 0, private, ownerID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("标签「%s」已存在", name)
	}
	now := utils.NowMillis()
	tag := &model.ShareTag{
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
func (s *ShareTagService) Update(id int64, name, color string, viewer *model.User) (*model.ShareTag, error) {
	if viewer == nil {
		return nil, fmt.Errorf("请先登录后再管理标签")
	}
	if id <= 0 {
		return nil, fmt.Errorf("标签不存在或已被删除")
	}
	var tag model.ShareTag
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
	exists, err := tagNameConflict(s.DB, "share_tag_table", name, id, tag.Private, tag.OwnerID)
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

// Delete 删除标签并解除其与全部文本分享的关联（需登录）
func (s *ShareTagService) Delete(id int64, viewer *model.User) error {
	if viewer == nil {
		return fmt.Errorf("请先登录后再管理标签")
	}
	if id <= 0 {
		return fmt.Errorf("标签不存在或已被删除")
	}
	var tag model.ShareTag
	if err := s.DB.First(&tag, id).Error; err != nil {
		return fmt.Errorf("标签不存在或已被删除")
	}
	if !canManageTag(tag.Private, tag.OwnerID, viewer) {
		return fmt.Errorf("无权删除该标签")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tag_id = ?", id).Delete(&model.ShareTagRel{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.ShareTag{}, id).Error
	})
}

// Apply 批量调整文本分享标签。mode:
//   - add：为指定分享追加标签（已存在则忽略）
//   - remove：移除指定分享上的指定标签
//   - replace：用给定标签集合整体替换这些分享的标签（tagIDs 为空表示清空标签）
//
// 仅允许登录用户操作当前用户可见的分享，且只能使用当前用户可见的标签（私有标签仅所有者可用）。
// 返回受影响的分享数量。
func (s *ShareTagService) Apply(shareIDs, tagIDs []int64, mode string, viewer *model.User) (int, error) {
	if viewer == nil {
		return 0, fmt.Errorf("请先登录后再管理标签")
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "add" && mode != "remove" && mode != "replace" {
		return 0, fmt.Errorf("不支持的标签操作类型")
	}
	shareIDs = dedupPositiveIDs(shareIDs)
	tagIDs = dedupPositiveIDs(tagIDs)
	if len(shareIDs) == 0 {
		return 0, fmt.Errorf("请选择要操作的分享")
	}
	if (mode == "add" || mode == "remove") && len(tagIDs) == 0 {
		return 0, fmt.Errorf("请选择标签")
	}
	if len(shareIDs)*max(1, len(tagIDs)) > maxTagBatchPairs {
		return 0, fmt.Errorf("单次批量操作数量过大，请分批操作")
	}

	if err := s.ensureSharesVisible(shareIDs, viewer); err != nil {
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
			for _, chunk := range chunkInt64(shareIDs, 400) {
				if err := tx.Where("share_id IN ?", chunk).Delete(&model.ShareTagRel{}).Error; err != nil {
					return err
				}
			}
			return insertShareTagRels(tx, shareIDs, tagIDs, now)
		case "add":
			return insertShareTagRels(tx, shareIDs, tagIDs, now)
		case "remove":
			for _, chunk := range chunkInt64(shareIDs, 400) {
				if err := tx.Where("share_id IN ? AND tag_id IN ?", chunk, tagIDs).
					Delete(&model.ShareTagRel{}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(shareIDs), nil
}

func (s *ShareTagService) ensureSharesVisible(ids []int64, viewer *model.User) error {
	var found []int64
	for _, chunk := range chunkInt64(ids, 400) {
		var part []int64
		q := s.DB.Model(&model.Share{}).Where("id IN ?", chunk)
		q = applyShareVisibility(q, "share_table", viewer)
		if err := q.Pluck("id", &part).Error; err != nil {
			return err
		}
		found = append(found, part...)
	}
	if len(found) != len(ids) {
		return fmt.Errorf("部分分享不存在或无权操作")
	}
	return nil
}

func (s *ShareTagService) ensureTagsAssignable(ids []int64, viewer *model.User) error {
	var found []int64
	for _, chunk := range chunkInt64(ids, 400) {
		var part []int64
		q := s.DB.Model(&model.ShareTag{}).Where("id IN ?", chunk)
		q = applyTagVisibility(q, "share_tag_table", viewer)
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

func insertShareTagRels(tx *gorm.DB, shareIDs, tagIDs []int64, now int64) error {
	if len(tagIDs) == 0 {
		return nil
	}
	batch := make([]model.ShareTagRel, 0, min(len(shareIDs)*len(tagIDs), 200))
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
	for _, sid := range shareIDs {
		for _, tid := range tagIDs {
			batch = append(batch, model.ShareTagRel{ShareID: sid, TagID: tid, CreateTime: now})
			if len(batch) >= 200 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	return flush()
}

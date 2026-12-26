package service

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"share-go/internal/model"
	"share-go/internal/utils"
)

// ShareService 对齐 Spring ShareServiceImpl，并扩展文本分享标签与筛选能力
type ShareService struct {
	DB *gorm.DB
}

// ShareQuery 文本分享列表查询条件（关键词、标签、未标签、公开状态筛选与排序）
type ShareQuery struct {
	Page       int
	Size       int
	Key        string
	TagIDs     []int64
	Untagged   bool
	PublicOnly bool
	Sort       string
	Order      string
	// Viewer 当前访问者，用于按私有标签过滤可见内容；nil 表示未登录访客
	Viewer *model.User
}

func normalizeShareQuery(q *ShareQuery) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 20
	}
	if q.Size > 100 {
		q.Size = 100
	}
	if len(q.TagIDs) > 0 {
		seen := make(map[int64]bool, len(q.TagIDs))
		dedup := make([]int64, 0, len(q.TagIDs))
		for _, id := range q.TagIDs {
			if id > 0 && !seen[id] {
				seen[id] = true
				dedup = append(dedup, id)
			}
		}
		q.TagIDs = dedup
	}
}

func orderShareClause(sortField, order string) string {
	dir := "DESC"
	if strings.EqualFold(order, "asc") {
		dir = "ASC"
	}
	switch sortField {
	case "createTime", "time":
		return "create_time " + dir + ", id DESC"
	default:
		return "create_time DESC, id DESC"
	}
}

// applyShareFilters 为文本分享列表构造统一的 WHERE 条件
func applyShareFilters(q *gorm.DB, sq *ShareQuery) *gorm.DB {
	q = applyShareVisibility(q, "share_table", sq.Viewer)
	if sq.PublicOnly {
		q = q.Where("share_table.public_user = ?", true)
	}
	if key := strings.TrimSpace(sq.Key); key != "" {
		pattern := likePattern(key)
		tagCond, tagArgs := tagVisibilitySQL("t", sq.Viewer)
		args := []interface{}{pattern, pattern}
		args = append(args, tagArgs...)
		q = q.Where(`(
			COALESCE(share_table.data, '') LIKE ? ESCAPE '/'
			OR share_table.id IN (
				SELECT r.share_id FROM share_tag_rel_table r
				JOIN share_tag_table t ON t.id = r.tag_id
				WHERE t.name LIKE ? ESCAPE '/' AND `+tagCond+`
			)
		)`, args...)
	}
	if len(sq.TagIDs) > 0 {
		tagCond, tagArgs := tagVisibilitySQL("t", sq.Viewer)
		args := []interface{}{sq.TagIDs}
		args = append(args, tagArgs...)
		args = append(args, len(sq.TagIDs))
		q = q.Where(`share_table.id IN (
			SELECT r.share_id FROM share_tag_rel_table r
			JOIN share_tag_table t ON t.id = r.tag_id
			WHERE r.tag_id IN ? AND `+tagCond+`
			GROUP BY r.share_id
			HAVING COUNT(DISTINCT r.tag_id) = ?
		)`, args...)
	}
	if sq.Untagged {
		q = q.Where("NOT EXISTS (SELECT 1 FROM share_tag_rel_table r WHERE r.share_id = share_table.id)")
	}
	return q
}

// ListShares 分页查询文本分享（支持关键词、标签、未标签、公开状态筛选与排序），并附带标签列表
func (s *ShareService) ListShares(sq *ShareQuery) (*model.PageResult, error) {
	if sq == nil {
		sq = &ShareQuery{}
	}
	normalizeShareQuery(sq)

	q := applyShareFilters(s.DB.Model(&model.Share{}), sq)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	shares := make([]model.Share, 0)
	if err := q.Order(orderShareClause(sq.Sort, sq.Order)).
		Offset((sq.Page - 1) * sq.Size).Limit(sq.Size).Find(&shares).Error; err != nil {
		return nil, err
	}
	items, err := s.attachShareTags(shares, sq.Viewer)
	if err != nil {
		return nil, err
	}
	return &model.PageResult{
		Content: items,
		Page: model.PageMeta{
			Size:          sq.Size,
			Number:        sq.Page - 1,
			TotalElements: total,
			TotalPages:    totalPages(total, sq.Size),
		},
	}, nil
}

// attachShareTags 批量填充文本分享关联的可见标签（避免 N+1 查询）
func (s *ShareService) attachShareTags(shares []model.Share, viewer *model.User) ([]model.ShareItem, error) {
	items := make([]model.ShareItem, len(shares))
	if len(shares) == 0 {
		return items, nil
	}
	shareIDs := make([]int64, 0, len(shares))
	for i := range shares {
		items[i] = model.ShareItem{Share: shares[i], Tags: []model.ShareTag{}}
		if shares[i].ID != nil {
			shareIDs = append(shareIDs, *shares[i].ID)
		}
	}
	if len(shareIDs) == 0 {
		return items, nil
	}

	type relRow struct {
		ShareID int64
		TagID   int64
	}
	relByShare := make(map[int64][]int64, len(shareIDs))
	tagSeen := make(map[int64]bool)
	allTagIDs := make([]int64, 0)
	for _, chunk := range chunkInt64(shareIDs, 400) {
		var rels []relRow
		if err := s.DB.Table("share_tag_rel_table").
			Select("share_id, tag_id").
			Where("share_id IN ?", chunk).
			Order("tag_id ASC").
			Scan(&rels).Error; err != nil {
			return nil, err
		}
		for _, r := range rels {
			relByShare[r.ShareID] = append(relByShare[r.ShareID], r.TagID)
			if !tagSeen[r.TagID] {
				tagSeen[r.TagID] = true
				allTagIDs = append(allTagIDs, r.TagID)
			}
		}
	}
	if len(allTagIDs) == 0 {
		return items, nil
	}

	var tags []model.ShareTag
	tq := s.DB.Model(&model.ShareTag{}).Where("id IN ?", allTagIDs)
	tq = applyTagVisibility(tq, "share_tag_table", viewer)
	if err := tq.Find(&tags).Error; err != nil {
		return nil, err
	}
	tagMap := make(map[int64]model.ShareTag, len(tags))
	for _, t := range tags {
		tagMap[t.ID] = t
	}
	for i := range items {
		if items[i].ID == nil {
			continue
		}
		for _, tid := range relByShare[*items[i].ID] {
			if t, ok := tagMap[tid]; ok {
				items[i].Tags = append(items[i].Tags, t)
			}
		}
	}
	return items, nil
}

// FindShareList 分页查询分享列表，对齐 findShareList
func (s *ShareService) FindShareList(page, size int, key string) (*model.PageResult, error) {
	return s.ListShares(&ShareQuery{Page: page, Size: size, Key: key})
}

// FindPublicShareList 分页查询已公开共享的文本列表（public_user = true），用于已共享管理
func (s *ShareService) FindPublicShareList(page, size int, viewer *model.User) (*model.PageResult, error) {
	return s.ListShares(&ShareQuery{Page: page, Size: size, PublicOnly: true, Viewer: viewer})
}

// GetShareById 按 id 查询
func (s *ShareService) GetShareById(id int64) (*model.Share, error) {
	var sh model.Share
	err := s.DB.First(&sh, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sh, nil
}

// GetShareByUrl 按 url 查询
func (s *ShareService) GetShareByUrl(url string) (*model.Share, error) {
	var sh model.Share
	err := s.DB.Where("url = ?", url).First(&sh).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sh, nil
}

// Save 新建分享并绑定标签，对齐 ShareServiceImpl.save（id 必须为空，editType 必须 0 或 1）
// tagIDs 只能使用当前访问者可见的标签（私有标签仅所有者可用）。
func (s *ShareService) Save(sh *model.Share, tagIDs []int64, viewer *model.User) error {
	if sh.ID != nil {
		return fmt.Errorf("保存失败！")
	}
	et := -1
	if sh.EditType != nil {
		et = *sh.EditType
	}
	if et != 0 && et != 1 {
		return fmt.Errorf("编辑器格式设置错误！")
	}
	tagIDs = dedupPositiveIDs(tagIDs)
	if len(tagIDs) > 0 && viewer == nil {
		return fmt.Errorf("请先登录后再使用标签")
	}
	if len(tagIDs) > 0 {
		var cnt int64
		q := s.DB.Model(&model.ShareTag{}).Where("id IN ?", tagIDs)
		q = applyTagVisibility(q, "share_tag_table", viewer)
		if err := q.Count(&cnt).Error; err != nil {
			return err
		}
		if int(cnt) != len(tagIDs) {
			return fmt.Errorf("部分标签不存在或无权使用")
		}
	}
	now := utils.NowMillis()
	sh.CreateTime = &now
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(sh).Error; err != nil {
			return err
		}
		if len(tagIDs) == 0 {
			return nil
		}
		if sh.ID == nil || *sh.ID <= 0 {
			return fmt.Errorf("保存失败！")
		}
		return insertShareTagRels(tx, []int64{*sh.ID}, tagIDs, now)
	})
}

// Delete 删除分享及其标签关联，对齐 ShareServiceImpl.delete；
// 带有他人私有标签且对当前用户不可见的分享拒绝删除。
func (s *ShareService) Delete(sh *model.Share, viewer *model.User) int {
	if sh.ID == nil || *sh.ID < 0 {
		return model.StatusErrorShareId
	}
	var existing model.Share
	if err := s.DB.First(&existing, *sh.ID).Error; err == nil {
		if ok, err := canViewShare(s.DB, *sh.ID, viewer); err != nil || !ok {
			return model.StatusForbidden
		}
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("share_id = ?", *sh.ID).Delete(&model.ShareTagRel{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Share{}, *sh.ID).Error
	})
	if err != nil {
		return 500
	}
	return model.StatusSuccess
}

// Update 按字段白名单更新分享：仅允许内容与分享状态字段，不允许覆盖主键、创建时间等。
// 仅供服务内部调用（PublicShare / CancelPublicShare），调用方必须先从数据库加载完整记录
// 并完成可见性校验；不得直接绑定 HTTP 请求体调用，防止越权与批量赋值。
func (s *ShareService) Update(sh *model.Share) error {
	if sh.ID == nil || *sh.ID <= 0 {
		return fmt.Errorf("分享不存在或已被删除")
	}
	return s.DB.Model(&model.Share{}).Where("id = ?", *sh.ID).Updates(map[string]interface{}{
		"data":                        sh.Data,
		"edit_type":                   sh.EditType,
		"lock":                        sh.Lock,
		"password":                    sh.Password,
		"public_user":                 sh.PublicUser,
		"url":                         sh.Url,
		"have_user_see_key":           sh.HaveUserSeeKey,
		"user_see_key":                sh.UserSeeKey,
		"create_public_share_user_id": sh.CreatePublicShareUserId,
		"tag_id":                      sh.TagId,
	}).Error
}

func totalPages(total int64, size int) int {
	if size <= 0 {
		return 0
	}
	p := int(total) / size
	if int(total)%size != 0 {
		p++
	}
	return p
}

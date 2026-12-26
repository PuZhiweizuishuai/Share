package service

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"share-go/internal/model"
	"share-go/internal/utils"
)

const (
	// RootFolderID 根目录（虚拟目录，不对应数据库记录）
	RootFolderID     int64 = 0
	maxFolderDepth         = 16
	maxFolderNameLen       = 100
)

// FolderService 文件夹管理：创建、重命名、移动、递归删除、列表与面包屑
type FolderService struct {
	DB    *gorm.DB
	Files *FileService
}

func validateFolderName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("文件夹名称不能为空")
	}
	if utf8.RuneCountInString(name) > maxFolderNameLen {
		return "", fmt.Errorf("文件夹名称不能超过 %d 个字符", maxFolderNameLen)
	}
	if name == "." || name == ".." {
		return "", fmt.Errorf("文件夹名称不合法")
	}
	if strings.ContainsAny(name, `\/:*?"<>|`) {
		return "", fmt.Errorf(`文件夹名称不能包含 \ / : * ? " < > |`)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("文件夹名称不能包含控制字符")
		}
	}
	return name, nil
}

func (s *FolderService) findFolder(id int64) (*model.FileFolder, error) {
	if id <= 0 {
		return nil, fmt.Errorf("文件夹不存在或已被删除")
	}
	var f model.FileFolder
	if err := s.DB.First(&f, id).Error; err != nil {
		return nil, fmt.Errorf("文件夹不存在或已被删除")
	}
	return &f, nil
}

func (s *FolderService) nameExists(parentID int64, name string, excludeID int64) (bool, error) {
	q := s.DB.Model(&model.FileFolder{}).
		Where("parent_id = ? AND LOWER(name) = ?", parentID, strings.ToLower(name))
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var cnt int64
	if err := q.Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// folderDepth 计算文件夹深度：根目录为 0，根目录下第一层为 1
func (s *FolderService) folderDepth(id int64) (int, error) {
	depth := 0
	cur := id
	seen := make(map[int64]bool)
	for cur != 0 {
		if seen[cur] || depth > maxFolderDepth*2 {
			return 0, fmt.Errorf("文件夹层级数据异常")
		}
		seen[cur] = true
		var f model.FileFolder
		if err := s.DB.Select("id", "parent_id").First(&f, cur).Error; err != nil {
			return 0, fmt.Errorf("文件夹不存在或已被删除")
		}
		cur = f.ParentID
		depth++
	}
	return depth, nil
}

// subtreeHeight 计算以 id 为根的子树高度（仅自身为 1）
func (s *FolderService) subtreeHeight(id int64) int {
	height := 0
	frontier := []int64{id}
	seen := map[int64]bool{id: true}
	for len(frontier) > 0 && height <= maxFolderDepth {
		height++
		var children []int64
		if err := s.DB.Model(&model.FileFolder{}).Where("parent_id IN ?", frontier).Pluck("id", &children).Error; err != nil {
			break
		}
		next := make([]int64, 0, len(children))
		for _, cid := range children {
			if !seen[cid] {
				seen[cid] = true
				next = append(next, cid)
			}
		}
		frontier = next
	}
	return height
}

// ListChildren 查询指定目录下对当前用户可见的直接子文件夹（带可见文件数/子目录数/总大小统计与有效标签）
// 以及当前目录面包屑。当前目录本身不可见（他人私有）时按不存在处理。
func (s *FolderService) ListChildren(parentID int64, viewer *model.User) ([]model.FileFolder, []model.FolderNode, error) {
	if parentID < 0 {
		parentID = 0
	}
	breadcrumb := make([]model.FolderNode, 0, 4)
	breadcrumb = append(breadcrumb, model.FolderNode{ID: RootFolderID, Name: "全部文件"})

	// 当前目录祖先链（自顶向下，不含根目录），用于可见性校验与标签继承展示
	chainIDs := make([]int64, 0, 4)
	if parentID != 0 {
		chain := make([]model.FolderNode, 0, 4)
		cur := parentID
		seen := make(map[int64]bool)
		for cur != 0 {
			if seen[cur] || len(chain) > maxFolderDepth+2 {
				return nil, nil, fmt.Errorf("文件夹层级数据异常")
			}
			seen[cur] = true
			var f model.FileFolder
			if err := s.DB.Select("id", "name", "parent_id").First(&f, cur).Error; err != nil {
				return nil, nil, fmt.Errorf("文件夹不存在或已被删除")
			}
			chain = append(chain, model.FolderNode{ID: f.ID, Name: f.Name})
			cur = f.ParentID
		}
		if ok, err := canViewFolder(s.DB, parentID, viewer); err != nil {
			return nil, nil, err
		} else if !ok {
			return nil, nil, fmt.Errorf("文件夹不存在或已被删除")
		}
		for i := len(chain) - 1; i >= 0; i-- {
			breadcrumb = append(breadcrumb, chain[i])
			chainIDs = append(chainIDs, chain[i].ID)
		}
	}

	folders := make([]model.FileFolder, 0)
	fq := s.DB.Model(&model.FileFolder{}).Where("parent_id = ?", parentID)
	fq = applyFolderVisibility(fq, "file_folder_table", viewer)
	if err := fq.Order("LOWER(name) ASC, id ASC").Find(&folders).Error; err != nil {
		return nil, nil, err
	}
	if len(folders) == 0 {
		return folders, breadcrumb, nil
	}

	ids := make([]int64, 0, len(folders))
	for _, f := range folders {
		ids = append(ids, f.ID)
	}

	// 可见子文件夹数量
	type folderCountRow struct {
		ParentID int64
		Cnt      int64
	}
	folderCounts := make(map[int64]int64)
	for _, chunk := range chunkInt64(ids, 400) {
		var rows []folderCountRow
		cq := s.DB.Model(&model.FileFolder{}).
			Select("parent_id, COUNT(*) AS cnt").
			Where("parent_id IN ?", chunk)
		cq = applyFolderVisibility(cq, "file_folder_table", viewer)
		if err := cq.Group("parent_id").Scan(&rows).Error; err != nil {
			return nil, nil, err
		}
		for _, r := range rows {
			folderCounts[r.ParentID] = r.Cnt
		}
	}

	// 文件数量与总大小
	type fileCountRow struct {
		FolderID int64
		Cnt      int64
		Total    int64
	}
	fileCounts := make(map[int64]fileCountRow)
	for _, chunk := range chunkInt64(ids, 400) {
		var rows []fileCountRow
		q := s.DB.Model(&model.FileMessage{}).
			Select("folder_id, COUNT(*) AS cnt, COALESCE(SUM(size), 0) AS total").
			Where("folder_id IN ?", chunk)
		q = applyFileVisibility(q, "file_table", viewer)
		if err := q.Group("folder_id").Scan(&rows).Error; err != nil {
			return nil, nil, err
		}
		for _, r := range rows {
			fileCounts[r.FolderID] = r
		}
	}

	for i := range folders {
		folders[i].FolderCount = folderCounts[folders[i].ID]
		if fc, ok := fileCounts[folders[i].ID]; ok {
			folders[i].FileCount = fc.Cnt
			folders[i].TotalSize = fc.Total
		}
	}
	if err := s.attachFolderTags(folders, chainIDs, viewer); err != nil {
		return nil, nil, err
	}
	return folders, breadcrumb, nil
}

// attachFolderTags 批量填充文件夹的有效标签：自身标签 + 祖先文件夹继承标签（继承项带 inherited 标记）。
// chainIDs 为当前目录自顶向下的祖先链（不含根目录），列表中文件夹共享同一祖先链。
func (s *FolderService) attachFolderTags(folders []model.FileFolder, chainIDs []int64, viewer *model.User) error {
	if len(folders) == 0 {
		return nil
	}
	for i := range folders {
		folders[i].Tags = make([]model.FileTag, 0)
	}
	ids := make([]int64, 0, len(folders)+len(chainIDs))
	for _, f := range folders {
		ids = append(ids, f.ID)
	}
	ids = append(ids, chainIDs...)

	type relRow struct {
		FolderID int64
		TagID    int64
	}
	relByFolder := make(map[int64][]int64)
	tagSeen := make(map[int64]bool)
	allTagIDs := make([]int64, 0)
	for _, chunk := range chunkInt64(ids, 400) {
		var rels []relRow
		if err := s.DB.Table("folder_tag_rel_table").
			Select("folder_id, tag_id").
			Where("folder_id IN ?", chunk).
			Order("tag_id ASC").
			Scan(&rels).Error; err != nil {
			return err
		}
		for _, r := range rels {
			relByFolder[r.FolderID] = append(relByFolder[r.FolderID], r.TagID)
			if !tagSeen[r.TagID] {
				tagSeen[r.TagID] = true
				allTagIDs = append(allTagIDs, r.TagID)
			}
		}
	}
	tagMap := make(map[int64]model.FileTag)
	if len(allTagIDs) > 0 {
		var tags []model.FileTag
		tq := s.DB.Model(&model.FileTag{}).Where("id IN ?", allTagIDs)
		tq = applyTagVisibility(tq, "file_tag_table", viewer)
		if err := tq.Find(&tags).Error; err != nil {
			return err
		}
		for _, t := range tags {
			tagMap[t.ID] = t
		}
	}
	// 祖先继承标签（按祖先链自顶向下顺序）
	inherited := make([]model.FileTag, 0)
	for _, cid := range chainIDs {
		for _, tid := range relByFolder[cid] {
			if t, ok := tagMap[tid]; ok {
				t.Inherited = true
				inherited = append(inherited, t)
			}
		}
	}
	for i := range folders {
		own := make(map[int64]bool)
		for _, tid := range relByFolder[folders[i].ID] {
			if t, ok := tagMap[tid]; ok {
				own[tid] = true
				folders[i].Tags = append(folders[i].Tags, t)
			}
		}
		for _, t := range inherited {
			if !own[t.ID] {
				own[t.ID] = true
				folders[i].Tags = append(folders[i].Tags, t)
			}
		}
	}
	return nil
}

// AllFoldersFlat 返回对当前用户可见的全部文件夹扁平列表（带深度与路径），供移动目标选择与目录树使用。
// 他人私有文件夹及其子孙（继承私有）整体不出现在结果中。
func (s *FolderService) AllFoldersFlat(viewer *model.User) ([]model.FolderFlat, error) {
	var all []model.FileFolder
	q := s.DB.Model(&model.FileFolder{})
	q = applyFolderVisibility(q, "file_folder_table", viewer)
	if err := q.Order("id ASC").Find(&all).Error; err != nil {
		return nil, err
	}
	children := make(map[int64][]model.FileFolder)
	for _, f := range all {
		children[f.ParentID] = append(children[f.ParentID], f)
	}
	result := make([]model.FolderFlat, 0, len(all))
	visited := make(map[int64]bool, len(all))

	var walk func(parentID int64, depth int, prefix string)
	walk = func(parentID int64, depth int, prefix string) {
		if depth > maxFolderDepth+2 {
			return
		}
		for _, f := range children[parentID] {
			if visited[f.ID] {
				continue
			}
			visited[f.ID] = true
			p := f.Name
			if prefix != "" {
				p = prefix + " / " + f.Name
			}
			result = append(result, model.FolderFlat{
				ID:       f.ID,
				ParentID: f.ParentID,
				Name:     f.Name,
				Depth:    depth,
				Path:     p,
			})
			walk(f.ID, depth+1, p)
		}
	}
	walk(RootFolderID, 0, "")

	// 兜底：循环引用等异常数据未被遍历到时也要展示出来，避免前端无法选择/管理
	for _, f := range all {
		if !visited[f.ID] {
			result = append(result, model.FolderFlat{
				ID:       f.ID,
				ParentID: f.ParentID,
				Name:     f.Name,
				Depth:    0,
				Path:     f.Name,
			})
		}
	}
	return result, nil
}

// closureAncestorsOf 从闭包表读取指定文件夹的全部祖先（含自身）；根目录返回空
func closureAncestorsOf(db *gorm.DB, folderID int64) ([]int64, error) {
	if folderID <= 0 {
		return nil, nil
	}
	var ids []int64
	err := db.Model(&model.FolderClosure{}).Where("folder_id = ?", folderID).
		Order("ancestor_id ASC").Pluck("ancestor_id", &ids).Error
	return ids, err
}

// Create 创建文件夹；上级文件夹必须对当前用户可见（他人私有文件夹内不允许创建）。
// 同一事务内维护祖先闭包表：新文件夹的祖先 = 自身 + 父文件夹的全部祖先。
func (s *FolderService) Create(parentID int64, name string, viewer *model.User) (*model.FileFolder, error) {
	if parentID < 0 {
		parentID = 0
	}
	name, err := validateFolderName(name)
	if err != nil {
		return nil, err
	}
	if parentID != 0 {
		if _, err := s.findFolder(parentID); err != nil {
			return nil, fmt.Errorf("上级文件夹不存在或已被删除")
		}
		if ok, err := canViewFolder(s.DB, parentID, viewer); err != nil {
			return nil, err
		} else if !ok {
			return nil, fmt.Errorf("上级文件夹不存在或已被删除")
		}
	}
	depth, err := s.folderDepth(parentID)
	if err != nil {
		return nil, err
	}
	if depth+1 > maxFolderDepth {
		return nil, fmt.Errorf("文件夹层级过深（最多支持 %d 级）", maxFolderDepth)
	}
	exists, err := s.nameExists(parentID, name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("当前目录下已存在同名文件夹「%s」", name)
	}
	now := utils.NowMillis()
	folder := &model.FileFolder{
		ParentID:   parentID,
		Name:       name,
		CreateTime: now,
		UpdateTime: now,
	}
	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(folder).Error; err != nil {
			return err
		}
		ancestors, err := closureAncestorsOf(tx, parentID)
		if err != nil {
			return err
		}
		pairs := make([]model.FolderClosure, 0, len(ancestors)+1)
		pairs = append(pairs, model.FolderClosure{FolderID: folder.ID, AncestorID: folder.ID})
		for _, a := range ancestors {
			pairs = append(pairs, model.FolderClosure{FolderID: folder.ID, AncestorID: a})
		}
		return tx.CreateInBatches(&pairs, 100).Error
	}); err != nil {
		return nil, err
	}
	return folder, nil
}

// Rename 重命名文件夹；不可见的文件夹按不存在处理
func (s *FolderService) Rename(id int64, name string, viewer *model.User) (*model.FileFolder, error) {
	folder, err := s.findFolder(id)
	if err != nil {
		return nil, err
	}
	if ok, err := canViewFolder(s.DB, id, viewer); err != nil {
		return nil, err
	} else if !ok {
		return nil, fmt.Errorf("文件夹不存在或已被删除")
	}
	name, err = validateFolderName(name)
	if err != nil {
		return nil, err
	}
	exists, err := s.nameExists(folder.ParentID, name, folder.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("当前目录下已存在同名文件夹「%s」", name)
	}
	folder.Name = name
	folder.UpdateTime = utils.NowMillis()
	if err := s.DB.Save(folder).Error; err != nil {
		return nil, err
	}
	return folder, nil
}

// Move 移动文件夹到新的父目录；被移动文件夹与目标目录都必须对当前用户可见。
// 文件夹标签随文件夹一起移动，移入私有文件夹后其内容自动继承私有状态。
func (s *FolderService) Move(id, targetParentID int64, viewer *model.User) (*model.FileFolder, error) {
	folder, err := s.findFolder(id)
	if err != nil {
		return nil, err
	}
	if ok, err := canViewFolder(s.DB, id, viewer); err != nil {
		return nil, err
	} else if !ok {
		return nil, fmt.Errorf("文件夹不存在或已被删除")
	}
	if targetParentID < 0 {
		targetParentID = 0
	}
	if targetParentID == id {
		return nil, fmt.Errorf("不能将文件夹移动到自身")
	}
	if targetParentID != 0 {
		if _, err := s.findFolder(targetParentID); err != nil {
			return nil, fmt.Errorf("目标文件夹不存在或已被删除")
		}
		if ok, err := canViewFolder(s.DB, targetParentID, viewer); err != nil {
			return nil, err
		} else if !ok {
			return nil, fmt.Errorf("目标文件夹不存在或已被删除")
		}
	}
	// 禁止移动到自己的子孙目录，避免形成环
	cur := targetParentID
	seen := make(map[int64]bool)
	for cur != 0 {
		if cur == id {
			return nil, fmt.Errorf("不能将文件夹移动到其子文件夹中")
		}
		if seen[cur] || len(seen) > maxFolderDepth*2 {
			return nil, fmt.Errorf("文件夹层级数据异常")
		}
		seen[cur] = true
		var f model.FileFolder
		if err := s.DB.Select("id", "parent_id").First(&f, cur).Error; err != nil {
			break
		}
		cur = f.ParentID
	}
	if targetParentID == folder.ParentID {
		return folder, nil
	}
	exists, err := s.nameExists(targetParentID, folder.Name, folder.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("目标目录下已存在同名文件夹「%s」", folder.Name)
	}
	targetDepth, err := s.folderDepth(targetParentID)
	if err != nil {
		return nil, err
	}
	if targetDepth+s.subtreeHeight(folder.ID) > maxFolderDepth {
		return nil, fmt.Errorf("移动后文件夹层级将超过 %d 级限制", maxFolderDepth)
	}
	folder.ParentID = targetParentID
	folder.UpdateTime = utils.NowMillis()
	// 同一事务内更新父目录与祖先闭包：先摘除子树对外部旧祖先的链接，再挂到新父目录的祖先链上。
	// MySQL 不允许 DELETE 子查询引用同表，子树集合由 Go 侧读取后传入。
	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(folder).Error; err != nil {
			return err
		}
		var subtree []int64
		if err := tx.Model(&model.FolderClosure{}).Where("ancestor_id = ?", id).
			Pluck("folder_id", &subtree).Error; err != nil {
			return err
		}
		if len(subtree) == 0 {
			subtree = []int64{id}
		}
		if err := tx.Where("folder_id IN ? AND ancestor_id NOT IN ?", subtree, subtree).
			Delete(&model.FolderClosure{}).Error; err != nil {
			return err
		}
		newAncestors, err := closureAncestorsOf(tx, targetParentID)
		if err != nil {
			return err
		}
		if len(newAncestors) == 0 {
			return nil
		}
		pairs := make([]model.FolderClosure, 0, len(subtree)*len(newAncestors))
		for _, d := range subtree {
			for _, a := range newAncestors {
				pairs = append(pairs, model.FolderClosure{FolderID: d, AncestorID: a})
			}
		}
		return tx.CreateInBatches(&pairs, 500).Error
	}); err != nil {
		return nil, err
	}
	return folder, nil
}

// Delete 递归删除文件夹及其下全部子文件夹与文件（磁盘文件一并删除），返回删除的文件数与文件夹数。
// 若文件夹内包含对当前用户不可见的私有文件，则拒绝删除，避免误删他人私有内容。
func (s *FolderService) Delete(id int64, viewer *model.User) (int, int, error) {
	if id <= 0 {
		return 0, 0, fmt.Errorf("不能删除根目录")
	}
	if _, err := s.findFolder(id); err != nil {
		return 0, 0, err
	}

	// 广度优先收集自身及所有子孙文件夹
	folderIDs := []int64{id}
	seen := map[int64]bool{id: true}
	frontier := []int64{id}
	for len(frontier) > 0 {
		var children []int64
		if err := s.DB.Model(&model.FileFolder{}).Where("parent_id IN ?", frontier).Pluck("id", &children).Error; err != nil {
			return 0, 0, err
		}
		next := make([]int64, 0, len(children))
		for _, cid := range children {
			if !seen[cid] {
				seen[cid] = true
				folderIDs = append(folderIDs, cid)
				next = append(next, cid)
			}
		}
		frontier = next
	}

	// 文件夹级可见性保护：自身或子孙文件夹带有他人私有标签（即使为空文件夹）时拒绝删除
	if !isAdminViewer(viewer) {
		var visible int64
		for _, chunk := range chunkInt64(folderIDs, 400) {
			q := s.DB.Model(&model.FileFolder{}).Where("id IN ?", chunk)
			q = applyFolderVisibility(q, "file_folder_table", viewer)
			var cnt int64
			if err := q.Count(&cnt).Error; err != nil {
				return 0, 0, err
			}
			visible += cnt
		}
		if int(visible) != len(folderIDs) {
			return 0, 0, fmt.Errorf("文件夹内包含无权访问的私有内容，无法删除")
		}
	}

	// 收集待删除文件
	records := make([]model.FileMessage, 0)
	for _, chunk := range chunkInt64(folderIDs, 400) {
		var part []model.FileMessage
		if err := s.DB.Where("folder_id IN ?", chunk).Find(&part).Error; err != nil {
			return 0, 0, err
		}
		records = append(records, part...)
	}
	if s.Files != nil {
		ok, err := s.Files.canOperateFileRecords(records, viewer)
		if err != nil {
			return 0, 0, err
		}
		if !ok {
			return 0, 0, fmt.Errorf("文件夹内包含无权访问的私有内容，无法删除")
		}
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if s.Files != nil {
			if _, err := s.Files.deleteRecordsTx(tx, records); err != nil {
				return err
			}
		} else if len(records) > 0 {
			return fmt.Errorf("文件服务未初始化")
		}
		for _, chunk := range chunkInt64(folderIDs, 400) {
			if err := tx.Where("folder_id IN ?", chunk).Delete(&model.FolderTagRel{}).Error; err != nil {
				return err
			}
			if err := tx.Where("folder_id IN ?", chunk).Delete(&model.FolderClosure{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", chunk).Delete(&model.FileFolder{}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	if s.Files != nil {
		s.Files.removeDiskFiles(records)
	}
	return len(records), len(folderIDs), nil
}

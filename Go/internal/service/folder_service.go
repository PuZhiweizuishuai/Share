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

// ListChildren 查询指定目录下的直接子文件夹（带可见文件数/子目录数/总大小统计）以及当前目录面包屑
func (s *FolderService) ListChildren(parentID int64, viewer *model.User) ([]model.FileFolder, []model.FolderNode, error) {
	if parentID < 0 {
		parentID = 0
	}
	breadcrumb := make([]model.FolderNode, 0, 4)
	breadcrumb = append(breadcrumb, model.FolderNode{ID: RootFolderID, Name: "全部文件"})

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
		for i := len(chain) - 1; i >= 0; i-- {
			breadcrumb = append(breadcrumb, chain[i])
		}
	}

	folders := make([]model.FileFolder, 0)
	if err := s.DB.Where("parent_id = ?", parentID).
		Order("LOWER(name) ASC, id ASC").Find(&folders).Error; err != nil {
		return nil, nil, err
	}
	if len(folders) == 0 {
		return folders, breadcrumb, nil
	}

	ids := make([]int64, 0, len(folders))
	for _, f := range folders {
		ids = append(ids, f.ID)
	}

	// 子文件夹数量
	type folderCountRow struct {
		ParentID int64
		Cnt      int64
	}
	folderCounts := make(map[int64]int64)
	for _, chunk := range chunkInt64(ids, 400) {
		var rows []folderCountRow
		if err := s.DB.Model(&model.FileFolder{}).
			Select("parent_id, COUNT(*) AS cnt").
			Where("parent_id IN ?", chunk).
			Group("parent_id").Scan(&rows).Error; err != nil {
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
	return folders, breadcrumb, nil
}

// AllFoldersFlat 返回全部文件夹的扁平列表（带深度与路径），供移动目标选择使用
func (s *FolderService) AllFoldersFlat() ([]model.FolderFlat, error) {
	var all []model.FileFolder
	if err := s.DB.Order("id ASC").Find(&all).Error; err != nil {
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

// Create 创建文件夹
func (s *FolderService) Create(parentID int64, name string) (*model.FileFolder, error) {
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
	if err := s.DB.Create(folder).Error; err != nil {
		return nil, err
	}
	return folder, nil
}

// Rename 重命名文件夹
func (s *FolderService) Rename(id int64, name string) (*model.FileFolder, error) {
	folder, err := s.findFolder(id)
	if err != nil {
		return nil, err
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

// Move 移动文件夹到新的父目录
func (s *FolderService) Move(id, targetParentID int64) (*model.FileFolder, error) {
	folder, err := s.findFolder(id)
	if err != nil {
		return nil, err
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
	if err := s.DB.Save(folder).Error; err != nil {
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

package service

import (
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"share-go/internal/cache"
	"share-go/internal/model"
	"share-go/internal/utils"
)

// FileService 对齐 Spring FileRepositoryInLocalDiskImpl + 文件管理相关业务
type FileService struct {
	DB        *gorm.DB
	AesKey    string
	IpCache   *cache.IpCache
	MaxFileMB int64
}

// FileQuery 文件列表查询条件（云盘式检索、筛选、排序）
type FileQuery struct {
	Page     int
	Size     int
	Key      string
	FolderID *int64
	TagIDs   []int64
	Untagged bool
	Type     string
	Shared   *bool
	Sort     string
	Order    string
	// Viewer 当前访问者，用于按私有标签过滤可见内容；nil 表示未登录访客
	Viewer *model.User
}

// 文件分类与扩展名映射，需与前端 utils/format.js 保持一致
var fileTypeExts = map[string][]string{
	"image":   {"jpg", "jpeg", "png", "gif", "bmp", "webp", "svg", "ico", "tif", "tiff", "avif", "heic"},
	"video":   {"mp4", "mkv", "avi", "mov", "wmv", "flv", "webm", "m4v", "mpeg", "mpg", "3gp"},
	"audio":   {"mp3", "wav", "flac", "ape", "ogg", "m4a", "aac", "wma"},
	"doc":     {"pdf", "doc", "docx", "rtf", "xls", "xlsx", "csv", "ppt", "pptx", "txt", "md", "log", "json", "xml", "yml", "yaml"},
	"archive": {"zip", "rar", "7z", "tar", "gz", "bz2", "xz"},
	"app":     {"apk", "exe", "msi", "dmg", "iso", "deb"},
}

// IsValidFileType 判断文件分类筛选值是否合法
func IsValidFileType(t string) bool {
	if t == "" || t == "other" {
		return true
	}
	_, ok := fileTypeExts[t]
	return ok
}

// DiskMessage 返回单例磁盘信息，对齐 fileRepository.diskMessage()
func (s *FileService) DiskMessage() (*model.DiskMessage, error) {
	var dm model.DiskMessage
	if err := s.DB.First(&dm, 1).Error; err != nil {
		return nil, err
	}
	return &dm, nil
}

// likePattern 转义 LIKE 通配符，使用 '/' 作为转义符（SQLite 与 MySQL 均支持 ESCAPE '/'）
func likePattern(s string) string {
	replacer := strings.NewReplacer("/", "//", "%", "/%", "_", "/_")
	return "%" + replacer.Replace(s) + "%"
}

func normalizeFileQuery(q *FileQuery) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 20
	}
	if q.Size > 200 {
		q.Size = 200
	}
	// 去重标签 ID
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

func orderClause(sortField, order string) string {
	dir := "DESC"
	if strings.EqualFold(order, "asc") {
		dir = "ASC"
	}
	switch sortField {
	case "name":
		return "LOWER(COALESCE(upload_filename, '')) " + dir + ", id DESC"
	case "size":
		return "COALESCE(size, 0) " + dir + ", id DESC"
	case "createTime", "time":
		return "create_time " + dir + ", id DESC"
	default:
		return "create_time DESC, id DESC"
	}
}

func applyTypeFilter(q *gorm.DB, fileType string) *gorm.DB {
	fileType = strings.ToLower(strings.TrimSpace(fileType))
	if fileType == "" {
		return q
	}
	var exts []string
	if fileType == "other" {
		// 其他 = 不属于任何已知分类的全部扩展名取反
		exts = make([]string, 0, 48)
		for _, list := range fileTypeExts {
			exts = append(exts, list...)
		}
	} else {
		var ok bool
		exts, ok = fileTypeExts[fileType]
		if !ok {
			return q
		}
	}
	parts := make([]string, 0, len(exts))
	args := make([]interface{}, 0, len(exts))
	for _, ext := range exts {
		parts = append(parts, "LOWER(COALESCE(file_table.upload_filename, '')) LIKE ?")
		args = append(args, "%."+ext)
	}
	cond := strings.Join(parts, " OR ")
	if fileType == "other" {
		return q.Where("NOT ("+cond+")", args...)
	}
	return q.Where("("+cond+")", args...)
}

// applyFileFilters 为列表/搜索构造统一的 WHERE 条件。
// 标签相关筛选均基于文件有效标签（自身标签 ∪ 祖先文件夹继承标签），文件夹标签对内部文件同样生效。
func applyFileFilters(q *gorm.DB, fq *FileQuery) *gorm.DB {
	q = applyFileVisibility(q, "file_table", fq.Viewer)
	if fq.FolderID != nil {
		q = q.Where("file_table.folder_id = ?", *fq.FolderID)
	}
	if key := strings.TrimSpace(fq.Key); key != "" {
		pattern := likePattern(key)
		tagCond, tagArgs := tagVisibilitySQL("t", fq.Viewer)
		args := []interface{}{pattern, pattern}
		args = append(args, tagArgs...)
		q = q.Where(`(
			COALESCE(file_table.upload_filename, '') LIKE ? ESCAPE '/'
			OR file_table.id IN (
				SELECT er.file_id FROM `+fileEffectiveTagPairsSQL+` er
				JOIN file_tag_table t ON t.id = er.tag_id
				WHERE t.name LIKE ? ESCAPE '/' AND `+tagCond+`
			)
		)`, args...)
	}
	if len(fq.TagIDs) > 0 {
		tagCond, tagArgs := tagVisibilitySQL("t", fq.Viewer)
		args := []interface{}{fq.TagIDs}
		args = append(args, tagArgs...)
		args = append(args, len(fq.TagIDs))
		q = q.Where(`file_table.id IN (
			SELECT er.file_id FROM `+fileEffectiveTagPairsSQL+` er
			JOIN file_tag_table t ON t.id = er.tag_id
			WHERE er.tag_id IN ? AND `+tagCond+`
			GROUP BY er.file_id
			HAVING COUNT(DISTINCT er.tag_id) = ?
		)`, args...)
	}
	if fq.Untagged {
		q = q.Where("file_table.id NOT IN (SELECT er.file_id FROM " + fileEffectiveTagPairsSQL + " er)")
	}
	if fq.Type != "" {
		q = applyTypeFilter(q, fq.Type)
	}
	if fq.Shared != nil {
		q = q.Where("file_table.public_user = ?", *fq.Shared)
	}
	return q
}

// ListFiles 分页查询文件（支持关键词、文件夹、标签、类型、共享状态筛选与排序）
func (s *FileService) ListFiles(fq *FileQuery) (*model.PageResult, error) {
	if fq == nil {
		fq = &FileQuery{}
	}
	normalizeFileQuery(fq)

	q := applyFileFilters(s.DB.Model(&model.FileMessage{}), fq)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	list := make([]model.FileMessage, 0)
	if err := q.Order(orderClause(fq.Sort, fq.Order)).
		Offset((fq.Page - 1) * fq.Size).Limit(fq.Size).Find(&list).Error; err != nil {
		return nil, err
	}

	items := make([]model.FileItem, len(list))
	for i := range list {
		items[i] = model.FileItem{FileMessage: list[i], Tags: []model.FileTag{}}
	}
	if err := s.attachFileMeta(items, fq.Viewer); err != nil {
		return nil, err
	}

	return &model.PageResult{
		Content: items,
		Page: model.PageMeta{
			Size:          fq.Size,
			Number:        fq.Page - 1,
			TotalElements: total,
			TotalPages:    totalPages(total, fq.Size),
		},
	}, nil
}

// LoadAll 兼容旧调用：仅按上传文件名搜索、按创建时间倒序
func (s *FileService) LoadAll(page, size int, key string) (*model.PageResult, error) {
	return s.ListFiles(&FileQuery{Page: page, Size: size, Key: key})
}

// LoadPublicFiles 分页查询已公开共享的文件列表（public_user = true），用于已共享管理
func (s *FileService) LoadPublicFiles(page, size int, viewer *model.User) (*model.PageResult, error) {
	shared := true
	return s.ListFiles(&FileQuery{Page: page, Size: size, Shared: &shared, Viewer: viewer})
}

// attachFileMeta 批量填充文件项关联的可见标签与所在文件夹名称（避免 N+1 查询）
func (s *FileService) attachFileMeta(items []model.FileItem, viewer *model.User) error {
	if len(items) == 0 {
		return nil
	}
	fileIDs := make([]int64, 0, len(items))
	folderIDSet := make(map[int64]bool)
	for i := range items {
		if items[i].ID != nil {
			fileIDs = append(fileIDs, *items[i].ID)
		}
		if items[i].FolderID > 0 {
			folderIDSet[items[i].FolderID] = true
		}
	}

	// 1. 标签关联：直接标签 + 祖先文件夹继承标签（继承项带 inherited 标记）
	tagMap := make(map[int64]model.FileTag)
	if len(fileIDs) > 0 {
		type relRow struct {
			FileID int64
			TagID  int64
		}
		relByFile := make(map[int64][]int64)
		inheritedByFile := make(map[int64][]int64)
		allTagIDs := make([]int64, 0)
		tagSeen := make(map[int64]bool)
		collect := func(rels []relRow, target map[int64][]int64) {
			for _, r := range rels {
				target[r.FileID] = append(target[r.FileID], r.TagID)
				if !tagSeen[r.TagID] {
					tagSeen[r.TagID] = true
					allTagIDs = append(allTagIDs, r.TagID)
				}
			}
		}
		for _, chunk := range chunkInt64(fileIDs, 400) {
			var rels []relRow
			if err := s.DB.Table("file_tag_rel_table").
				Select("file_id, tag_id").
				Where("file_id IN ?", chunk).
				Order("tag_id ASC").
				Scan(&rels).Error; err != nil {
				return err
			}
			collect(rels, relByFile)

			var inherited []relRow
			if err := s.DB.Table("file_table AS f").
				Select("f.id AS file_id, fr.tag_id AS tag_id").
				Joins("JOIN folder_closure_table fa ON fa.folder_id = f.folder_id").
				Joins("JOIN folder_tag_rel_table fr ON fr.folder_id = fa.ancestor_id").
				Where("f.id IN ?", chunk).
				Order("fr.tag_id ASC").
				Scan(&inherited).Error; err != nil {
				return err
			}
			collect(inherited, inheritedByFile)
		}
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
		for i := range items {
			if items[i].ID == nil {
				continue
			}
			seen := make(map[int64]bool)
			for _, tid := range relByFile[*items[i].ID] {
				if t, ok := tagMap[tid]; ok && !seen[tid] {
					seen[tid] = true
					items[i].Tags = append(items[i].Tags, t)
				}
			}
			for _, tid := range inheritedByFile[*items[i].ID] {
				if t, ok := tagMap[tid]; ok && !seen[tid] {
					seen[tid] = true
					t.Inherited = true
					items[i].Tags = append(items[i].Tags, t)
				}
			}
		}
	}

	// 2. 文件夹名称
	if len(folderIDSet) > 0 {
		folderIDs := make([]int64, 0, len(folderIDSet))
		for id := range folderIDSet {
			folderIDs = append(folderIDs, id)
		}
		var folders []model.FileFolder
		if err := s.DB.Where("id IN ?", folderIDs).Find(&folders).Error; err != nil {
			return err
		}
		nameMap := make(map[int64]string, len(folders))
		for _, f := range folders {
			nameMap[f.ID] = f.Name
		}
		for i := range items {
			if items[i].FolderID > 0 {
				items[i].FolderName = nameMap[items[i].FolderID]
			}
		}
	}
	return nil
}

// adjustDiskUsage 原子调整磁盘已用/可用空间，deltaUsed 为正表示占用增加，为负表示释放
func adjustDiskUsage(tx *gorm.DB, deltaUsed int64) error {
	return tx.Model(&model.DiskMessage{}).Where("id = ?", 1).Updates(map[string]interface{}{
		"user_disk": gorm.Expr(
			"CASE WHEN COALESCE(user_disk, 0) + ? < 0 THEN 0 ELSE COALESCE(user_disk, 0) + ? END",
			deltaUsed, deltaUsed,
		),
		"available_disk": gorm.Expr("COALESCE(available_disk, 0) - ?", deltaUsed),
	}).Error
}

// Save 上传文件并归入指定文件夹（folderID=0 表示根目录），返回 VditorFiles。
// 目标文件夹必须对当前用户可见：他人私有文件夹按不存在处理，避免向私有目录写入内容。
func (s *FileService) Save(files []*multipart.FileHeader, folderID int64, viewer *model.User) model.VditorFiles {
	if folderID < 0 {
		folderID = 0
	}
	succMap := map[string]string{}
	errFiles := []string{}
	if folderID > 0 {
		ok, err := canViewFolder(s.DB, folderID, viewer)
		if err != nil || !ok {
			for _, fh := range files {
				errFiles = append(errFiles, fh.Filename)
			}
			return model.VditorFiles{
				Msg:  "目标文件夹不存在",
				Code: 1,
				Data: map[string]interface{}{"succMap": succMap, "errFiles": errFiles},
			}
		}
	}
	// 单文件大小上限：优先取管理后台设置（MB），未设置时回退到配置文件上限
	var limitBytes int64
	if dm, err := s.DiskMessage(); err == nil && dm.UploadFileMax != nil && *dm.UploadFileMax > 0 {
		limitBytes = *dm.UploadFileMax * 1024 * 1024
	} else if s.MaxFileMB > 0 {
		limitBytes = s.MaxFileMB * 1024 * 1024
	}
	// 磁盘占用按整批累计后一次性更新，避免逐文件 UPDATE 同一行造成锁竞争
	var uploadedBytes int64
	for _, fh := range files {
		if limitBytes > 0 && fh.Size > limitBytes {
			log.Printf("[WARN] [Upload] 文件超过大小限制 name=%s size=%d limit=%d", fh.Filename, fh.Size, limitBytes)
			errFiles = append(errFiles, fh.Filename)
			continue
		}
		dir := utils.FilePath()
		filename := utils.NewFilename(fh.Filename)
		if err := utils.MkdirAll(dir); err != nil {
			errFiles = append(errFiles, fh.Filename)
			continue
		}
		src, err := fh.Open()
		if err != nil {
			errFiles = append(errFiles, fh.Filename)
			continue
		}
		dstPath := utils.OsPath(path.Join(dir, filename))
		dst, err := os.Create(dstPath)
		if err != nil {
			src.Close()
			errFiles = append(errFiles, fh.Filename)
			continue
		}
		if _, err := copyFile(dst, src); err != nil {
			src.Close()
			dst.Close()
			_ = os.Remove(dstPath)
			errFiles = append(errFiles, fh.Filename)
			continue
		}
		src.Close()
		dst.Close()

		url := "/api/upload/" + path.Join(dir, filename)
		now := utils.NowMillis()
		size := fh.Size
		fm := model.FileMessage{
			CreateTime:     &now,
			Path:           url,
			Filename:       filename,
			Size:           &size,
			UploadFilename: fh.Filename,
			Date:           utils.FileDate(),
			FolderID:       folderID,
		}
		if err := s.DB.Create(&fm).Error; err != nil {
			// 数据库写入失败时清理已落盘文件，避免产生孤儿文件
			_ = os.Remove(dstPath)
			errFiles = append(errFiles, fh.Filename)
			continue
		}
		uploadedBytes += size
		// 同一批上传同名文件时给返回键追加序号，避免 succMap 覆盖导致前端丢失文件链接
		key := fh.Filename
		for n := 2; ; n++ {
			if _, dup := succMap[key]; !dup {
				break
			}
			key = fmt.Sprintf("%s (%d)", fh.Filename, n)
		}
		succMap[key] = url
	}
	if uploadedBytes > 0 {
		if err := adjustDiskUsage(s.DB, uploadedBytes); err != nil {
			log.Printf("[WARN] [Upload] 更新磁盘占用失败: %v", err)
		}
	}
	msg := "上传成功"
	if len(succMap) == 0 && len(errFiles) > 0 {
		msg = "上传失败"
	}
	return model.VditorFiles{
		Msg:  msg,
		Code: 0,
		Data: map[string]interface{}{"succMap": succMap, "errFiles": errFiles},
	}
}

// Load 打开磁盘文件，对齐 fileRepository.load（location.resolve(filePath)，ROOT 根目录）
func (s *FileService) Load(relPath string) (*os.File, error) {
	return os.Open(utils.OsPath(path.Join(utils.ROOT, relPath)))
}

// ContentType 根据文件名推断 MIME，对齐 request.getServletContext().getMimeType
func ContentType(filename string) string {
	ext := path.Ext(filename)
	if ext == "" {
		return "application/octet-stream"
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	return "application/octet-stream"
}

// ContentDisposition 构造符合 RFC 6266 / RFC 5987 的 Content-Disposition：
// filename 提供 ASCII 兜底，filename* 携带 UTF-8 编码的真实文件名，
// 避免中文 / 空格文件名在浏览器保存时变成百分号编码或加号。
func ContentDisposition(disposition, filename string) string {
	ascii := strings.Map(func(r rune) rune {
		if r < 32 || r > 126 || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, filename)
	if ascii == "" {
		ascii = "download"
	}
	return disposition + `; filename="` + ascii + `"; filename*=UTF-8''` + url.PathEscape(filename)
}

// removeDiskFiles 删除记录对应的磁盘文件，并尝试清理空的日期目录（失败仅记录日志）
func (s *FileService) removeDiskFiles(records []model.FileMessage) {
	dirs := make(map[string]bool)
	for _, r := range records {
		if r.Date == "" || r.Filename == "" {
			continue
		}
		rel := path.Join(utils.ROOT, r.Date, r.Filename)
		if err := os.Remove(utils.OsPath(rel)); err != nil && !os.IsNotExist(err) {
			log.Printf("[WARN] 删除磁盘文件失败 path=%s err=%v", rel, err)
			continue
		}
		dirs[utils.OsPath(path.Join(utils.ROOT, r.Date))] = true
	}
	for dir := range dirs {
		if entries, err := os.ReadDir(dir); err == nil && len(entries) == 0 {
			_ = os.Remove(dir)
		}
	}
}

// deleteRecordsTx 在已有事务内删除文件记录及其标签关联，并释放磁盘占用；
// 磁盘文件在事务提交后由调用方通过 removeDiskFiles 清理
func (s *FileService) deleteRecordsTx(tx *gorm.DB, records []model.FileMessage) (int64, error) {
	if len(records) == 0 {
		return 0, nil
	}
	ids := make([]int64, 0, len(records))
	var totalSize int64
	for _, r := range records {
		if r.ID != nil {
			ids = append(ids, *r.ID)
		}
		if r.Size != nil {
			totalSize += *r.Size
		}
	}
	for _, chunk := range chunkInt64(ids, 400) {
		if err := tx.Where("file_id IN ?", chunk).Delete(&model.FileTagRel{}).Error; err != nil {
			return 0, err
		}
		if err := tx.Where("id IN ?", chunk).Delete(&model.FileMessage{}).Error; err != nil {
			return 0, err
		}
	}
	if err := adjustDiskUsage(tx, -totalSize); err != nil {
		return 0, err
	}
	return totalSize, nil
}

// Delete 删除单个文件，对齐 fileRepository.delete；无权访问的私有文件按不存在处理
func (s *FileService) Delete(fm *model.FileMessage, viewer *model.User) int {
	if fm.ID == nil {
		return model.StatusErrorFileId
	}
	var sys model.FileMessage
	if err := s.DB.First(&sys, *fm.ID).Error; err != nil {
		return model.StatusErrorFileId
	}
	if ok, err := canViewFile(s.DB, *fm.ID, viewer); err != nil || !ok {
		return model.StatusErrorFileId
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		_, err := s.deleteRecordsTx(tx, []model.FileMessage{sys})
		return err
	})
	if err != nil {
		log.Printf("[ERROR] [Delete] id=%d err=%v", *fm.ID, err)
		return 500
	}
	s.removeDiskFiles([]model.FileMessage{sys})
	return model.StatusSuccess
}

// loadVisibleRecords 加载 ids 对应且对 viewer 可见的文件记录；存在不可见或缺失的文件时报错
func (s *FileService) loadVisibleRecords(ids []int64, viewer *model.User) ([]model.FileMessage, error) {
	records := make([]model.FileMessage, 0, len(ids))
	for _, chunk := range chunkInt64(ids, 400) {
		var part []model.FileMessage
		q := s.DB.Model(&model.FileMessage{}).Where("id IN ?", chunk)
		q = applyFileVisibility(q, "file_table", viewer)
		if err := q.Find(&part).Error; err != nil {
			return nil, err
		}
		records = append(records, part...)
	}
	if len(records) != len(ids) {
		return nil, fmt.Errorf("部分文件不存在或无权操作")
	}
	return records, nil
}

// DeleteByIDs 批量删除文件，返回实际删除的数量
func (s *FileService) DeleteByIDs(ids []int64, viewer *model.User) (int, error) {
	ids = dedupPositiveIDs(ids)
	if len(ids) == 0 {
		return 0, nil
	}
	records, err := s.loadVisibleRecords(ids, viewer)
	if err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, nil
	}
	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		_, err := s.deleteRecordsTx(tx, records)
		return err
	}); err != nil {
		return 0, err
	}
	s.removeDiskFiles(records)
	return len(records), nil
}

// MoveFiles 批量移动文件到指定文件夹（folderID=0 表示根目录），返回移动的文件数。
// 文件移入带私有标签的文件夹后自动继承私有状态，移出后自动恢复，无需回填标签数据。
func (s *FileService) MoveFiles(ids []int64, folderID int64, viewer *model.User) (int64, error) {
	if folderID < 0 {
		folderID = 0
	}
	if folderID > 0 {
		ok, err := canViewFolder(s.DB, folderID, viewer)
		if err != nil {
			return 0, err
		}
		if !ok {
			return 0, fmt.Errorf("目标文件夹不存在")
		}
	}
	ids = dedupPositiveIDs(ids)
	if len(ids) == 0 {
		return 0, nil
	}
	if _, err := s.loadVisibleRecords(ids, viewer); err != nil {
		return 0, err
	}
	var total int64
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		for _, chunk := range chunkInt64(ids, 400) {
			res := tx.Model(&model.FileMessage{}).Where("id IN ?", chunk).Update("folder_id", folderID)
			if res.Error != nil {
				return res.Error
			}
			total += res.RowsAffected
		}
		return nil
	})
	return total, err
}

// Rename 重命名，对齐 fileRepository.rename；无权访问的私有文件按不存在处理
func (s *FileService) Rename(fm *model.FileMessage, viewer *model.User) int {
	if fm.ID == nil {
		return model.StatusErrorFileId
	}
	var sys model.FileMessage
	if err := s.DB.First(&sys, *fm.ID).Error; err != nil {
		return model.StatusErrorFileId
	}
	if ok, err := canViewFile(s.DB, *fm.ID, viewer); err != nil || !ok {
		return model.StatusErrorFileId
	}
	suffix := utils.GetFileSuffix(fm.UploadFilename)
	if suffix == "" {
		sys.UploadFilename = fm.UploadFilename + utils.GetFileSuffix(sys.Filename)
	} else {
		sys.UploadFilename = fm.UploadFilename
	}
	if err := s.DB.Save(&sys).Error; err != nil {
		log.Printf("[ERROR] [Rename] id=%d err=%v", *fm.ID, err)
		return 500
	}
	return model.StatusSuccess
}

// UploadFileMax 修改上传限制/编辑器类型，对齐 fileRepository.uploadFileMax
func (s *FileService) UploadFileMax(dm *model.DiskMessage) string {
	if dm.UploadFileMax == nil {
		return "提交数据错误，请检查后重试！"
	}
	max := *dm.UploadFileMax
	if max <= 0 {
		return "文件大小限制不能小于 0, 修改失败！"
	}
	if s.MaxFileMB > 0 && max > s.MaxFileMB {
		return "超过后台设置最大值！修改失败！"
	}
	if dm.EditType == nil || (*dm.EditType != 0 && *dm.EditType != 1) {
		return "提交编辑器格式错误，请检查后重试！"
	}
	var cur model.DiskMessage
	if err := s.DB.First(&cur, 1).Error; err != nil {
		return "修改失败！"
	}
	cur.UploadFileMax = &max
	cur.EditType = dm.EditType
	s.DB.Save(&cur)
	return "修改成功！"
}

// CanAccessStoredFile 校验磁盘文件对应的数据库记录是否对 viewer 可见：
// 带有私有标签的文件仅所有者与管理员可访问，白名单访客与其他用户一律拒绝。
// 若数据库中没有对应记录（历史遗留文件），返回 true 交由原有访问口令逻辑处理。
func (s *FileService) CanAccessStoredFile(date, filename string, viewer *model.User) bool {
	if date == "" || filename == "" {
		return true
	}
	var files []model.FileMessage
	if err := s.DB.Where("date = ? AND filename = ?", date, filename).Find(&files).Error; err != nil {
		return false
	}
	if len(files) == 0 {
		return true
	}
	for _, f := range files {
		if f.ID == nil {
			continue
		}
		if ok, err := canViewFile(s.DB, *f.ID, viewer); err == nil && ok {
			return true
		}
	}
	return false
}

// canOperateFileRecords 判断一批文件记录是否全部对 viewer 可见（用于文件夹递归删除保护）
func (s *FileService) canOperateFileRecords(records []model.FileMessage, viewer *model.User) (bool, error) {
	if isAdminViewer(viewer) || len(records) == 0 {
		return true, nil
	}
	ids := make([]int64, 0, len(records))
	for _, r := range records {
		if r.ID != nil {
			ids = append(ids, *r.ID)
		}
	}
	var visible int64
	for _, chunk := range chunkInt64(ids, 400) {
		q := s.DB.Model(&model.FileMessage{}).Where("id IN ?", chunk)
		q = applyFileVisibility(q, "file_table", viewer)
		var cnt int64
		if err := q.Count(&cnt).Error; err != nil {
			return false, err
		}
		visible += cnt
	}
	return int(visible) == len(ids), nil
}

// CheckSeePower 下载鉴权，对齐 FileController.checkSeePower。
// 凭证格式：通用「时间#IP」（1 小时内同 IP 有效）；私有文件分享签发「时间#IP#分享URL」，
// 此处仅校验时间与 IP，私有文件的 URL 绑定由 CanAccessPrivateSharedFile 单独校验。
func (s *FileService) CheckSeePower(key, ip string, loggedIn bool) bool {
	if key != "" {
		de := utils.Decrypt(key, s.AesKey)
		if de == "" {
			return false
		}
		sp := strings.SplitN(de, "#", 3)
		if len(sp) < 2 {
			return false
		}
		start, err := strconv.ParseInt(sp[0], 10, 64)
		if err != nil {
			return false
		}
		if utils.NowMillis()-start <= model.OneHour && ip == sp[1] {
			return true
		}
		return false
	}
	if _, ok := s.IpCache.Get(ip); ok {
		return true
	}
	return loggedIn
}

// CanAccessPrivateSharedFile 判断访客能否凭「私有文件密码分享」的下载凭证访问该文件：
// 凭证必须是 GetPublicFile 签发的文件级凭证（时间#IP#分享URL），未过期、IP 一致，
// 且 URL 对应的分享仍然有效（public_user=true 且启用了访问密码）。
// 凭证与具体文件绑定，持有某个分享的凭证不能顺带访问其他私有文件。
func (s *FileService) CanAccessPrivateSharedFile(date, filename, key, ip string) bool {
	if key == "" || date == "" || filename == "" {
		return false
	}
	de := utils.Decrypt(key, s.AesKey)
	if de == "" {
		return false
	}
	sp := strings.SplitN(de, "#", 3)
	if len(sp) != 3 || sp[2] == "" {
		return false
	}
	start, err := strconv.ParseInt(sp[0], 10, 64)
	if err != nil {
		return false
	}
	if utils.NowMillis()-start > model.OneHour || ip != sp[1] {
		return false
	}
	var files []model.FileMessage
	if err := s.DB.Where("date = ? AND filename = ?", date, filename).Find(&files).Error; err != nil {
		return false
	}
	for _, f := range files {
		if f.PublicUser != nil && *f.PublicUser && f.HaveUserSeeKey && f.UserSeeKey != "" && f.Url == sp[2] {
			return true
		}
	}
	return false
}

func copyFile(dst *os.File, src multipart.File) (int64, error) {
	return io.Copy(dst, src)
}

// dedupPositiveIDs 去重并过滤非正数 ID
func dedupPositiveIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// chunkInt64 将切片按固定大小分块，规避 SQLite 绑定变量数量上限
func chunkInt64(ids []int64, size int) [][]int64 {
	if len(ids) == 0 {
		return nil
	}
	if size <= 0 {
		size = 400
	}
	chunks := make([][]int64, 0, (len(ids)+size-1)/size)
	for start := 0; start < len(ids); start += size {
		end := start + size
		if end > len(ids) {
			end = len(ids)
		}
		chunks = append(chunks, ids[start:end])
	}
	return chunks
}

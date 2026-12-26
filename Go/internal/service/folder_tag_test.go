package service

import (
	"strings"
	"testing"

	"share-go/internal/model"
)

// folderNames 返回 viewer 在 parentID 下可见的文件夹名集合
func folderNames(t *testing.T, env *multiUserEnv, parentID int64, viewer *model.User) []string {
	t.Helper()
	folders, _, err := env.folders.ListChildren(parentID, viewer)
	if err != nil {
		t.Fatalf("ListChildren(%d) failed: %v", parentID, err)
	}
	names := make([]string, 0, len(folders))
	for _, f := range folders {
		names = append(names, f.Name)
	}
	return names
}

func fileNames(t *testing.T, env *multiUserEnv, viewer *model.User, q *FileQuery) []string {
	t.Helper()
	if q == nil {
		q = &FileQuery{}
	}
	q.Viewer = viewer
	res, err := env.files.ListFiles(q)
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}
	names := make([]string, 0)
	for _, item := range res.Content.([]model.FileItem) {
		names = append(names, item.UploadFilename)
	}
	return names
}

// TestFolderPrivateTagInheritance 文件夹私有标签：内部全部子文件夹与文件对非所有者不可见
func TestFolderPrivateTagInheritance(t *testing.T) {
	env := setupMultiUserTest(t)
	fs, tags, folders := env.files, env.fileTags, env.folders

	root, err := folders.Create(0, "私密资料", env.alice)
	if err != nil {
		t.Fatalf("create folder failed: %v", err)
	}
	sub, err := folders.Create(root.ID, "2026", env.alice)
	if err != nil {
		t.Fatalf("create sub folder failed: %v", err)
	}
	fInRoot := createFile(t, fs, "root.txt", 10, root.ID, false, 1000)
	fInSub := createFile(t, fs, "deep.txt", 20, sub.ID, false, 2000)
	fOutside := createFile(t, fs, "outside.txt", 30, 0, false, 3000)

	private, err := tags.Create("文件夹私密", "#D32F2F", true, env.alice)
	if err != nil {
		t.Fatalf("create private tag failed: %v", err)
	}
	// 访客不能给文件夹打标签
	if _, err := tags.ApplyFolders([]int64{root.ID}, []int64{private.ID}, "add", nil); err == nil {
		t.Fatalf("expected guest folder tag apply rejected")
	}
	if _, err := tags.ApplyFolders([]int64{root.ID}, []int64{private.ID}, "add", env.alice); err != nil {
		t.Fatalf("alice apply folder tag failed: %v", err)
	}

	// 文件可见性：访客 / bob 只见外部文件，alice / admin 全见
	if got := fileNames(t, env, nil, nil); len(got) != 1 || got[0] != "outside.txt" {
		t.Fatalf("guest should only see outside file, got %v", got)
	}
	if got := fileNames(t, env, env.bob, nil); len(got) != 1 || got[0] != "outside.txt" {
		t.Fatalf("bob should only see outside file, got %v", got)
	}
	if got := fileNames(t, env, env.alice, nil); len(got) != 3 {
		t.Fatalf("alice should see all files, got %v", got)
	}
	if got := fileNames(t, env, env.admin, nil); len(got) != 3 {
		t.Fatalf("admin should see all files, got %v", got)
	}

	// 文件夹可见性：bob / 访客看不到私有文件夹，也不能进入
	if got := folderNames(t, env, 0, env.bob); len(got) != 0 {
		t.Fatalf("bob should not see private folder, got %v", got)
	}
	if got := folderNames(t, env, 0, nil); len(got) != 0 {
		t.Fatalf("guest should not see private folder, got %v", got)
	}
	if got := folderNames(t, env, 0, env.alice); len(got) != 1 || got[0] != "私密资料" {
		t.Fatalf("alice should see own private folder, got %v", got)
	}
	if _, _, err := folders.ListChildren(root.ID, env.bob); err == nil {
		t.Fatalf("bob entering private folder should be rejected")
	}
	if _, _, err := folders.ListChildren(sub.ID, nil); err == nil {
		t.Fatalf("guest entering private sub folder should be rejected")
	}
	// 目录树同样过滤
	tree, err := folders.AllFoldersFlat(env.bob)
	if err != nil || len(tree) != 0 {
		t.Fatalf("bob folder tree should be empty, got %+v err=%v", tree, err)
	}
	tree, err = folders.AllFoldersFlat(env.alice)
	if err != nil || len(tree) != 2 {
		t.Fatalf("alice folder tree should contain 2 folders, got %+v err=%v", tree, err)
	}

	// 文件下载鉴权继承
	if fs.CanAccessStoredFile("2026-12-23", "deep.txt", env.bob) || fs.CanAccessStoredFile("2026-12-23", "deep.txt", nil) {
		t.Fatalf("stored file in private folder should be denied for bob/guest")
	}
	if !fs.CanAccessStoredFile("2026-12-23", "deep.txt", env.alice) || !fs.CanAccessStoredFile("2026-12-23", "deep.txt", env.admin) {
		t.Fatalf("stored file in private folder should be accessible for owner/admin")
	}

	// 操作保护：bob 不能重命名 / 删除 / 移动私有文件夹内文件，也不能移入 / 上传到私有文件夹
	if status := fs.Rename(&model.FileMessage{ID: &fInSub, UploadFilename: "hacked.txt"}, env.bob); status != model.StatusErrorFileId {
		t.Fatalf("bob rename inherited-private file should be rejected, got %d", status)
	}
	if _, err := fs.DeleteByIDs([]int64{fInSub}, env.bob); err == nil {
		t.Fatalf("bob delete inherited-private file should be rejected")
	}
	if _, err := fs.MoveFiles([]int64{fInRoot}, 0, env.bob); err == nil {
		t.Fatalf("bob move file out of private folder should be rejected")
	}
	if _, err := fs.MoveFiles([]int64{fOutside}, root.ID, env.bob); err == nil {
		t.Fatalf("bob move file into private folder should be rejected")
	}
	if res := fs.Save(nil, root.ID, env.bob); res.Code != 1 {
		t.Fatalf("bob upload into private folder should be rejected, got %+v", res)
	}
	if res := fs.Save(nil, root.ID, env.alice); res.Code != 0 {
		t.Fatalf("alice upload into own private folder should pass folder check, got %+v", res)
	}
	// bob 不能给隐藏文件夹打标签，也不能在私有文件夹内建 / 改 / 移文件夹
	if _, err := tags.ApplyFolders([]int64{root.ID}, []int64{private.ID}, "remove", env.bob); err == nil {
		t.Fatalf("bob operate hidden folder tags should be rejected")
	}
	if _, err := folders.Create(root.ID, "入侵", env.bob); err == nil {
		t.Fatalf("bob create folder inside private folder should be rejected")
	}
	if _, err := folders.Rename(root.ID, "改名", env.bob); err == nil {
		t.Fatalf("bob rename private folder should be rejected")
	}
	if _, err := folders.Move(root.ID, 0, env.bob); err == nil {
		t.Fatalf("bob move private folder should be rejected")
	}

	// 私有文件夹内文件：无密码分享被拒绝，设置密码后可定向分享
	if _, err := env.public.PublicFile(&model.FileMessage{ID: &fInRoot}, env.alice); err == nil || !strings.Contains(err.Error(), "访问密码") {
		t.Fatalf("share of file in private folder without password should be rejected, got err=%v", err)
	}
	pf := model.FileMessage{ID: &fInRoot, HaveUserSeeKey: true, UserSeeKey: "pw1234"}
	sharedPrivate, err := env.public.PublicFile(&pf, env.alice)
	if err != nil || sharedPrivate == nil || sharedPrivate.Url == "" {
		t.Fatalf("password share of file in private folder should succeed, got err=%v", err)
	}
	if chk, err := env.public.CheckFile(sharedPrivate.Url); err != nil || chk == nil {
		t.Fatalf("password share link should be valid, got %+v err=%v", chk, err)
	}
	if got, err := env.public.GetPublicFile(sharedPrivate.Url, "wrong", "1.1.1.1", "ua"); err != nil || got != nil {
		t.Fatalf("wrong password should be rejected, got %+v err=%v", got, err)
	}
	gotPrivate, err := env.public.GetPublicFile(sharedPrivate.Url, "pw1234", "1.1.1.1", "ua")
	if err != nil || gotPrivate == nil || gotPrivate.UserSeeKey == "" {
		t.Fatalf("correct password should return file with download key, got %+v err=%v", gotPrivate, err)
	}
	// 文件级凭证：只能下载对应文件，IP 绑定
	if !fs.CanAccessPrivateSharedFile("2026-12-23", "root.txt", gotPrivate.UserSeeKey, "1.1.1.1") {
		t.Fatalf("file-bound share key should grant download of the shared file")
	}
	if fs.CanAccessPrivateSharedFile("2026-12-23", "root.txt", gotPrivate.UserSeeKey, "2.2.2.2") {
		t.Fatalf("share key should be bound to client ip")
	}
	if fs.CanAccessPrivateSharedFile("2026-12-23", "deep.txt", gotPrivate.UserSeeKey, "1.1.1.1") {
		t.Fatalf("share key must not grant access to other private files")
	}
	// 列表可见性不受分享影响：bob 仍看不到该文件
	if ok, _ := canViewFile(fs.DB, fInRoot, env.bob); ok {
		t.Fatalf("password share must not change list visibility")
	}

	// 先无密码公开分享外部文件，再移入私有文件夹：分享立即失效（私有内容不允许无密码链接）
	shared, err := env.public.PublicFile(&model.FileMessage{ID: &fOutside}, env.alice)
	if err != nil || shared == nil || shared.Url == "" {
		t.Fatalf("public share outside file failed: %v", err)
	}
	url := shared.Url
	if _, err := fs.MoveFiles([]int64{fOutside}, root.ID, env.alice); err != nil {
		t.Fatalf("alice move file into private folder failed: %v", err)
	}
	if chk, err := env.public.CheckFile(url); err != nil || chk != nil {
		t.Fatalf("passwordless link should be invalidated after moving into private folder, got %+v err=%v", chk, err)
	}
	if got, err := env.public.GetPublicFile(url, "", "1.1.1.1", "ua"); err != nil || got != nil {
		t.Fatalf("passwordless link should not be readable after folder becomes private, got %+v err=%v", got, err)
	}
	// 移出私有文件夹后恢复可见（继承为查询时计算，无需回填），无密码链接同步恢复
	if _, err := fs.MoveFiles([]int64{fOutside}, 0, env.alice); err != nil {
		t.Fatalf("alice move file out of private folder failed: %v", err)
	}
	if got := fileNames(t, env, env.bob, nil); len(got) != 1 || got[0] != "outside.txt" {
		t.Fatalf("file moved out of private folder should be visible again, got %v", got)
	}
	if chk, err := env.public.CheckFile(url); err != nil || chk == nil {
		t.Fatalf("passwordless link should recover after moving out, got %+v err=%v", chk, err)
	}

	// 移除文件夹私有标签后整体恢复可见
	if _, err := tags.ApplyFolders([]int64{root.ID}, []int64{private.ID}, "remove", env.alice); err != nil {
		t.Fatalf("remove folder tag failed: %v", err)
	}
	if got := fileNames(t, env, env.bob, nil); len(got) != 3 {
		t.Fatalf("bob should see all files after folder tag removed, got %v", got)
	}
	if got := folderNames(t, env, 0, env.bob); len(got) != 1 {
		t.Fatalf("bob should see folder after tag removed, got %v", got)
	}
}

// TestFolderPublicTagFilterAndCounts 文件夹公开标签：筛选 / 搜索 / 计数 / 未标签均按有效标签计算
func TestFolderPublicTagFilterAndCounts(t *testing.T) {
	env := setupMultiUserTest(t)
	fs, tags, folders := env.files, env.fileTags, env.folders

	root, _ := folders.Create(0, "工作", env.alice)
	sub, _ := folders.Create(root.ID, "归档", env.alice)
	f1 := createFile(t, fs, "a.txt", 10, root.ID, false, 1000)
	f2 := createFile(t, fs, "b.txt", 20, sub.ID, false, 2000)
	f3 := createFile(t, fs, "c.txt", 30, 0, false, 3000)

	tag, err := tags.Create("项目", "#1976D2", false, env.alice)
	if err != nil {
		t.Fatalf("create tag failed: %v", err)
	}
	if _, err := tags.ApplyFolders([]int64{root.ID}, []int64{tag.ID}, "add", env.alice); err != nil {
		t.Fatalf("apply folder tag failed: %v", err)
	}
	// 文件直接标签与文件夹继承标签并存
	direct, _ := tags.Create("重要", "#D32F2F", false, env.alice)
	if _, err := tags.Apply([]int64{f1}, []int64{direct.ID}, "add", env.alice); err != nil {
		t.Fatalf("apply file tag failed: %v", err)
	}

	// 标签筛选：文件夹标签命中内部全部文件（含子文件夹）
	got := fileNames(t, env, env.bob, &FileQuery{TagIDs: []int64{tag.ID}})
	if len(got) != 2 {
		t.Fatalf("folder tag filter should match 2 files, got %v", got)
	}
	// AND 筛选：直接标签 + 继承标签
	got = fileNames(t, env, env.alice, &FileQuery{TagIDs: []int64{tag.ID, direct.ID}})
	if len(got) != 1 || got[0] != "a.txt" {
		t.Fatalf("AND filter with inherited tag failed, got %v", got)
	}
	// 关键词搜索标签名命中继承文件
	got = fileNames(t, env, nil, &FileQuery{Key: "项目"})
	if len(got) != 2 {
		t.Fatalf("keyword search by folder tag name failed, got %v", got)
	}
	// 未标签筛选排除继承标签文件
	got = fileNames(t, env, nil, &FileQuery{Untagged: true})
	if len(got) != 1 || got[0] != "c.txt" {
		t.Fatalf("untagged filter should exclude inherited-tag files, got %v", got)
	}

	// 标签计数：文件数含继承，文件夹数为直接关联数
	list, err := tags.List(env.bob)
	if err != nil {
		t.Fatalf("tag list failed: %v", err)
	}
	for _, tg := range list {
		if tg.ID == tag.ID && (tg.FileCount != 2 || tg.FolderCount != 1) {
			t.Fatalf("unexpected tag counts: %+v", tg)
		}
	}

	// 文件列表返回继承标签并带 inherited 标记
	res, err := fs.ListFiles(&FileQuery{Key: "b.txt", Viewer: env.alice})
	if err != nil {
		t.Fatalf("list files failed: %v", err)
	}
	items := res.Content.([]model.FileItem)
	if len(items) != 1 || len(items[0].Tags) != 1 || !items[0].Tags[0].Inherited {
		t.Fatalf("expected inherited tag on deep file, got %+v", items)
	}
	res, _ = fs.ListFiles(&FileQuery{Key: "a.txt", Viewer: env.alice})
	items = res.Content.([]model.FileItem)
	if len(items) != 1 || len(items[0].Tags) != 2 {
		t.Fatalf("expected direct + inherited tags on file, got %+v", items)
	}
	for _, tg := range items[0].Tags {
		if tg.ID == direct.ID && tg.Inherited {
			t.Fatalf("direct tag should not be marked inherited")
		}
		if tg.ID == tag.ID && !tg.Inherited {
			t.Fatalf("folder tag should be marked inherited")
		}
	}

	// 文件夹列表返回自身标签；子目录展示继承标签
	kids, _, err := folders.ListChildren(0, env.alice)
	if err != nil || len(kids) != 1 || len(kids[0].Tags) != 1 || kids[0].Tags[0].Inherited {
		t.Fatalf("folder own tags unexpected: %+v err=%v", kids, err)
	}
	kids, _, err = folders.ListChildren(root.ID, env.alice)
	if err != nil || len(kids) != 1 || len(kids[0].Tags) != 1 || !kids[0].Tags[0].Inherited {
		t.Fatalf("sub folder inherited tags unexpected: %+v err=%v", kids, err)
	}
	// 子文件夹可见文件数只统计可见文件
	if kids[0].FileCount != 1 {
		t.Fatalf("unexpected sub folder file count: %+v", kids[0])
	}

	// replace 只替换文件夹自身标签；删除标签同时清理文件夹关联
	if _, err := tags.ApplyFolders([]int64{root.ID}, nil, "replace", env.alice); err != nil {
		t.Fatalf("clear folder tags failed: %v", err)
	}
	var relCount int64
	fs.DB.Model(&model.FolderTagRel{}).Count(&relCount)
	if relCount != 0 {
		t.Fatalf("expected folder tag rels cleared, got %d", relCount)
	}
	if _, err := tags.ApplyFolders([]int64{root.ID}, []int64{tag.ID}, "add", env.alice); err != nil {
		t.Fatalf("re-apply folder tag failed: %v", err)
	}
	if err := tags.Delete(tag.ID, env.alice); err != nil {
		t.Fatalf("delete tag failed: %v", err)
	}
	fs.DB.Model(&model.FolderTagRel{}).Count(&relCount)
	if relCount != 0 {
		t.Fatalf("expected folder tag rels cleaned after tag delete, got %d", relCount)
	}
	got = fileNames(t, env, nil, &FileQuery{Untagged: true})
	if len(got) != 2 {
		t.Fatalf("files should be untagged after folder tag deleted (f1 keeps direct tag), got %v", got)
	}
	_ = f2
	_ = f3
}

// TestFolderTagMoveAndDelete 文件夹移动继承与递归删除保护 / 清理
func TestFolderTagMoveAndDelete(t *testing.T) {
	env := setupMultiUserTest(t)
	fs, tags, folders := env.files, env.fileTags, env.folders

	privateRoot, _ := folders.Create(0, "私密", env.alice)
	pubFolder, _ := folders.Create(0, "公开", env.alice)
	fInPub := createFile(t, fs, "doc.txt", 10, pubFolder.ID, false, 1000)
	private, _ := tags.Create("私密", "#D32F2F", true, env.alice)
	if _, err := tags.ApplyFolders([]int64{privateRoot.ID}, []int64{private.ID}, "add", env.alice); err != nil {
		t.Fatalf("apply folder tag failed: %v", err)
	}

	// 公开文件夹移入私有文件夹：内部文件自动继承私有
	if _, err := folders.Move(pubFolder.ID, privateRoot.ID, env.alice); err != nil {
		t.Fatalf("move folder into private folder failed: %v", err)
	}
	if got := fileNames(t, env, env.bob, nil); len(got) != 0 {
		t.Fatalf("files in moved folder should be hidden from bob, got %v", got)
	}
	if ok, _ := canViewFile(fs.DB, fInPub, env.bob); ok {
		t.Fatalf("file in moved folder should be hidden from bob")
	}
	// 移回根目录恢复可见
	if _, err := folders.Move(pubFolder.ID, 0, env.alice); err != nil {
		t.Fatalf("move folder back to root failed: %v", err)
	}
	if got := fileNames(t, env, env.bob, nil); len(got) != 1 {
		t.Fatalf("files should be visible after moving back, got %v", got)
	}

	// 空的私有文件夹也受删除保护
	emptyPrivate, _ := folders.Create(0, "空私密", env.alice)
	if _, err := tags.ApplyFolders([]int64{emptyPrivate.ID}, []int64{private.ID}, "add", env.alice); err != nil {
		t.Fatalf("tag empty folder failed: %v", err)
	}
	if _, _, err := folders.Delete(emptyPrivate.ID, env.bob); err == nil {
		t.Fatalf("bob delete empty private folder should be rejected")
	}
	if _, _, err := folders.Delete(emptyPrivate.ID, nil); err == nil {
		t.Fatalf("guest delete empty private folder should be rejected")
	}
	// 子文件夹带私有标签时，父文件夹删除同样被保护
	parent, _ := folders.Create(0, "父目录", env.alice)
	child, _ := folders.Create(parent.ID, "私密子", env.alice)
	if _, err := tags.ApplyFolders([]int64{child.ID}, []int64{private.ID}, "add", env.alice); err != nil {
		t.Fatalf("tag child folder failed: %v", err)
	}
	if _, _, err := folders.Delete(parent.ID, env.bob); err == nil {
		t.Fatalf("bob delete parent containing private child should be rejected")
	}

	// 所有者删除：级联清理文件夹标签关联
	if _, _, err := folders.Delete(emptyPrivate.ID, env.alice); err != nil {
		t.Fatalf("alice delete own private folder failed: %v", err)
	}
	if _, _, err := folders.Delete(parent.ID, env.admin); err != nil {
		t.Fatalf("admin delete parent folder failed: %v", err)
	}
	if _, _, err := folders.Delete(privateRoot.ID, env.alice); err != nil {
		t.Fatalf("alice delete private root failed: %v", err)
	}
	var relCount int64
	fs.DB.Model(&model.FolderTagRel{}).Count(&relCount)
	if relCount != 0 {
		t.Fatalf("expected all folder tag rels cleaned after delete, got %d", relCount)
	}
}
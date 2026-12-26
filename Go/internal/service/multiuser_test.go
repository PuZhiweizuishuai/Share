package service

import (
	"path/filepath"
	"strings"
	"testing"

	"share-go/internal/model"
	"share-go/internal/repository"
)

type multiUserEnv struct {
	users     *UserService
	files     *FileService
	folders   *FolderService
	fileTags  *FileTagService
	shares    *ShareService
	shareTags *ShareTagService
	public    *PublicShareService
	admin     *model.User
	alice     *model.User
	bob       *model.User
}

func setupMultiUserTest(t *testing.T) *multiUserEnv {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "multiuser.db")
	db, err := repository.InitDB(testConfig(dbPath))
	if err != nil {
		t.Fatalf("init db failed: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.Create(&model.DiskMessage{ID: 1, UserDisk: int64Ptr(0), AvailableDisk: int64Ptr(1000000)}).Error; err != nil {
		t.Fatalf("init disk message failed: %v", err)
	}
	users := &UserService{DB: db}
	files := &FileService{DB: db, AesKey: "test-aes-key"}
	folders := &FolderService{DB: db, Files: files}
	env := &multiUserEnv{
		users:     users,
		files:     files,
		folders:   folders,
		fileTags:  &FileTagService{DB: db},
		shares:    &ShareService{DB: db},
		shareTags: &ShareTagService{DB: db},
		public:    &PublicShareService{DB: db, ShareService: &ShareService{DB: db}, ViewCount: &ViewCountService{DB: db}, AesKey: "test-aes-key"},
	}
	admin, err := users.CreateUserByAdmin("admin", "admin@example.com", "123456", model.UserRoleAdmin)
	if err != nil {
		t.Fatalf("create admin failed: %v", err)
	}
	alice, err := users.CreateUserByAdmin("alice", "alice@example.com", "123456", model.UserRoleUser)
	if err != nil {
		t.Fatalf("create alice failed: %v", err)
	}
	bob, err := users.CreateUserByAdmin("bob", "bob@example.com", "123456", model.UserRoleUser)
	if err != nil {
		t.Fatalf("create bob failed: %v", err)
	}
	env.admin, env.alice, env.bob = admin, alice, bob
	return env
}

func TestUserRegistrationAndManagement(t *testing.T) {
	env := setupMultiUserTest(t)
	svc := env.users

	// 默认关闭注册
	if enabled, err := svc.RegistrationEnabled(); err != nil || enabled {
		t.Fatalf("expected registration disabled by default, enabled=%v err=%v", enabled, err)
	}
	if _, err := svc.Register("new@example.com", "newuser", "123456"); err == nil {
		t.Fatalf("expected register rejected when disabled")
	}

	// 开启注册
	if err := svc.SetRegistrationEnabled(true); err != nil {
		t.Fatalf("enable registration failed: %v", err)
	}
	registered, err := svc.Register("New@Example.com", "newuser", "123456")
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if registered.ID <= 0 || registered.Role != model.UserRoleUser || registered.Email != "new@example.com" || registered.Password != "" {
		t.Fatalf("unexpected registered user: %+v", registered)
	}
	// 重复账号 / 邮箱（大小写不敏感）
	if _, err := svc.Register("other@example.com", "NewUser", "123456"); err == nil {
		t.Fatalf("expected duplicate username rejected")
	}
	if _, err := svc.Register("new@example.com", "otheruser", "123456"); err == nil {
		t.Fatalf("expected duplicate email rejected")
	}
	// 字段校验
	for _, tc := range []struct{ email, username, password string }{
		{"bad-email", "validuser", "123456"},
		{"valid@example.com", "a", "123456"},
		{"valid@example.com", "bad name", "123456"},
		{"valid@example.com", "validuser", "123"},
	} {
		if _, err := svc.Register(tc.email, tc.username, tc.password); err == nil {
			t.Fatalf("expected invalid register rejected: %+v", tc)
		}
	}

	// 管理员添加账号与角色校验
	added, err := svc.CreateUserByAdmin("charlie", "charlie@example.com", "abc123456", "")
	if err != nil || added.Role != model.UserRoleUser {
		t.Fatalf("admin create user failed: %v %+v", err, added)
	}
	if _, err := svc.CreateUserByAdmin("dave", "dave@example.com", "abc123456", "owner"); err == nil {
		t.Fatalf("expected invalid role rejected")
	}

	// 列表不返回密码
	list, err := svc.ListUsers()
	if err != nil || len(list) != 5 {
		t.Fatalf("list users failed: len=%d err=%v", len(list), err)
	}
	for _, u := range list {
		if u.Password != "" {
			t.Fatalf("password leaked in user list: %+v", u)
		}
	}

	// 登录与修改密码
	if login, err := svc.Login(&model.User{Username: "newuser", Password: "123456"}); err != nil || login == nil {
		t.Fatalf("login failed: %v %v", login, err)
	}
	if _, err := svc.ChangePassword(registered.ID, "wrong-old", "newpass123", ""); err == nil {
		t.Fatalf("expected wrong old password rejected")
	}
	updated, err := svc.ChangePassword(registered.ID, "123456", "newpass123", "renameduser")
	if err != nil || updated.Username != "renameduser" {
		t.Fatalf("change password failed: %v %+v", err, updated)
	}
	if login, _ := svc.Login(&model.User{Username: "renameduser", Password: "newpass123"}); login == nil {
		t.Fatalf("expected login with new password")
	}

	// 管理员修改用户：角色、邮箱、重置密码
	upd, err := svc.UpdateUserByAdmin(added.ID, "charlie2@example.com", model.UserRoleAdmin, "reset123456")
	if err != nil || upd.Role != model.UserRoleAdmin || upd.Email != "charlie2@example.com" {
		t.Fatalf("admin update user failed: %v %+v", err, upd)
	}
	if login, _ := svc.Login(&model.User{Username: "charlie", Password: "reset123456"}); login == nil {
		t.Fatalf("expected login with reset password")
	}

	// 不能删除自己 / 至少保留一个管理员
	if err := svc.DeleteUser(env.admin.ID, env.admin.ID); err == nil {
		t.Fatalf("expected self delete rejected")
	}
	// charlie 已是管理员：先降到普通用户，再验证最后一位管理员不能被降级
	if _, err := svc.UpdateUserByAdmin(added.ID, "", model.UserRoleUser, ""); err != nil {
		t.Fatalf("demote charlie failed: %v", err)
	}
	if _, err := svc.UpdateUserByAdmin(env.admin.ID, "", model.UserRoleUser, ""); err == nil {
		t.Fatalf("expected last admin demotion rejected")
	}
	if err := svc.DeleteUser(registered.ID, env.admin.ID); err != nil {
		t.Fatalf("delete user failed: %v", err)
	}
	if u, _ := svc.FindByID(registered.ID); u != nil {
		t.Fatalf("expected deleted user removed")
	}
}

func TestPrivateFileTagVisibilityAndOperations(t *testing.T) {
	env := setupMultiUserTest(t)
	fs, tags := env.files, env.fileTags

	// 未登录白名单访客不能进行任何标签管理操作
	if _, err := tags.Create("游客私密", "#1976D2", true, nil); err == nil {
		t.Fatalf("expected guest private tag rejected")
	}
	if _, err := tags.Create("游客公开", "#1976D2", false, nil); err == nil {
		t.Fatalf("expected guest public tag creation rejected")
	}
	guestTag, err := tags.Create("游客测试公共标签", "#1976D2", false, env.alice)
	if err != nil {
		t.Fatalf("alice create public tag failed: %v", err)
	}
	if _, err := tags.Update(guestTag.ID, "改名", "#000000", nil); err == nil {
		t.Fatalf("expected guest update tag rejected")
	}
	if err := tags.Delete(guestTag.ID, nil); err == nil {
		t.Fatalf("expected guest delete tag rejected")
	}
	if err := tags.Delete(guestTag.ID, env.alice); err != nil {
		t.Fatalf("alice delete public tag failed: %v", err)
	}
	alicePrivate, err := tags.Create("私密", "#D32F2F", true, env.alice)
	if err != nil || !alicePrivate.Private || alicePrivate.OwnerID != env.alice.ID {
		t.Fatalf("alice create private tag failed: %v %+v", err, alicePrivate)
	}
	// 不同用户允许创建同名私有标签
	bobPrivate, err := tags.Create("私密", "#1976D2", true, env.bob)
	if err != nil {
		t.Fatalf("bob create same-name private tag failed: %v", err)
	}
	// 同一用户私有标签不允许重名，公开标签重名检查仅针对公开标签
	if _, err := tags.Create("私密", "#1976D2", true, env.alice); err == nil {
		t.Fatalf("expected duplicate own private tag name rejected")
	}
	pubTag, err := tags.Create("公开", "#2E7D32", false, env.alice)
	if err != nil {
		t.Fatalf("create public tag failed: %v", err)
	}
	if _, err := tags.Create("公开", "#2E7D32", false, env.bob); err == nil {
		t.Fatalf("expected duplicate public tag name rejected")
	}

	fPublic := createFile(t, fs, "public.txt", 10, 0, false, 1000)
	fPrivate := createFile(t, fs, "secret.txt", 20, 0, false, 2000)
	if _, err := tags.Apply([]int64{fPublic}, []int64{pubTag.ID}, "add", nil); err == nil {
		t.Fatalf("expected guest file tag apply rejected")
	}
	if _, err := tags.Apply([]int64{fPrivate}, []int64{alicePrivate.ID}, "add", env.alice); err != nil {
		t.Fatalf("alice tag private file failed: %v", err)
	}
	// 他人不能给自己的文件使用别人的私有标签
	if _, err := tags.Apply([]int64{fPublic}, []int64{alicePrivate.ID}, "add", env.bob); err == nil {
		t.Fatalf("expected bob using alice private tag rejected")
	}
	// 他人也不能操作已被私有标签保护的文件
	if _, err := tags.Apply([]int64{fPrivate}, []int64{bobPrivate.ID}, "add", env.bob); err == nil {
		t.Fatalf("expected bob applying tag to hidden file rejected")
	}
	// 公开标签附加到两个文件用于验证计数隔离
	if _, err := tags.Apply([]int64{fPublic, fPrivate}, []int64{pubTag.ID}, "add", env.alice); err != nil {
		t.Fatalf("apply public tag failed: %v", err)
	}

	listNames := func(viewer *model.User, q *FileQuery) []string {
		t.Helper()
		if q == nil {
			q = &FileQuery{}
		}
		q.Viewer = viewer
		res, err := fs.ListFiles(q)
		if err != nil {
			t.Fatalf("ListFiles failed: %v", err)
		}
		names := make([]string, 0)
		for _, item := range res.Content.([]model.FileItem) {
			names = append(names, item.UploadFilename)
		}
		return names
	}

	// 可见性：访客 / bob 看不到私有文件，alice / admin 可见
	if got := listNames(nil, nil); len(got) != 1 || got[0] != "public.txt" {
		t.Fatalf("guest should only see public file, got %v", got)
	}
	if got := listNames(env.bob, nil); len(got) != 1 || got[0] != "public.txt" {
		t.Fatalf("bob should only see public file, got %v", got)
	}
	if got := listNames(env.alice, nil); len(got) != 2 {
		t.Fatalf("alice should see both files, got %v", got)
	}
	if got := listNames(env.admin, nil); len(got) != 2 {
		t.Fatalf("admin should see both files, got %v", got)
	}
	// 关键词搜索私有标签名不会泄露
	if got := listNames(nil, &FileQuery{Key: "私密"}); len(got) != 0 {
		t.Fatalf("guest keyword search on private tag should return none, got %v", got)
	}
	if got := listNames(env.bob, &FileQuery{TagIDs: []int64{alicePrivate.ID}}); len(got) != 0 {
		t.Fatalf("bob filter by alice private tag should return none, got %v", got)
	}
	if got := listNames(env.alice, &FileQuery{TagIDs: []int64{alicePrivate.ID}}); len(got) != 1 || got[0] != "secret.txt" {
		t.Fatalf("alice filter by own private tag failed, got %v", got)
	}

	// 标签列表与计数隔离
	tagNames := func(viewer *model.User) map[int64]model.FileTag {
		t.Helper()
		list, err := tags.List(viewer)
		if err != nil {
			t.Fatalf("tag List failed: %v", err)
		}
		out := map[int64]model.FileTag{}
		for _, tg := range list {
			out[tg.ID] = tg
		}
		return out
	}
	if m := tagNames(env.bob); len(m) != 2 || m[pubTag.ID].FileCount != 1 || m[bobPrivate.ID].FileCount != 0 || m[alicePrivate.ID].ID != 0 {
		t.Fatalf("bob tag list should contain public tag (count 1) and own private tag (count 0), got %+v", m)
	}
	if m := tagNames(env.alice); len(m) != 2 || m[pubTag.ID].FileCount != 2 || m[alicePrivate.ID].FileCount != 1 {
		t.Fatalf("alice tag list unexpected: %+v", m)
	}
	// 管理员可见全部标签：公开标签 + alice 私有 + bob 私有
	if m := tagNames(env.admin); len(m) != 3 || m[pubTag.ID].FileCount != 2 {
		t.Fatalf("admin should see all tags with full counts, got %+v", m)
	}
	// 他人不能修改/删除私有标签
	if _, err := tags.Update(alicePrivate.ID, "改名", "#000000", env.bob); err == nil {
		t.Fatalf("expected bob updating alice private tag rejected")
	}
	if err := tags.Delete(alicePrivate.ID, env.bob); err == nil {
		t.Fatalf("expected bob deleting alice private tag rejected")
	}
	if err := tags.Delete(alicePrivate.ID, nil); err == nil {
		t.Fatalf("expected guest deleting private tag rejected")
	}

	// 私人内容访问与操作保护
	if ok, _ := canViewFile(fs.DB, fPrivate, nil); ok {
		t.Fatalf("guest should not view private file")
	}
	if ok, _ := canViewFile(fs.DB, fPrivate, env.bob); ok {
		t.Fatalf("bob should not view alice private file")
	}
	if fs.CanAccessStoredFile("2026-12-23", "secret.txt", nil) || fs.CanAccessStoredFile("2026-12-23", "secret.txt", env.bob) {
		t.Fatalf("stored private file should be denied for guest/bob")
	}
	if !fs.CanAccessStoredFile("2026-12-23", "secret.txt", env.alice) || !fs.CanAccessStoredFile("2026-12-23", "secret.txt", env.admin) {
		t.Fatalf("stored private file should be accessible for owner/admin")
	}
	if !fs.CanAccessStoredFile("2026-12-23", "public.txt", nil) {
		t.Fatalf("public stored file should be accessible for guest")
	}
	if status := fs.Rename(&model.FileMessage{ID: &fPrivate, UploadFilename: "hacked.txt"}, env.bob); status != model.StatusErrorFileId {
		t.Fatalf("bob rename private file should be rejected, got %d", status)
	}
	if status := fs.Delete(&model.FileMessage{ID: &fPrivate}, env.bob); status != model.StatusErrorFileId {
		t.Fatalf("bob delete private file should be rejected, got %d", status)
	}
	if _, err := fs.MoveFiles([]int64{fPrivate}, 0, env.bob); err == nil {
		t.Fatalf("bob move private file should be rejected")
	}
	if _, err := fs.DeleteByIDs([]int64{fPrivate}, env.bob); err == nil {
		t.Fatalf("bob batch delete private file should be rejected")
	}

	// 文件夹递归删除保护：包含他人私有文件时拒绝
	folder, err := env.folders.Create(0, "秘密目录", env.alice)
	if err != nil {
		t.Fatalf("create folder failed: %v", err)
	}
	if _, err := fs.MoveFiles([]int64{fPrivate}, folder.ID, env.alice); err != nil {
		t.Fatalf("alice move private file failed: %v", err)
	}
	if _, _, err := env.folders.Delete(folder.ID, env.bob); err == nil {
		t.Fatalf("expected bob deleting folder with hidden file rejected")
	}
	if _, _, err := env.folders.Delete(folder.ID, nil); err == nil {
		t.Fatalf("expected guest deleting folder with hidden file rejected")
	}
	if filesDeleted, _, err := env.folders.Delete(folder.ID, env.alice); err != nil || filesDeleted != 1 {
		t.Fatalf("alice delete own folder failed: deleted=%d err=%v", filesDeleted, err)
	}

	// 公开分享接口：私有标签文件必须设置访问密码才能分享
	pf := model.FileMessage{ID: &fPublic}
	if res, err := env.public.PublicFile(&pf, env.alice); err != nil || res == nil || res.Url == "" {
		t.Fatalf("public share public file failed: %v", err)
	}
	fPublicPrivate := createFile(t, fs, "secret2.txt", 20, 0, false, 3000)
	_, _ = tags.Apply([]int64{fPublicPrivate}, []int64{alicePrivate.ID}, "add", env.alice)
	pf2 := model.FileMessage{ID: &fPublicPrivate}
	if _, err := env.public.PublicFile(&pf2, env.alice); err == nil || !strings.Contains(err.Error(), "访问密码") {
		t.Fatalf("expected private file share without password rejected, got err=%v", err)
	}
	pf2.HaveUserSeeKey = true
	pf2.UserSeeKey = "abc123"
	if res, err := env.public.PublicFile(&pf2, env.alice); err != nil || res == nil || res.Url == "" {
		t.Fatalf("private file share with password should succeed, got err=%v", err)
	}
}

func TestPrivateShareTagVisibilityAndOperations(t *testing.T) {
	env := setupMultiUserTest(t)
	shareSvc, tagSvc := env.shares, env.shareTags

	if _, err := tagSvc.Create("游客分享标签", "#1976D2", false, nil); err == nil {
		t.Fatalf("expected guest share tag creation rejected")
	}
	alicePrivate, err := tagSvc.Create("私密分享标签", "#D32F2F", true, env.alice)
	if err != nil {
		t.Fatalf("create private share tag failed: %v", err)
	}
	bobPrivate, err := tagSvc.Create("私密分享标签", "#1976D2", true, env.bob)
	if err != nil {
		t.Fatalf("bob same-name private share tag failed: %v", err)
	}
	pubTag, err := tagSvc.Create("公开分享标签", "#2E7D32", false, env.alice)
	if err != nil {
		t.Fatalf("create public share tag failed: %v", err)
	}

	et := 0
	publicShare := &model.Share{Data: "公开内容", EditType: &et}
	privateShare := &model.Share{Data: "私密内容", EditType: &et}
	if err := shareSvc.Save(publicShare, []int64{pubTag.ID}, env.alice); err != nil {
		t.Fatalf("save public share failed: %v", err)
	}
	if err := shareSvc.Save(privateShare, []int64{alicePrivate.ID, pubTag.ID}, env.alice); err != nil {
		t.Fatalf("save private share failed: %v", err)
	}
	publicID, privateID := *publicShare.ID, *privateShare.ID

	// bob 无法使用 alice 的私有标签保存分享
	badShare := &model.Share{Data: "越权", EditType: &et}
	if err := shareSvc.Save(badShare, []int64{alicePrivate.ID}, env.bob); err == nil {
		t.Fatalf("expected bob save share with alice private tag rejected")
	}
	if _, err := tagSvc.Apply([]int64{publicID}, []int64{alicePrivate.ID}, "add", env.bob); err == nil {
		t.Fatalf("expected bob apply alice private tag to share rejected")
	}
	if _, err := tagSvc.Apply([]int64{privateID}, []int64{bobPrivate.ID}, "add", env.bob); err == nil {
		t.Fatalf("expected bob operate hidden share rejected")
	}
	if _, err := tagSvc.Apply([]int64{publicID}, []int64{alicePrivate.ID}, "add", nil); err == nil {
		t.Fatalf("expected guest apply private tag rejected")
	}
	if _, err := tagSvc.Apply([]int64{publicID}, []int64{pubTag.ID}, "add", nil); err == nil {
		t.Fatalf("expected guest apply public share tag rejected")
	}
	if _, err := tagSvc.Update(pubTag.ID, "改名", "#000000", nil); err == nil {
		t.Fatalf("expected guest update share tag rejected")
	}
	if err := tagSvc.Delete(pubTag.ID, nil); err == nil {
		t.Fatalf("expected guest delete share tag rejected")
	}
	guestTaggedShare := &model.Share{Data: "游客带标签", EditType: &et}
	if err := shareSvc.Save(guestTaggedShare, []int64{pubTag.ID}, nil); err == nil {
		t.Fatalf("expected guest save share with tags rejected")
	}

	listData := func(viewer *model.User, q *ShareQuery) []string {
		t.Helper()
		if q == nil {
			q = &ShareQuery{}
		}
		q.Viewer = viewer
		res, err := shareSvc.ListShares(q)
		if err != nil {
			t.Fatalf("ListShares failed: %v", err)
		}
		out := make([]string, 0)
		for _, item := range res.Content.([]model.ShareItem) {
			out = append(out, item.Data)
		}
		return out
	}
	if got := listData(nil, nil); len(got) != 1 || got[0] != "公开内容" {
		t.Fatalf("guest should only see public share, got %v", got)
	}
	if got := listData(env.bob, nil); len(got) != 1 || got[0] != "公开内容" {
		t.Fatalf("bob should only see public share, got %v", got)
	}
	if got := listData(env.alice, nil); len(got) != 2 {
		t.Fatalf("alice should see both shares, got %v", got)
	}
	if got := listData(env.admin, nil); len(got) != 2 {
		t.Fatalf("admin should see both shares, got %v", got)
	}
	if got := listData(nil, &ShareQuery{Key: "私密分享标签"}); len(got) != 0 {
		t.Fatalf("guest keyword search on private tag should return none, got %v", got)
	}
	if got := listData(env.bob, &ShareQuery{TagIDs: []int64{alicePrivate.ID}}); len(got) != 0 {
		t.Fatalf("bob filter by alice private tag should return none, got %v", got)
	}
	if got := listData(env.alice, &ShareQuery{TagIDs: []int64{alicePrivate.ID}}); len(got) != 1 || got[0] != "私密内容" {
		t.Fatalf("alice filter by own private tag failed, got %v", got)
	}

	// 标签列表与计数隔离
	bobTags, err := tagSvc.List(env.bob)
	if err != nil || len(bobTags) != 2 {
		t.Fatalf("bob share tag list should contain public + bob private, got %+v err=%v", bobTags, err)
	}
	for _, tg := range bobTags {
		if tg.ID == pubTag.ID && tg.ShareCount != 1 {
			t.Fatalf("bob should only count visible share for public tag, got %d", tg.ShareCount)
		}
		if tg.ID == alicePrivate.ID {
			t.Fatalf("bob should not see alice private share tag")
		}
	}
	aliceTags, _ := tagSvc.List(env.alice)
	for _, tg := range aliceTags {
		if tg.ID == pubTag.ID && tg.ShareCount != 2 {
			t.Fatalf("alice should count both shares for public tag, got %d", tg.ShareCount)
		}
	}
	if _, err := tagSvc.Update(alicePrivate.ID, "改名", "#000000", env.bob); err == nil {
		t.Fatalf("expected bob updating alice private share tag rejected")
	}
	if err := tagSvc.Delete(alicePrivate.ID, env.bob); err == nil {
		t.Fatalf("expected bob deleting alice private share tag rejected")
	}

	// 删除保护
	if st := shareSvc.Delete(&model.Share{ID: &privateID}, env.bob); st != model.StatusForbidden {
		t.Fatalf("expected bob delete hidden share forbidden, got %d", st)
	}

	// 公开分享：私有标签分享禁止公开分享，且已公开后打上私有标签会立即失效
	publicShare2 := &model.Share{Data: "先公开后私有", EditType: &et}
	if err := shareSvc.Save(publicShare2, nil, env.alice); err != nil {
		t.Fatalf("save share failed: %v", err)
	}
	pubRes, err := env.public.PublicShare(&model.Share{ID: publicShare2.ID}, env.alice)
	if err != nil || pubRes == nil || pubRes.Url == "" {
		t.Fatalf("public share failed: %v", err)
	}
	url := pubRes.Url
	if _, err := tagSvc.Apply([]int64{*publicShare2.ID}, []int64{alicePrivate.ID}, "add", env.alice); err != nil {
		t.Fatalf("apply private tag to public share failed: %v", err)
	}
	if chk, err := env.public.CheckShare(url); err != nil || chk != nil {
		t.Fatalf("private-tagged public share should be hidden, got %+v err=%v", chk, err)
	}
	if got, err := env.public.GetPublicShare(url, "", "1.1.1.1", "ua"); err != nil || got != nil {
		t.Fatalf("private-tagged public share should not be readable, got %+v err=%v", got, err)
	}
	if _, err := env.public.PublicShare(&model.Share{ID: &privateID}, env.alice); err == nil {
		t.Fatalf("expected public share with private tag rejected")
	}
}

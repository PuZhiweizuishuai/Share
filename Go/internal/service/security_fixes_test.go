package service

import (
	"bytes"
	"mime/multipart"
	"testing"

	"share-go/internal/model"
)

// closureAncestorsSet 读取闭包表中指定文件夹的祖先集合（含自身）
func closureAncestorsSet(t *testing.T, env *multiUserEnv, folderID int64) map[int64]bool {
	t.Helper()
	var ids []int64
	if err := env.files.DB.Model(&model.FolderClosure{}).
		Where("folder_id = ?", folderID).Pluck("ancestor_id", &ids).Error; err != nil {
		t.Fatalf("query closure failed: %v", err)
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

// TestFolderClosureMaintenance 创建/移动/删除文件夹时闭包表同步维护，私有继承随移动即时变化
func TestFolderClosureMaintenance(t *testing.T) {
	env := setupMultiUserTest(t)
	folders, db := env.folders, env.files.DB

	a, err := folders.Create(0, "A", env.alice)
	if err != nil {
		t.Fatalf("create A failed: %v", err)
	}
	b, err := folders.Create(a.ID, "B", env.alice)
	if err != nil {
		t.Fatalf("create B failed: %v", err)
	}
	c, err := folders.Create(b.ID, "C", env.alice)
	if err != nil {
		t.Fatalf("create C failed: %v", err)
	}
	d, err := folders.Create(0, "D", env.alice)
	if err != nil {
		t.Fatalf("create D failed: %v", err)
	}

	// 创建后祖先链完整：C → {C, B, A}
	if got := closureAncestorsSet(t, env, c.ID); len(got) != 3 || !got[c.ID] || !got[b.ID] || !got[a.ID] {
		t.Fatalf("C ancestors expected {C,B,A}, got %v", got)
	}

	// 移动 B（携带子树 C）到 D：C → {C, B, D}，旧祖先 A 必须被摘除
	if _, err := folders.Move(b.ID, d.ID, env.alice); err != nil {
		t.Fatalf("move B to D failed: %v", err)
	}
	if got := closureAncestorsSet(t, env, c.ID); len(got) != 3 || !got[c.ID] || !got[b.ID] || !got[d.ID] || got[a.ID] {
		t.Fatalf("C ancestors after move expected {C,B,D}, got %v", got)
	}
	if got := closureAncestorsSet(t, env, b.ID); len(got) != 2 || !got[b.ID] || !got[d.ID] {
		t.Fatalf("B ancestors after move expected {B,D}, got %v", got)
	}

	// 私有继承随移动生效：D 打私有标签 → C 内文件对 bob 隐藏
	privTag, err := env.fileTags.Create("闭包私密", "#D32F2F", true, env.alice)
	if err != nil {
		t.Fatalf("create private tag failed: %v", err)
	}
	if _, err := env.fileTags.ApplyFolders([]int64{d.ID}, []int64{privTag.ID}, "add", env.alice); err != nil {
		t.Fatalf("apply folder tag failed: %v", err)
	}
	fid := createFile(t, env.files, "inside.txt", 10, c.ID, false, 1000)
	if ok, _ := canViewFile(db, fid, env.bob); ok {
		t.Fatalf("file inside private folder subtree should be hidden from bob")
	}
	if ok, _ := canViewFile(db, fid, env.alice); !ok {
		t.Fatalf("owner should still see file inside own private folder")
	}

	// 移出私有子树后恢复可见
	if _, err := folders.Move(c.ID, 0, env.alice); err != nil {
		t.Fatalf("move C to root failed: %v", err)
	}
	if got := closureAncestorsSet(t, env, c.ID); len(got) != 1 || !got[c.ID] {
		t.Fatalf("C ancestors after move to root expected {C}, got %v", got)
	}
	if ok, _ := canViewFile(db, fid, env.bob); !ok {
		t.Fatalf("file moved out of private subtree should be visible to bob")
	}

	// 递归删除 D（含 B）：闭包行一并清理
	if _, _, err := folders.Delete(d.ID, env.alice); err != nil {
		t.Fatalf("delete D failed: %v", err)
	}
	var cnt int64
	if err := db.Model(&model.FolderClosure{}).
		Where("folder_id IN ? OR ancestor_id IN ?", []int64{d.ID, b.ID}, []int64{d.ID, b.ID}).
		Count(&cnt).Error; err != nil {
		t.Fatalf("count closure failed: %v", err)
	}
	if cnt != 0 {
		t.Fatalf("expected closure rows removed for deleted subtree, got %d", cnt)
	}
}

// TestImportAllRebuildsClosure 数据导入后闭包表在同一事务内全量重建
func TestImportAllRebuildsClosure(t *testing.T) {
	env := setupMultiUserTest(t)
	db := env.files.DB
	a, err := env.folders.Create(0, "导入A", env.alice)
	if err != nil {
		t.Fatalf("create A failed: %v", err)
	}
	b, err := env.folders.Create(a.ID, "导入B", env.alice)
	if err != nil {
		t.Fatalf("create B failed: %v", err)
	}
	mv := &MoveService{DB: db}
	data, err := mv.ExportAll()
	if err != nil {
		t.Fatalf("export all failed: %v", err)
	}
	// 模拟闭包表损坏/缺失
	if err := db.Exec("DELETE FROM folder_closure_table").Error; err != nil {
		t.Fatalf("clear closure failed: %v", err)
	}
	if err := mv.ImportAll(data); err != nil {
		t.Fatalf("import all failed: %v", err)
	}
	if got := closureAncestorsSet(t, env, b.ID); len(got) != 2 || !got[b.ID] || !got[a.ID] {
		t.Fatalf("closure should be rebuilt after import, B ancestors got %v", got)
	}
}

// TestSessionVersionBumpsOnPasswordChange 改密/管理员重置密码递增会话版本，旧会话全局失效
func TestSessionVersionBumpsOnPasswordChange(t *testing.T) {
	env := setupMultiUserTest(t)
	before, err := env.users.FindByID(env.alice.ID)
	if err != nil || before == nil {
		t.Fatalf("find alice failed: %v", err)
	}
	v0 := before.SessionVersion

	if _, err := env.users.ChangePassword(env.alice.ID, "123456", "newpass123", ""); err != nil {
		t.Fatalf("change password failed: %v", err)
	}
	after, _ := env.users.FindByID(env.alice.ID)
	if after.SessionVersion != v0+1 {
		t.Fatalf("expected session version bumped to %d, got %d", v0+1, after.SessionVersion)
	}

	// 管理员仅改角色/邮箱不递增版本
	if _, err := env.users.UpdateUserByAdmin(env.alice.ID, "", model.UserRoleUser, ""); err != nil {
		t.Fatalf("admin update without password failed: %v", err)
	}
	after2, _ := env.users.FindByID(env.alice.ID)
	if after2.SessionVersion != v0+1 {
		t.Fatalf("role-only update should not bump session version, got %d", after2.SessionVersion)
	}

	// 管理员重置密码递增版本
	if _, err := env.users.UpdateUserByAdmin(env.alice.ID, "", "", "reset123456"); err != nil {
		t.Fatalf("admin reset password failed: %v", err)
	}
	after3, _ := env.users.FindByID(env.alice.ID)
	if after3.SessionVersion != v0+2 {
		t.Fatalf("expected session version bumped to %d after reset, got %d", v0+2, after3.SessionVersion)
	}
}

// TestDeleteUserCleansUpData 删除用户：标签移交操作管理员、其创建的公开分享全部取消
func TestDeleteUserCleansUpData(t *testing.T) {
	env := setupMultiUserTest(t)
	db := env.files.DB

	privTag, err := env.fileTags.Create("待移交", "#D32F2F", true, env.alice)
	if err != nil {
		t.Fatalf("create file tag failed: %v", err)
	}
	sharePrivTag, err := env.shareTags.Create("待移交分享标签", "#D32F2F", true, env.alice)
	if err != nil {
		t.Fatalf("create share tag failed: %v", err)
	}
	fid := createFile(t, env.files, "shared.txt", 10, 0, false, 1000)
	if _, err := env.public.PublicFile(&model.FileMessage{ID: &fid}, env.alice); err != nil {
		t.Fatalf("public file failed: %v", err)
	}
	et := 0
	sh := &model.Share{Data: "alice 的分享", EditType: &et}
	if err := env.shares.Save(sh, []int64{sharePrivTag.ID}, env.alice); err != nil {
		t.Fatalf("save share failed: %v", err)
	}
	// 私有标签分享无法公开，另建无标签分享用于验证公开取消
	sh2 := &model.Share{Data: "alice 的公开分享", EditType: &et}
	if err := env.shares.Save(sh2, nil, env.alice); err != nil {
		t.Fatalf("save share2 failed: %v", err)
	}
	if _, err := env.public.PublicShare(&model.Share{ID: sh2.ID, HaveUserSeeKey: true, UserSeeKey: "pw123"}, env.alice); err != nil {
		t.Fatalf("public share failed: %v", err)
	}

	if err := env.users.DeleteUser(env.alice.ID, env.admin.ID); err != nil {
		t.Fatalf("delete alice failed: %v", err)
	}

	var ft model.FileTag
	if err := db.First(&ft, privTag.ID).Error; err != nil || ft.OwnerID != env.admin.ID {
		t.Fatalf("file tag should transfer to operator admin, got %+v err=%v", ft, err)
	}
	var st model.ShareTag
	if err := db.First(&st, sharePrivTag.ID).Error; err != nil || st.OwnerID != env.admin.ID {
		t.Fatalf("share tag should transfer to operator admin, got %+v err=%v", st, err)
	}
	var fm model.FileMessage
	if err := db.First(&fm, fid).Error; err != nil {
		t.Fatalf("load file failed: %v", err)
	}
	if fm.PublicUser == nil || *fm.PublicUser || fm.Url != "" || fm.HaveUserSeeKey || fm.UserSeeKey != "" {
		t.Fatalf("deleted user's public file share should be cancelled, got %+v", fm)
	}
	var got model.Share
	if err := db.First(&got, *sh2.ID).Error; err != nil {
		t.Fatalf("load share failed: %v", err)
	}
	if got.PublicUser == nil || *got.PublicUser || got.Url != "" || got.HaveUserSeeKey || got.UserSeeKey != "" {
		t.Fatalf("deleted user's public share should be cancelled, got %+v", got)
	}
}

// TestShareUpdateWhitelistAndPublicShareKeyClearing Update 白名单不覆盖创建时间；关闭密码保护清空旧密码
func TestShareUpdateWhitelistAndPublicShareKeyClearing(t *testing.T) {
	env := setupMultiUserTest(t)
	db := env.files.DB
	et := 0
	sh := &model.Share{Data: "原始内容", EditType: &et}
	if err := env.shares.Save(sh, nil, env.alice); err != nil {
		t.Fatalf("save share failed: %v", err)
	}
	var orig model.Share
	if err := db.First(&orig, *sh.ID).Error; err != nil {
		t.Fatalf("load share failed: %v", err)
	}
	origCreateTime := *orig.CreateTime

	// 白名单更新：内容与分享状态可改，创建时间即使被篡改也不落库
	loaded := orig
	loaded.Data = "更新内容"
	bogus := int64(999)
	loaded.CreateTime = &bogus
	if err := env.shares.Update(&loaded); err != nil {
		t.Fatalf("update share failed: %v", err)
	}
	var after model.Share
	if err := db.First(&after, *sh.ID).Error; err != nil {
		t.Fatalf("reload share failed: %v", err)
	}
	if after.Data != "更新内容" {
		t.Fatalf("whitelisted field data should update, got %q", after.Data)
	}
	if after.CreateTime == nil || *after.CreateTime != origCreateTime {
		t.Fatalf("create_time must not be overwritten by Update, got %v", after.CreateTime)
	}

	// 开启密码保护 → 关闭密码保护：旧密码必须清空
	if _, err := env.public.PublicShare(&model.Share{ID: sh.ID, HaveUserSeeKey: true, UserSeeKey: "pw123"}, env.alice); err != nil {
		t.Fatalf("enable password failed: %v", err)
	}
	var withPw model.Share
	_ = db.First(&withPw, *sh.ID)
	if !withPw.HaveUserSeeKey || withPw.UserSeeKey != "pw123" {
		t.Fatalf("password should be stored, got %+v", withPw)
	}
	if _, err := env.public.PublicShare(&model.Share{ID: sh.ID, HaveUserSeeKey: false}, env.alice); err != nil {
		t.Fatalf("disable password failed: %v", err)
	}
	var noPw model.Share
	_ = db.First(&noPw, *sh.ID)
	if noPw.HaveUserSeeKey || noPw.UserSeeKey != "" {
		t.Fatalf("disabling password must clear stored key, got %+v", noPw)
	}
}

// TestSaveSameNameBatchAndDiskUsage 同批同名文件 succMap 不覆盖；磁盘占用按整批一次性累计
func TestSaveSameNameBatchAndDiskUsage(t *testing.T) {
	env := setupMultiUserTest(t)
	t.Chdir(t.TempDir()) // 上传落盘隔离到临时目录

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, content := range []string{"aaa", "bbbb"} {
		part, err := w.CreateFormFile("file[]", "same.txt")
		if err != nil {
			t.Fatalf("create form file failed: %v", err)
		}
		if _, err := part.Write([]byte(content)); err != nil {
			t.Fatalf("write part failed: %v", err)
		}
	}
	_ = w.Close()
	form, err := multipart.NewReader(&buf, w.Boundary()).ReadForm(1 << 20)
	if err != nil {
		t.Fatalf("read form failed: %v", err)
	}
	headers := form.File["file[]"]
	if len(headers) != 2 {
		t.Fatalf("expected 2 upload headers, got %d", len(headers))
	}

	res := env.files.Save(headers, 0, env.alice)
	if res.Code != 0 {
		t.Fatalf("save failed: %+v", res)
	}
	data := res.Data
	succ := data["succMap"].(map[string]string)
	if len(succ) != 2 || succ["same.txt"] == "" || succ["same.txt (2)"] == "" || succ["same.txt"] == succ["same.txt (2)"] {
		t.Fatalf("same-name uploads should get distinct succMap keys, got %v", succ)
	}
	if errs := data["errFiles"].([]string); len(errs) != 0 {
		t.Fatalf("unexpected errFiles: %v", errs)
	}
	dm, err := env.files.DiskMessage()
	if err != nil || dm.UserDisk == nil || *dm.UserDisk != 7 {
		t.Fatalf("disk usage should accumulate batch total 7, got %+v err=%v", dm, err)
	}
}
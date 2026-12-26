package service

import (
	"strconv"
	"strings"
	"testing"

	"share-go/internal/model"
	"share-go/internal/utils"
)

// TestPrivateFilePasswordShare 私有标签文件：必须密码分享，链接+密码可定向查看，凭证与文件绑定
func TestPrivateFilePasswordShare(t *testing.T) {
	env := setupMultiUserTest(t)
	fs, tags := env.files, env.fileTags

	f := createFile(t, fs, "secret.txt", 10, 0, false, 1000)
	other := createFile(t, fs, "other-secret.txt", 20, 0, false, 2000)
	public := createFile(t, fs, "open.txt", 30, 0, false, 3000)
	private, err := tags.Create("私密", "#D32F2F", true, env.alice)
	if err != nil {
		t.Fatalf("create private tag failed: %v", err)
	}
	if _, err := tags.Apply([]int64{f, other}, []int64{private.ID}, "add", env.alice); err != nil {
		t.Fatalf("apply private tag failed: %v", err)
	}

	// 无密码 / 空密码分享均被拒绝
	if _, err := env.public.PublicFile(&model.FileMessage{ID: &f}, env.alice); err == nil || !strings.Contains(err.Error(), "访问密码") {
		t.Fatalf("private share without password should be rejected, got err=%v", err)
	}
	if _, err := env.public.PublicFile(&model.FileMessage{ID: &f, HaveUserSeeKey: true, UserSeeKey: "  "}, env.alice); err == nil {
		t.Fatalf("private share with blank password should be rejected")
	}
	// 非所有者 / 访客不能分享私有文件
	if _, err := env.public.PublicFile(&model.FileMessage{ID: &f, HaveUserSeeKey: true, UserSeeKey: "pw"}, env.bob); err == nil {
		t.Fatalf("bob share alice private file should be rejected")
	}
	if _, err := env.public.PublicFile(&model.FileMessage{ID: &f, HaveUserSeeKey: true, UserSeeKey: "pw"}, nil); err == nil {
		t.Fatalf("guest share private file should be rejected")
	}

	// 设置密码后分享成功
	shared, err := env.public.PublicFile(&model.FileMessage{ID: &f, HaveUserSeeKey: true, UserSeeKey: "pw1234"}, env.alice)
	if err != nil || shared == nil || shared.Url == "" {
		t.Fatalf("password share should succeed, got err=%v", err)
	}
	if shared.UserSeeKey != "" {
		t.Fatalf("share response must not leak password")
	}
	url := shared.Url
	if chk, err := env.public.CheckFile(url); err != nil || chk == nil || !chk.HaveUserSeeKey {
		t.Fatalf("CheckFile should report password required, got %+v err=%v", chk, err)
	}
	if got, err := env.public.GetPublicFile(url, "wrong", "1.1.1.1", "ua"); err != nil || got != nil {
		t.Fatalf("wrong password should be rejected, got %+v err=%v", got, err)
	}
	got, err := env.public.GetPublicFile(url, "pw1234", "1.1.1.1", "ua")
	if err != nil || got == nil || got.UserSeeKey == "" {
		t.Fatalf("correct password should return file with key, got %+v err=%v", got, err)
	}
	key := got.UserSeeKey

	// 凭证校验：通用鉴权通过 + 文件级绑定
	if !fs.CheckSeePower(key, "1.1.1.1", false) {
		t.Fatalf("file-bound key should pass generic see-power check")
	}
	if !fs.CanAccessPrivateSharedFile("2026-12-23", "secret.txt", key, "1.1.1.1") {
		t.Fatalf("file-bound key should grant access to the shared file")
	}
	if fs.CanAccessPrivateSharedFile("2026-12-23", "secret.txt", key, "2.2.2.2") {
		t.Fatalf("key should be bound to client ip")
	}
	if fs.CanAccessPrivateSharedFile("2026-12-23", "other-secret.txt", key, "1.1.1.1") {
		t.Fatalf("key must not unlock other private files")
	}
	// 列表 / 直接下载可见性不变：访客与 bob 仍不可见
	if fs.CanAccessStoredFile("2026-12-23", "secret.txt", nil) || fs.CanAccessStoredFile("2026-12-23", "secret.txt", env.bob) {
		t.Fatalf("password share must not change stored-file visibility")
	}

	// 普通公开分享的通用凭证不能访问私有文件
	openShared, err := env.public.PublicFile(&model.FileMessage{ID: &public}, env.alice)
	if err != nil || openShared == nil {
		t.Fatalf("public share failed: %v", err)
	}
	openGot, err := env.public.GetPublicFile(openShared.Url, "", "1.1.1.1", "ua")
	if err != nil || openGot == nil || openGot.UserSeeKey == "" {
		t.Fatalf("get public file failed: %+v err=%v", openGot, err)
	}
	if fs.CanAccessPrivateSharedFile("2026-12-23", "secret.txt", openGot.UserSeeKey, "1.1.1.1") {
		t.Fatalf("generic key from public share must not unlock private files")
	}

	// 过期凭证拒绝
	expired := utils.Encrypt(
		strconv.FormatInt(utils.NowMillis()-2*model.OneHour, 10)+"#1.1.1.1#"+url, "test-aes-key")
	if fs.CanAccessPrivateSharedFile("2026-12-23", "secret.txt", expired, "1.1.1.1") {
		t.Fatalf("expired key should be rejected")
	}

	// 私有分享不允许改回无密码；原密码分享保持有效
	if _, err := env.public.PublicFile(&model.FileMessage{ID: &f}, env.alice); err == nil {
		t.Fatalf("removing password from private share should be rejected")
	}
	if got, err := env.public.GetPublicFile(url, "pw1234", "1.1.1.1", "ua"); err != nil || got == nil {
		t.Fatalf("original password share should stay valid, got %+v err=%v", got, err)
	}

	// 取消分享后链接与凭证同时失效
	if ok, err := env.public.CancelPublicFile(&model.FileMessage{ID: &f}, env.alice); err != nil || !ok {
		t.Fatalf("cancel share failed: ok=%v err=%v", ok, err)
	}
	if chk, err := env.public.CheckFile(url); err != nil || chk != nil {
		t.Fatalf("cancelled link should be invalid, got %+v err=%v", chk, err)
	}
	if fs.CanAccessPrivateSharedFile("2026-12-23", "secret.txt", key, "1.1.1.1") {
		t.Fatalf("key should be invalid after share cancelled")
	}
}

// TestPasswordShareSurvivesPrivateFolder 带密码的公开分享移入私有文件夹后仍可凭密码访问
func TestPasswordShareSurvivesPrivateFolder(t *testing.T) {
	env := setupMultiUserTest(t)
	fs, tags, folders := env.files, env.fileTags, env.folders

	f := createFile(t, fs, "report.txt", 10, 0, false, 1000)
	shared, err := env.public.PublicFile(&model.FileMessage{ID: &f, HaveUserSeeKey: true, UserSeeKey: "pw8888"}, env.alice)
	if err != nil || shared == nil || shared.Url == "" {
		t.Fatalf("password share failed: %v", err)
	}
	folder, _ := folders.Create(0, "私密目录", env.alice)
	private, _ := tags.Create("私密", "#D32F2F", true, env.alice)
	if _, err := tags.ApplyFolders([]int64{folder.ID}, []int64{private.ID}, "add", env.alice); err != nil {
		t.Fatalf("tag folder failed: %v", err)
	}
	if _, err := fs.MoveFiles([]int64{f}, folder.ID, env.alice); err != nil {
		t.Fatalf("move into private folder failed: %v", err)
	}

	// 链接仍有效，密码验证通过后可读，凭证为文件级
	if chk, err := env.public.CheckFile(shared.Url); err != nil || chk == nil {
		t.Fatalf("password link should survive moving into private folder, got %+v err=%v", chk, err)
	}
	got, err := env.public.GetPublicFile(shared.Url, "pw8888", "3.3.3.3", "ua")
	if err != nil || got == nil || got.UserSeeKey == "" {
		t.Fatalf("password access should work inside private folder, got %+v err=%v", got, err)
	}
	if !fs.CanAccessPrivateSharedFile("2026-12-23", "report.txt", got.UserSeeKey, "3.3.3.3") {
		t.Fatalf("file-bound key should work for inherited-private file")
	}
	// 移除私有标签后，密码分享退化为普通密码分享，依旧可用
	if _, err := tags.ApplyFolders([]int64{folder.ID}, []int64{private.ID}, "remove", env.alice); err != nil {
		t.Fatalf("remove folder tag failed: %v", err)
	}
	if got, err := env.public.GetPublicFile(shared.Url, "pw8888", "3.3.3.3", "ua"); err != nil || got == nil {
		t.Fatalf("password share should keep working after untagging, got %+v err=%v", got, err)
	}
}
package utils

import "testing"

// TestGetFileSuffixSanitization 后缀净化：正常后缀保留并小写，异常后缀整体丢弃
func TestGetFileSuffixSanitization(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"photo.JPG", ".jpg"},
		{"archive.tar.gz", ".gz"},
		{"doc.PdF", ".pdf"},
		{"noext", ""},
		{".hidden", ""},
		{"trailing.", ""},
		// Windows ADS / 路径分隔符 / 空白 / 超长 / 非字母数字：整体丢弃
		{"evil.txt:stream", ""},
		{"evil.txt/../../x", ""},
		{`evil.txt\..\x`, ""},
		{"evil.tx t", ""},
		{"evil.t$x", ""},
		{"evil.averyveryverylongsuffix", ""},
		{"中文.文档", ""},
		{"ok.7z", ".7z"},
	}
	for _, tc := range cases {
		if got := GetFileSuffix(tc.in); got != tc.want {
			t.Errorf("GetFileSuffix(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestNewFilenameUsesSafeSuffix 生成的存储文件名只携带净化后的后缀
func TestNewFilenameUsesSafeSuffix(t *testing.T) {
	name := NewFilename("report.PDF")
	if len(name) != 32+4 || name[32:] != ".pdf" {
		t.Fatalf("expected uuid32 + .pdf, got %q", name)
	}
	evil := NewFilename("evil.txt:ads")
	if len(evil) != 32 {
		t.Fatalf("dangerous suffix should be dropped, got %q", evil)
	}
}
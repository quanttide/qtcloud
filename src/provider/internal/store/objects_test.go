package store

import (
	"errors"
	"strings"
	"testing"
)

// 对象面：写后读得回、键不存在报 ErrNotFound。
func TestFileStoreObjects(t *testing.T) {
	st, err := New(Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if _, err := st.GetObject("metadata.json"); !errors.Is(err, ErrNotFound) {
		t.Errorf("缺键 GetObject 错误 = %v, want ErrNotFound", err)
	}
	if err := st.PutObject("metadata.json", []byte(`{"schema":"qtcloud.tenancy/1"}`)); err != nil {
		t.Fatalf("PutObject: %v", err)
	}
	raw, err := st.GetObject("metadata.json")
	if err != nil {
		t.Fatalf("GetObject: %v", err)
	}
	if !strings.Contains(string(raw), "qtcloud.tenancy/1") {
		t.Errorf("读回内容不对: %s", raw)
	}
	// 对象键带目录时自动建目录
	if err := st.PutObject("quanttide-founder/hermes/journal/a.md", []byte("x")); err != nil {
		t.Fatalf("PutObject 深层键: %v", err)
	}
	if _, err := st.GetObject("quanttide-founder/hermes/journal/a.md"); err != nil {
		t.Fatalf("深层键 GetObject: %v", err)
	}
}

// ListObjects：delimiter 为空递归列全部，为 "/" 时只列当前层、下一层进 Prefixes。
func TestFileStoreListObjects(t *testing.T) {
	st, err := New(Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	keys := []string{
		"quanttide-founder/hermes/journal/a.md",
		"quanttide-founder/hermes/journal/b.md",
		"quanttide-founder/pi/journal/c.md",
		"quanttide-tech/",
	}
	for _, k := range keys {
		if err := st.PutObject(k, []byte("body")); err != nil {
			t.Fatalf("PutObject %s: %v", k, err)
		}
	}

	all, err := st.ListObjects("", "")
	if err != nil {
		t.Fatalf("ListObjects 递归: %v", err)
	}
	if len(all.Objects) < len(keys)-1 {
		t.Errorf("递归列举对象数 = %d, want >= %d", len(all.Objects), len(keys)-1)
	}
	if len(all.Prefixes) != 0 {
		t.Errorf("递归列举不该有子前缀: %v", all.Prefixes)
	}

	top, err := st.ListObjects("", "/")
	if err != nil {
		t.Fatalf("ListObjects 顶层: %v", err)
	}
	want := []string{"quanttide-founder/", "quanttide-tech/"}
	if strings.Join(top.Prefixes, ",") != strings.Join(want, ",") {
		t.Errorf("顶层子前缀 = %v, want %v", top.Prefixes, want)
	}

	second, err := st.ListObjects("quanttide-founder/", "/")
	if err != nil {
		t.Fatalf("ListObjects 第二层: %v", err)
	}
	wantSecond := []string{"quanttide-founder/hermes/", "quanttide-founder/pi/"}
	if strings.Join(second.Prefixes, ",") != strings.Join(wantSecond, ",") {
		t.Errorf("第二层子前缀 = %v, want %v", second.Prefixes, wantSecond)
	}

	// 目录占位对象在递归列举里以 / 结尾出现（与对象存储对齐）
	found := false
	for _, obj := range all.Objects {
		if obj.Key == "quanttide-tech/" {
			found = true
		}
	}
	if !found {
		t.Errorf("递归列举里没有目录占位对象 quanttide-tech/")
	}

	// 只列某前缀下的文件：不跨层
	files, err := st.ListObjects("quanttide-founder/hermes/journal/", "/")
	if err != nil {
		t.Fatalf("ListObjects 类别层: %v", err)
	}
	if len(files.Objects) != 2 {
		t.Errorf("类别层对象数 = %d, want 2", len(files.Objects))
	}
	for _, obj := range files.Objects {
		if len(obj.ETag) != 32 {
			t.Errorf("file 驱动对象 ETag 应为 32 位大写十六进制，得到 %q", obj.ETag)
		}
	}

	// 部分文件名前缀过滤
	partial, err := st.ListObjects("quanttide-founder/hermes/journal/a", "")
	if err != nil {
		t.Fatalf("ListObjects 部分前缀: %v", err)
	}
	if len(partial.Objects) != 1 || partial.Objects[0].Key != "quanttide-founder/hermes/journal/a.md" {
		t.Errorf("部分前缀结果 = %+v", partial.Objects)
	}
}

// StatObject、PutObjectIfMatch（乐观锁）与 DeleteObject / DeletePrefix。
func TestFileStoreStatIfMatchAndDelete(t *testing.T) {
	st, err := New(Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if _, err := st.StatObject("demo/a.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("缺键 StatObject = %v, want ErrNotFound", err)
	}

	// 对象不存在时带 If-Match 写入应冲突
	if _, err := st.PutObjectIfMatch("demo/a.md", []byte("v1"), "00000000000000000000000000000000"); !errors.Is(err, ErrETagMismatch) {
		t.Errorf("不存在对象带 If-Match = %v, want ErrETagMismatch", err)
	}

	obj1, err := st.PutObjectIfMatch("demo/a.md", []byte("v1"), "")
	if err != nil {
		t.Fatalf("无条件写入: %v", err)
	}
	if obj1.Size != 2 || len(obj1.ETag) != 32 {
		t.Fatalf("写入元信息异常: %+v", obj1)
	}

	stat1, err := st.StatObject("demo/a.md")
	if err != nil {
		t.Fatalf("StatObject: %v", err)
	}
	if stat1.ETag != obj1.ETag || stat1.Size != 2 {
		t.Errorf("StatObject = %+v, want %+v", stat1, obj1)
	}

	// 错误 ETag 冲突
	if _, err := st.PutObjectIfMatch("demo/a.md", []byte("v2"), "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF"); !errors.Is(err, ErrETagMismatch) {
		t.Errorf("错误 ETag = %v, want ErrETagMismatch", err)
	}

	// 正确 ETag（带引号或小写也兼容）写入成功且 ETag 变化
	obj2, err := st.PutObjectIfMatch("demo/a.md", []byte("v2-updated"), `"`+strings.ToLower(obj1.ETag)+`"`)
	if err != nil {
		t.Fatalf("正确 ETag 写入: %v", err)
	}
	if obj2.ETag == obj1.ETag || obj2.Size != int64(len("v2-updated")) {
		t.Errorf("更新后元信息异常: %+v", obj2)
	}

	// DeleteObject 幂等
	if err := st.DeleteObject("demo/a.md"); err != nil {
		t.Fatalf("DeleteObject: %v", err)
	}
	if err := st.DeleteObject("demo/a.md"); err != nil {
		t.Fatalf("重复 DeleteObject 应幂等: %v", err)
	}

	// DeletePrefix 递归删除与空前缀保护
	if err := st.PutObject("demo/sub/b.md", []byte("b")); err != nil {
		t.Fatalf("PutObject: %v", err)
	}
	if err := st.DeletePrefix(""); err == nil {
		t.Error("空前缀 DeletePrefix 应报错")
	}
	if err := st.DeletePrefix("demo/"); err != nil {
		t.Fatalf("DeletePrefix: %v", err)
	}
	if _, err := st.StatObject("demo/sub/b.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeletePrefix 后对象仍存在: %v", err)
	}
}

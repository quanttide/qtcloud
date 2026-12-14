package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

// compact 把 JSON 压成一行，file 驱动落盘时会缩进，比较语义而非字节。
func compact(t *testing.T, raw []byte) string {
	t.Helper()
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		t.Fatalf("不是合法 JSON: %v", err)
	}
	return buf.String()
}

// 读不到（键不存在）报 ErrNotFound，供调用方与“驱动失联”分开处理。
func TestFileStoreNotFound(t *testing.T) {
	st, err := New(Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if _, err := st.Get("portal", "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get 错误 = %v, want ErrNotFound", err)
	}
	if err := st.Update("portal", "missing", []byte(`{}`)); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update 错误 = %v, want ErrNotFound", err)
	}
	if err := st.Delete("portal", "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete 错误 = %v, want ErrNotFound", err)
	}
}

// file 驱动：写后读得回、按 ID 排序、删掉就没。
func TestFileStore(t *testing.T) {
	st, err := New(Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if err := st.Put("portal", "home", []byte(`{"title":"示例"}`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, err := st.Get("portal", "home")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if compact(t, got) != `{"title":"示例"}` {
		t.Fatalf("Get = %s", got)
	}

	list, err := st.List("portal")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if compact(t, list) != `[{"title":"示例"}]` {
		t.Fatalf("List = %s", list)
	}

	if err := st.Delete("portal", "home"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := st.Get("portal", "home"); err == nil {
		t.Fatal("删掉之后 Get 应报错")
	}
}

// 创建分配 ID、更新要求记录已存在。
func TestFileStoreCreateUpdate(t *testing.T) {
	st, err := New(Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	id, err := st.Create("portal", []byte(`{"v":1}`))
	if err != nil || id == "" {
		t.Fatalf("Create: id=%q err=%v", id, err)
	}
	if err := st.Update("portal", id, []byte(`{"v":2}`)); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := st.Update("portal", "missing", []byte(`{"v":3}`)); err == nil {
		t.Fatal("更新不存在的记录应报错")
	}
}

// 驱动名写错要报错，不能默默退回 file——否则生产漏配就当成本地目录在用。
func TestUnknownDriver(t *testing.T) {
	if _, err := New(Config{Driver: "s3"}); err == nil {
		t.Fatal("未知驱动应报错")
	}
}

// oss 驱动缺桶名或缺凭据当场报错，不等到第一次读写。
func TestOSSConfigValidation(t *testing.T) {
	cases := []Config{
		{Driver: "oss"},
		{Driver: "oss", Path: "bucket"},
		{Driver: "oss", Path: "bucket", AccessKeyID: "ak"},
	}
	for _, c := range cases {
		if _, err := New(c); err == nil {
			t.Errorf("%+v 应报错", c)
		}
	}
}

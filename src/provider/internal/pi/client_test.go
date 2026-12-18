package pi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 响应体未读完前不能取消请求上下文，否则大文件读取会报 context canceled。
func TestGetFileLargeResponseNotCanceled(t *testing.T) {
	content := strings.Repeat("行\n", 400000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/agents/sbx-1/files" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"path":"big.md","content":"`))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		time.Sleep(50 * time.Millisecond)
		raw, _ := json.Marshal(content)
		_, _ = w.Write(raw[1 : len(raw)-1])
		_, _ = w.Write([]byte(`"}`))
	}))
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, RequestTimeout: 5 * time.Second})
	got, err := client.GetFile(t.Context(), "sbx-1", "big.md")
	if err != nil {
		t.Fatalf("GetFile: %v", err)
	}
	if got != content {
		t.Fatalf("content len = %d, want %d", len(got), len(content))
	}
}

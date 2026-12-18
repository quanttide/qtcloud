package workcontext

import (
	"strings"
	"testing"
)

func TestSnapshotRenderAndCompose(t *testing.T) {
	snapshot := Snapshot{
		Project:     "identity",
		Title:       "身份云",
		Description: "账号与认证",
		Resources: []Resource{
			{
				Category:      "doc",
				CategoryTitle: "文档",
				Name:          "api-reference.md",
				UpdatedAt:     "2026-12-17T10:00:00Z",
				Content:       "# API\n\n内容",
			},
		},
	}
	rendered := snapshot.Render()
	for _, expected := range []string{"项目：身份云（identity）", "说明：账号与认证", "## 类别：文档（doc）", "projects/identity/categories/doc/resources/api-reference.md"} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("Render() 缺少 %q:\n%s", expected, rendered)
		}
	}
	if strings.Contains(rendered, "# API") {
		t.Fatalf("Render() 不应直接包含资源正文:\n%s", rendered)
	}
	message := Compose(&snapshot, "总结一下")
	if !strings.Contains(message, "总结一下") || !strings.Contains(message, "api-reference.md") {
		t.Fatalf("Compose() = %q", message)
	}
	if snapshot.Digest() == "" {
		t.Fatal("Digest() 为空")
	}
	changed := snapshot
	changed.Resources = append([]Resource(nil), snapshot.Resources...)
	changed.Resources[0].UpdatedAt = "2026-12-18T10:00:00Z"
	if changed.Digest() == snapshot.Digest() {
		t.Fatal("更新时间变化后 Digest() 未变化")
	}
	changedContent := snapshot
	changedContent.Resources = append([]Resource(nil), snapshot.Resources...)
	changedContent.Resources[0].Content = "更新后的内容"
	if changedContent.WorkspaceDigest() == snapshot.WorkspaceDigest() {
		t.Fatal("资源内容变化后 WorkspaceDigest() 未变化")
	}
}

func TestSnapshotRenderEmptyAndOmitted(t *testing.T) {
	empty := Snapshot{Project: "empty"}
	if rendered := empty.Render(); !strings.Contains(rendered, "项目下暂无可用资源") {
		t.Fatalf("空快照 Render() = %q", rendered)
	}
	omitted := Snapshot{Project: "empty", Omitted: []string{"doc/large.md"}}
	if rendered := omitted.Render(); !strings.Contains(rendered, "doc/large.md") {
		t.Fatalf("Omitted Render() = %q", rendered)
	}
}

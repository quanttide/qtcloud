// Package workcontext 组装交给 Agent 的工作上下文。
//
// 这里只做领域快照的渲染与摘要，不依赖 HTTP 与 qtcloud-pi。资源快照可以由
// 对象存储读取实现提供，也可以在未来复用于工作区同步。
package workcontext

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Resource 是一个进入上下文的资源快照。
type Resource struct {
	Category      string
	CategoryTitle string
	Name          string
	UpdatedAt     string
	Content       string
}

// 快照类型：项目（过渡能力）或 qtcloud-work 工作区。
const (
	KindProject   = "project"
	KindWorkspace = "workspace"
)

// Snapshot 是某个项目或工作区的资源快照。
type Snapshot struct {
	Kind        string
	Project     string
	Title       string
	Description string
	Resources   []Resource
	// WorkspaceResources 包含项目下全部文本资源，不受上下文预算限制，供工作区同步使用。
	WorkspaceResources []Resource
	// Omitted 记录因预算或非文本原因未附正文的资源路径。
	Omitted []string
}

// SyncResources 返回用于工作区同步的完整资源集合。
func (s Snapshot) SyncResources() []Resource {
	if len(s.WorkspaceResources) > 0 {
		return s.WorkspaceResources
	}
	return s.Resources
}

// WorkspaceRoot 返回项目资源在 Agent 沙箱中的目录。
func WorkspaceRoot(project string) string {
	return fmt.Sprintf("projects/%s", project)
}

// ResourceWorkspacePath 返回单个项目资源在 Agent 沙箱中的相对路径。
func ResourceWorkspacePath(project, category, name string) string {
	return fmt.Sprintf("%s/categories/%s/resources/%s", WorkspaceRoot(project), category, name)
}

// WorkspaceFilesRoot 返回 qtcloud-work 工作区产物在 Agent 沙箱中的目录。
func WorkspaceFilesRoot(workspace string) string {
	return fmt.Sprintf("workspaces/%s", workspace)
}

// WorkspaceArtifactPath 返回单个工作区产物在 Agent 沙箱中的相对路径。
func WorkspaceArtifactPath(workspace, category, name string) string {
	return fmt.Sprintf("%s/categories/%s/artifacts/%s", WorkspaceFilesRoot(workspace), category, name)
}

// IsWorkspace 判断快照是否为 qtcloud-work 工作区快照。
func (s Snapshot) IsWorkspace() bool {
	return s.Kind == KindWorkspace
}

// FilesRoot 返回快照对应文件在 Agent 沙箱中的根目录。
func (s Snapshot) FilesRoot() string {
	if s.IsWorkspace() {
		return WorkspaceFilesRoot(s.Project)
	}
	return WorkspaceRoot(s.Project)
}

// FilePath 返回单个资源在 Agent 沙箱中的相对路径。
func (s Snapshot) FilePath(category, name string) string {
	if s.IsWorkspace() {
		return WorkspaceArtifactPath(s.Project, category, name)
	}
	return ResourceWorkspacePath(s.Project, category, name)
}

// Render 把资料清单渲染成给 Agent 的文本上下文。
// 资源正文不进入上下文，以沙箱文件为准，由 Agent 按需读取。
func (s Snapshot) Render() string {
	var b strings.Builder
	name := s.Project
	if s.Title != "" && s.Title != s.Project {
		name = fmt.Sprintf("%s（%s）", s.Title, s.Project)
	}
	resources := s.SyncResources()
	if s.IsWorkspace() {
		b.WriteString("[工作区资料]\n")
		fmt.Fprintf(&b, "工作区：%s\n", name)
		if s.Description != "" {
			fmt.Fprintf(&b, "说明：%s\n", s.Description)
		}
		fmt.Fprintf(&b, "沙箱目录：%s/\n", s.FilesRoot())
		b.WriteString("工作区产物已同步到沙箱文件，需要内容时请读取文件；修改文件或按类别目录新增/删除文件后，系统会列出变更，由用户确认写回工作区。\n")
		if len(resources) == 0 {
			b.WriteString("工作区内暂无产物。\n")
		}
	} else {
		b.WriteString("[项目资料]\n")
		fmt.Fprintf(&b, "项目：%s\n", name)
		if s.Description != "" {
			fmt.Fprintf(&b, "说明：%s\n", s.Description)
		}
		fmt.Fprintf(&b, "工作区目录：%s/\n", s.FilesRoot())
		b.WriteString("项目资源已同步到工作区对应文件，需要内容时请读取文件；修改文件或按类别目录新增文件后，系统会列出变更，由用户确认写回项目。\n")
		if len(resources) == 0 {
			b.WriteString("项目下暂无可用资源。\n")
		}
	}
	category := ""
	for _, resource := range resources {
		if resource.Category != category {
			category = resource.Category
			label := category
			if strings.TrimSpace(resource.CategoryTitle) != "" && resource.CategoryTitle != category {
				label = fmt.Sprintf("%s（%s）", resource.CategoryTitle, category)
			}
			fmt.Fprintf(&b, "\n## 类别：%s\n", label)
		}
		line := fmt.Sprintf("- %s", s.FilePath(resource.Category, resource.Name))
		if resource.UpdatedAt != "" {
			line += fmt.Sprintf("（更新于 %s）", resource.UpdatedAt)
		}
		b.WriteString(line + "\n")
	}
	if len(s.Omitted) > 0 {
		fmt.Fprintf(&b, "\n以下资源不是 UTF-8 文本，未同步到工作区：%s\n", strings.Join(s.Omitted, "、"))
	}
	return strings.TrimRight(b.String(), "\n")
}

// Digest 是资料清单与资源内容的摘要，用于判断上下文是否需要重新注入。
func (s Snapshot) Digest() string {
	sum := sha256.Sum256([]byte(s.Render() + "\x00" + s.WorkspaceDigest()))
	return hex.EncodeToString(sum[:])
}

// WorkspaceDigest 是完整资源内容的摘要，用于判断工作区文件是否需要重新同步。
func (s Snapshot) WorkspaceDigest() string {
	h := sha256.New()
	for _, resource := range s.SyncResources() {
		fmt.Fprintf(h, "%s/%s/%s\x00%s\x00", resource.Category, resource.Name, resource.UpdatedAt, resource.Content)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Compose 把项目资料上下文与用户消息拼成发给 Agent 的文本。
func Compose(snapshot *Snapshot, message string) string {
	if snapshot == nil {
		return message
	}
	return snapshot.Render() + "\n\n---\n\n[用户消息]\n" + message
}

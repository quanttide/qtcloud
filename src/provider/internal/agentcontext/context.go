// Package agentcontext 组装交给 Agent 的项目资源上下文。
//
// 这里只做领域快照的渲染与摘要，不依赖 HTTP 与 qtcloud-pi。资源快照可以由
// 对象存储读取实现提供，也可以在未来复用于工作区同步。
package agentcontext

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	// DefaultBudgetBytes 是单次注入上下文的字节上限。
	DefaultBudgetBytes = 32 << 10
	// MaxResourceBytes 是单个资源进入上下文的字节上限。
	MaxResourceBytes = 8 << 10
)

// Resource 是一个进入上下文的资源快照。
type Resource struct {
	Category      string
	CategoryTitle string
	Name          string
	UpdatedAt     string
	Content       string
}

// Snapshot 是某个项目的资源快照。
type Snapshot struct {
	Project     string
	Title       string
	Description string
	Resources   []Resource
	// Omitted 记录因预算或非文本原因未附正文的资源路径。
	Omitted []string
}

// Render 把快照渲染成给 Agent 的纯文本上下文。
func (s Snapshot) Render() string {
	var b strings.Builder
	b.WriteString("[项目资料]\n")
	name := s.Project
	if s.Title != "" && s.Title != s.Project {
		name = fmt.Sprintf("%s（%s）", s.Title, s.Project)
	}
	fmt.Fprintf(&b, "项目：%s\n", name)
	if s.Description != "" {
		fmt.Fprintf(&b, "说明：%s\n", s.Description)
	}
	if len(s.Resources) == 0 {
		b.WriteString("项目下暂无可用资源。\n")
	}
	category := ""
	for _, resource := range s.Resources {
		if resource.Category != category {
			category = resource.Category
			label := category
			if strings.TrimSpace(resource.CategoryTitle) != "" && resource.CategoryTitle != category {
				label = fmt.Sprintf("%s（%s）", resource.CategoryTitle, category)
			}
			fmt.Fprintf(&b, "\n## 类别：%s\n", label)
		}
		fmt.Fprintf(&b, "\n### %s\n", resource.Name)
		if resource.UpdatedAt != "" {
			fmt.Fprintf(&b, "更新时间：%s\n", resource.UpdatedAt)
		}
		b.WriteString(resource.Content)
		if !strings.HasSuffix(resource.Content, "\n") {
			b.WriteByte('\n')
		}
	}
	if len(s.Omitted) > 0 {
		fmt.Fprintf(&b, "\n以下资源因长度限制未附正文：%s\n", strings.Join(s.Omitted, "、"))
	}
	return strings.TrimRight(b.String(), "\n")
}

// Digest 是快照渲染结果的摘要，用于判断上下文是否需要重新注入。
func (s Snapshot) Digest() string {
	sum := sha256.Sum256([]byte(s.Render()))
	return hex.EncodeToString(sum[:])
}

// Compose 把项目资料上下文与用户消息拼成发给 Agent 的文本。
func Compose(snapshot *Snapshot, message string) string {
	if snapshot == nil {
		return message
	}
	return snapshot.Render() + "\n\n---\n\n[用户消息]\n" + message
}

package handler

// 项目资源上下文：把项目下的资源组装成给 Agent 的文本快照。
//
// 快照的语义与渲染在 internal/agentcontext，这里只负责从对象存储读数。
// Agent 运行时（qtcloud-pi）只收到拼好的文本，不接触资源存储结构。

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-provider/internal/agentcontext"
	"github.com/quanttide/qtcloud-provider/internal/store"
)

const contextPreambleReserve = 512

// contextSource 产出指定项目的资源快照，供消息发送时注入上下文。
type contextSource interface {
	Snapshot(ctx context.Context, tenant, project string) (*agentcontext.Snapshot, error)
}

type storeContextSource struct {
	st store.Store
}

func (s *storeContextSource) Snapshot(_ context.Context, tenant, project string) (*agentcontext.Snapshot, error) {
	rec, err := loadProjectRecord(s.st, tenant, project)
	if err != nil {
		return nil, err
	}
	snapshot := &agentcontext.Snapshot{
		Project:     rec.Name,
		Title:       rec.Title,
		Description: rec.Description,
	}

	titles := map[string]string{}
	if md, err := loadMetadata(s.st); err == nil {
		for _, category := range md.Categories {
			titles[category.Name] = category.Title
		}
	}

	used := contextPreambleReserve
	for _, category := range rec.Categories {
		prefix := fmt.Sprintf("%s/%s/%s/", tenant, project, category)
		listing, err := s.st.ListObjects(prefix, "/")
		if err != nil {
			return nil, err
		}
		objects := make([]store.Object, 0, len(listing.Objects))
		for _, obj := range listing.Objects {
			if strings.HasSuffix(obj.Key, "/") {
				continue
			}
			objects = append(objects, obj)
		}
		sort.Slice(objects, func(i, j int) bool { return objects[i].Key < objects[j].Key })

		for _, obj := range objects {
			name := strings.TrimPrefix(obj.Key, prefix)
			if name == "" {
				continue
			}
			raw, err := s.st.GetObject(obj.Key)
			if err != nil {
				return nil, err
			}
			if !utf8.Valid(raw) {
				snapshot.Omitted = append(snapshot.Omitted, fmt.Sprintf("%s/%s", category, name))
				continue
			}
			content := string(raw)
			if len(content) > agentcontext.MaxResourceBytes {
				content = truncateUTF8(content, agentcontext.MaxResourceBytes) + "\n…（内容过长，已截断）"
			}
			updatedAt := obj.UpdatedAt.Format(time.RFC3339)
			resource := agentcontext.Resource{
				Category:      category,
				CategoryTitle: titles[category],
				Name:          name,
				UpdatedAt:     updatedAt,
				Content:       content,
			}
			entrySize := len(category) + len(resource.CategoryTitle) + len(name) + len(updatedAt) + len(content) + 64
			if used+entrySize > agentcontext.DefaultBudgetBytes {
				snapshot.Omitted = append(snapshot.Omitted, fmt.Sprintf("%s/%s", category, name))
				continue
			}
			snapshot.Resources = append(snapshot.Resources, resource)
			used += entrySize
		}
	}
	return snapshot, nil
}

func truncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

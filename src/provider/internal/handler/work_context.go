package handler

// 项目资源上下文：把项目下的资源组装成给 Agent 的文本快照。
//
// 快照的语义与渲染在 internal/workcontext，这里只负责从对象存储读数。
// Agent 运行时（qtcloud-pi）只收到拼好的文本，不接触资源存储结构。

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workcontext"
)

const contextPreambleReserve = 512

// contextSource 产出指定项目的资源快照，供消息发送时注入上下文。
type contextSource interface {
	Snapshot(ctx context.Context, tenant, project string) (*workcontext.Snapshot, error)
}

type storeContextSource struct {
	st store.Store
}

func (s *storeContextSource) Snapshot(_ context.Context, tenant, project string) (*workcontext.Snapshot, error) {
	rec, err := loadProjectRecord(s.st, tenant, project)
	if err != nil {
		return nil, err
	}
	snapshot := &workcontext.Snapshot{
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
			budgetSize := len(content)
			if budgetSize > workcontext.MaxResourceBytes {
				budgetSize = workcontext.MaxResourceBytes
			}
			updatedAt := obj.UpdatedAt.Format(time.RFC3339)
			resource := workcontext.Resource{
				Category:      category,
				CategoryTitle: titles[category],
				Name:          name,
				UpdatedAt:     updatedAt,
				Content:       content,
			}
			entrySize := len(category) + len(resource.CategoryTitle) + len(name) + len(updatedAt) + budgetSize + 128
			snapshot.WorkspaceResources = append(snapshot.WorkspaceResources, resource)
			if used+entrySize > workcontext.DefaultBudgetBytes {
				snapshot.Omitted = append(snapshot.Omitted, fmt.Sprintf("%s/%s", category, name))
				continue
			}
			snapshot.Resources = append(snapshot.Resources, resource)
			used += entrySize
		}
	}
	return snapshot, nil
}

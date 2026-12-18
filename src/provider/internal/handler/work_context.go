package handler

// 项目资源上下文：读取项目下的资源，生成工作区同步内容与资料清单。
//
// 资源正文写入 Agent 工作区；消息里只注入资料清单，不直接携带正文。
// 快照语义与渲染在 internal/workcontext，这里只负责从对象存储读数。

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
			resource := workcontext.Resource{
				Category:      category,
				CategoryTitle: titles[category],
				Name:          name,
				UpdatedAt:     obj.UpdatedAt.Format(time.RFC3339),
				Content:       string(raw),
			}
			snapshot.Resources = append(snapshot.Resources, resource)
			snapshot.WorkspaceResources = append(snapshot.WorkspaceResources, resource)
		}
	}
	return snapshot, nil
}

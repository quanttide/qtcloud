package handler

// 项目资源上下文：读取工作区（workspace）下的类别与产物，生成工作区同步内容与资料清单。
//
// 项目内容不在 qtcloud 自己的桶里：qtcloud-work provider 通过工作区 API 持有产物；
// 这里只经 workprovider 客户端读取，不直接访问对方桶。
// 快照语义与渲染在 internal/workcontext。

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workcontext"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
)

// errWorkNotConfigured 表示未配置 qtcloud-work provider 基址。
var errWorkNotConfigured = errors.New("未配置 qtcloud-work 服务")

// contextSource 产出项目或 qtcloud-work 工作区的资源快照，供消息发送时注入上下文。
type contextSource interface {
	Snapshot(ctx context.Context, tenant, project string) (*workcontext.Snapshot, error)
	WorkspaceSnapshot(ctx context.Context, workspace string) (*workcontext.Snapshot, error)
}

type workContextSource struct {
	st   store.Store
	work *workprovider.Client
}

func (s *workContextSource) Snapshot(ctx context.Context, tenant, project string) (*workcontext.Snapshot, error) {
	rec, err := loadProjectRecord(s.st, tenant, project)
	if err != nil {
		return nil, err
	}
	if s.work == nil {
		return nil, errWorkNotConfigured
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
		artifacts, err := s.work.ListArtifacts(ctx, project, category)
		if err != nil {
			if workprovider.IsNotFound(err) {
				continue
			}
			return nil, err
		}
		for _, artifact := range artifacts {
			raw, _, err := s.work.GetArtifact(ctx, project, category, artifact.Name)
			if err != nil {
				if workprovider.IsNotFound(err) {
					continue
				}
				return nil, err
			}
			if !utf8.Valid(raw) {
				snapshot.Omitted = append(snapshot.Omitted, fmt.Sprintf("%s/%s", category, artifact.Name))
				continue
			}
			updatedAt := artifact.UpdatedAt
			if updatedAt == "" {
				updatedAt = time.Now().UTC().Format(time.RFC3339)
			}
			resource := workcontext.Resource{
				Category:      category,
				CategoryTitle: titles[category],
				Name:          artifact.Name,
				UpdatedAt:     updatedAt,
				Content:       string(raw),
			}
			snapshot.Resources = append(snapshot.Resources, resource)
			snapshot.WorkspaceResources = append(snapshot.WorkspaceResources, resource)
		}
	}
	return snapshot, nil
}

// WorkspaceSnapshot 读取 qtcloud-work 工作区、类别与产物正文，组装工作区快照。
func (s *workContextSource) WorkspaceSnapshot(ctx context.Context, workspace string) (*workcontext.Snapshot, error) {
	if s.work == nil {
		return nil, errWorkNotConfigured
	}
	ws, err := s.work.GetWorkspace(ctx, workspace)
	if err != nil {
		return nil, err
	}
	categories, err := s.work.ListCategories(ctx, workspace)
	if err != nil {
		return nil, err
	}
	titles := map[string]string{}
	if md, err := loadMetadata(s.st); err == nil {
		for _, category := range md.Categories {
			titles[category.Name] = category.Title
		}
	}
	snapshot := &workcontext.Snapshot{
		Kind:        workcontext.KindWorkspace,
		Project:     workspace,
		Title:       ws.Title,
		Description: ws.Description,
	}
	for _, category := range categories {
		artifacts, err := s.work.ListArtifacts(ctx, workspace, category.Name)
		if err != nil {
			if workprovider.IsNotFound(err) {
				continue
			}
			return nil, err
		}
		for _, artifact := range artifacts {
			raw, _, err := s.work.GetArtifact(ctx, workspace, category.Name, artifact.Name)
			if err != nil {
				if workprovider.IsNotFound(err) {
					continue
				}
				return nil, err
			}
			if !utf8.Valid(raw) {
				snapshot.Omitted = append(snapshot.Omitted, fmt.Sprintf("%s/%s", category.Name, artifact.Name))
				continue
			}
			updatedAt := artifact.UpdatedAt
			if updatedAt == "" {
				updatedAt = time.Now().UTC().Format(time.RFC3339)
			}
			resource := workcontext.Resource{
				Category:      category.Name,
				CategoryTitle: titles[category.Name],
				Name:          artifact.Name,
				UpdatedAt:     updatedAt,
				Content:       string(raw),
			}
			snapshot.Resources = append(snapshot.Resources, resource)
			snapshot.WorkspaceResources = append(snapshot.WorkspaceResources, resource)
		}
	}
	return snapshot, nil
}

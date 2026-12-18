package handler

// Agent 工作区与项目资源：发送消息前把项目资源写入沙箱，回合后列出差异供用户确认写回。

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/pi"
	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workcontext"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
)

// WorkspaceChange 是一个工作区文件相对项目资源的待确认变更。
type WorkspaceChange struct {
	Action   string `json:"action"`
	Category string `json:"category"`
	Resource string `json:"resource"`
	Path     string `json:"path"`
	Size     int    `json:"size,omitempty"`
}

// workspaceRequestError 是工作区写回过程中带回 HTTP 语义的错误。
type workspaceRequestError struct {
	status  int
	code    string
	message string
}

func (e *workspaceRequestError) Error() string { return e.message }

func projectContextKey(project string) string {
	return "project:" + project
}

func workspaceContextKey(workspace string) string {
	return "workspace:" + workspace
}

// prepareMessageContext 读取项目资源快照，把资源同步到 Agent 工作区，并在需要时注入资料清单。
func (s *agentSupport) prepareMessageContext(ctx context.Context, tenant, agentID string, state *agentState, save func() error, project, message string) (string, bool, error) {
	if project == "" {
		return message, false, nil
	}
	snapshot, err := s.contexts.Snapshot(ctx, tenant, project)
	if err != nil {
		return "", false, err
	}
	return s.applySnapshot(ctx, agentID, state, save, projectContextKey(project), snapshot, message)
}

// prepareWorkspaceContext 读取 qtcloud-work 工作区快照，把产物同步到 Agent 沙箱，并在需要时注入工作区资料清单。
func (s *agentSupport) prepareWorkspaceContext(ctx context.Context, workspace, agentID string, state *agentState, save func() error, message string) (string, bool, error) {
	snapshot, err := s.contexts.WorkspaceSnapshot(ctx, workspace)
	if err != nil {
		return "", false, err
	}
	return s.applySnapshot(ctx, agentID, state, save, workspaceContextKey(workspace), snapshot, message)
}

// applySnapshot 把快照中的资源同步进沙箱，并在快照变化时把资料清单拼到用户消息前。
func (s *agentSupport) applySnapshot(ctx context.Context, agentID string, state *agentState, save func() error, key string, snapshot *workcontext.Snapshot, message string) (string, bool, error) {
	if len(snapshot.SyncResources()) > 0 {
		if err := s.syncWorkspace(ctx, agentID, state, save, key, snapshot); err != nil {
			return "", false, err
		}
	}
	if snapshot.IsWorkspace() || len(snapshot.Resources) > 0 || len(snapshot.Omitted) > 0 {
		digest := snapshot.Digest()
		if state.ContextKey != key || state.ContextDigest != digest {
			state.ContextKey = key
			state.ContextDigest = digest
			return workcontext.Compose(snapshot, message), true, nil
		}
	}
	return message, false, nil
}

func (s *agentSupport) syncWorkspace(ctx context.Context, agentID string, state *agentState, save func() error, key string, snapshot *workcontext.Snapshot) error {
	syncResources := snapshot.SyncResources()
	desired := make(map[string]string, len(syncResources))
	files := make([]string, 0, len(syncResources))
	for _, resource := range syncResources {
		path := snapshot.FilePath(resource.Category, resource.Name)
		if !validWorkspacePath(path) {
			continue
		}
		desired[path] = resource.Content
		files = append(files, path)
	}
	sort.Strings(files)
	digest := snapshot.WorkspaceDigest()
	if state.SyncKey == key && state.SyncDigest == digest {
		return nil
	}
	if state.SyncKey == key {
		for _, old := range state.SyncFiles {
			if _, ok := desired[old]; ok {
				continue
			}
			if err := s.pi.DeleteFile(ctx, agentID, old); err != nil && !pi.IsNotFound(err) {
				return err
			}
		}
	}
	for _, path := range files {
		if err := s.pi.PutFile(ctx, agentID, path, desired[path]); err != nil {
			return err
		}
	}
	state.SyncKey = key
	state.SyncDigest = digest
	state.SyncFiles = files
	return save()
}

func parseWorkspaceResourcePath(project, path string) (string, string, bool) {
	prefix := workcontext.WorkspaceRoot(project) + "/categories/"
	return parseCategoryFilePath(path, prefix, "resources")
}

func parseWorkspaceArtifactPath(workspace, path string) (string, string, bool) {
	prefix := workcontext.WorkspaceFilesRoot(workspace) + "/categories/"
	return parseCategoryFilePath(path, prefix, "artifacts")
}

func parseCategoryFilePath(path, prefix, leaf string) (string, string, bool) {
	if !strings.HasPrefix(path, prefix) {
		return "", "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) != 3 || parts[1] != leaf {
		return "", "", false
	}
	category, resource := parts[0], parts[2]
	if category == "" || category == "." || category == ".." || strings.Contains(category, "\\") || !validResourceName(resource) || strings.Contains(resource, "\\") {
		return "", "", false
	}
	return category, resource, true
}

func (s *agentSupport) workspaceChanges(ctx context.Context, tenant, agentID string, state *agentState, project string) ([]WorkspaceChange, error) {
	projectRec, err := loadProjectRecord(s.st, tenant, project)
	if err != nil {
		return nil, err
	}
	if s.work == nil {
		return nil, errWorkNotConfigured
	}
	enabled := make(map[string]bool, len(projectRec.Categories))
	for _, category := range projectRec.Categories {
		enabled[category] = true
	}
	files, err := s.pi.ListFiles(ctx, agentID, workcontext.WorkspaceRoot(project)+"/")
	if err != nil {
		return nil, err
	}
	present := make(map[string]bool, len(files))
	changes := make([]WorkspaceChange, 0)
	for _, path := range files {
		if !validWorkspacePath(path) {
			continue
		}
		category, resource, ok := parseWorkspaceResourcePath(project, path)
		if !ok || !enabled[category] {
			continue
		}
		present[path] = true
		content, err := s.pi.GetFile(ctx, agentID, path)
		if err != nil {
			return nil, err
		}
		existing, _, err := s.work.GetArtifact(ctx, project, category, resource)
		if err != nil {
			if workprovider.IsNotFound(err) {
				changes = append(changes, WorkspaceChange{Action: "create", Category: category, Resource: resource, Path: path, Size: len(content)})
				continue
			}
			return nil, err
		}
		if string(existing) != content {
			changes = append(changes, WorkspaceChange{Action: "update", Category: category, Resource: resource, Path: path, Size: len(content)})
		}
	}
	if state.SyncKey == projectContextKey(project) {
		for _, old := range state.SyncFiles {
			if present[old] {
				continue
			}
			category, resource, ok := parseWorkspaceResourcePath(project, old)
			if !ok || !enabled[category] {
				continue
			}
			if _, _, err := s.work.GetArtifact(ctx, project, category, resource); err != nil {
				if workprovider.IsNotFound(err) {
					continue
				}
				return nil, err
			}
			changes = append(changes, WorkspaceChange{Action: "delete", Category: category, Resource: resource, Path: old})
		}
	}
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Path == changes[j].Path {
			return changes[i].Action < changes[j].Action
		}
		return changes[i].Path < changes[j].Path
	})
	return changes, nil
}

// workspaceArtifactChanges 对比 Agent 沙箱内的工作区文件与 qtcloud-work 产物，列出待确认变更。
func (s *agentSupport) workspaceArtifactChanges(ctx context.Context, agentID string, state *agentState, workspace string) ([]WorkspaceChange, error) {
	if s.work == nil {
		return nil, errWorkNotConfigured
	}
	if _, err := s.work.GetWorkspace(ctx, workspace); err != nil {
		return nil, err
	}
	files, err := s.pi.ListFiles(ctx, agentID, workcontext.WorkspaceFilesRoot(workspace)+"/")
	if err != nil {
		return nil, err
	}
	present := make(map[string]bool, len(files))
	changes := make([]WorkspaceChange, 0)
	for _, path := range files {
		if !validWorkspacePath(path) {
			continue
		}
		category, resource, ok := parseWorkspaceArtifactPath(workspace, path)
		if !ok {
			continue
		}
		present[path] = true
		content, err := s.pi.GetFile(ctx, agentID, path)
		if err != nil {
			return nil, err
		}
		existing, _, err := s.work.GetArtifact(ctx, workspace, category, resource)
		if err != nil {
			if workprovider.IsNotFound(err) {
				changes = append(changes, WorkspaceChange{Action: "create", Category: category, Resource: resource, Path: path, Size: len(content)})
				continue
			}
			return nil, err
		}
		if string(existing) != content {
			changes = append(changes, WorkspaceChange{Action: "update", Category: category, Resource: resource, Path: path, Size: len(content)})
		}
	}
	if state.SyncKey == workspaceContextKey(workspace) {
		for _, old := range state.SyncFiles {
			if present[old] {
				continue
			}
			category, resource, ok := parseWorkspaceArtifactPath(workspace, old)
			if !ok {
				continue
			}
			if _, _, err := s.work.GetArtifact(ctx, workspace, category, resource); err != nil {
				if workprovider.IsNotFound(err) {
					continue
				}
				return nil, err
			}
			changes = append(changes, WorkspaceChange{Action: "delete", Category: category, Resource: resource, Path: old})
		}
	}
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Path == changes[j].Path {
			return changes[i].Action < changes[j].Action
		}
		return changes[i].Path < changes[j].Path
	})
	return changes, nil
}

func resolveWorkspaceProject(r *http.Request, pathProject string) (string, bool) {
	queryProject := strings.TrimSpace(r.URL.Query().Get("project"))
	if pathProject != "" {
		if queryProject != "" && queryProject != pathProject {
			return "", false
		}
		return pathProject, true
	}
	if queryProject == "" {
		return "", false
	}
	return queryProject, true
}

func readWorkspaceApplyProject(r *http.Request, pathProject string) (string, bool) {
	var req struct {
		Project string `json:"project"`
	}
	if r.Body != nil {
		body, _ := io.ReadAll(io.LimitReader(r.Body, maxAgentMessageBytes))
		if len(body) > 0 {
			_ = json.Unmarshal(body, &req)
		}
	}
	project := strings.TrimSpace(req.Project)
	if pathProject != "" {
		if project != "" && project != pathProject {
			return "", false
		}
		return pathProject, true
	}
	if project == "" {
		return "", false
	}
	return project, true
}

func writeWorkspaceFailure(w http.ResponseWriter, r *http.Request, err error) {
	var piErr *pi.Error
	var reqErr *workspaceRequestError
	var wpErr *workprovider.Error
	switch {
	case errors.As(err, &reqErr):
		writeError(w, r, reqErr.status, reqErr.code, reqErr.message)
	case errors.As(err, &piErr):
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "qtcloud-pi 调用失败: "+err.Error())
	case errors.Is(err, store.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
	case errors.Is(err, errWorkNotConfigured):
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
	case errors.As(err, &wpErr):
		if workprovider.IsNotFound(err) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "qtcloud-work 服务不可用")
	default:
		writeError(w, r, http.StatusInternalServerError, "internal_error", "工作区操作失败: "+err.Error())
	}
}

func (h *AgentsHandler) projectWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	project, ok := resolveWorkspaceProject(r, projectName)
	if !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "project 与路径不一致")
		return
	}
	agentID := r.PathValue("agentId")
	rec, ok, status, code, msg := h.loadAgentRecord(p, projectName, agentID)
	if !ok {
		writeError(w, r, status, code, msg)
		return
	}
	changes, err := h.workspaceChanges(r.Context(), p.Tenant, rec.ID, &rec.agentState, project)
	if err != nil {
		writeWorkspaceFailure(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project": project,
		"changes": changes,
	})
}

func (h *AgentsHandler) projectWorkspaceApply(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	project, ok := readWorkspaceApplyProject(r, projectName)
	if !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "project 与路径不一致")
		return
	}
	agentID := r.PathValue("agentId")
	rec, ok, status, code, msg := h.loadAgentRecord(p, projectName, agentID)
	if !ok {
		writeError(w, r, status, code, msg)
		return
	}
	changes, applied, err := h.applyWorkspace(r.Context(), p, rec.ID, &rec.agentState, func() error {
		return h.saveAgentRecord(*rec)
	}, project)
	if err != nil {
		writeWorkspaceFailure(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project": project,
		"applied": applied,
		"changes": changes,
	})
}

type preparedWorkspaceChange struct {
	change  WorkspaceChange
	content []byte
}

func (s *agentSupport) applyWorkspace(ctx context.Context, p *auth.Principal, agentID string, state *agentState, save func() error, project string) ([]WorkspaceChange, int, error) {
	changes, err := s.workspaceChanges(ctx, p.Tenant, agentID, state, project)
	if err != nil {
		return nil, 0, err
	}
	if s.work == nil {
		return nil, 0, errWorkNotConfigured
	}
	items := make([]preparedWorkspaceChange, 0, len(changes))
	for _, change := range changes {
		if change.Action == "delete" {
			items = append(items, preparedWorkspaceChange{change: change})
			continue
		}
		content, err := s.pi.GetFile(ctx, agentID, change.Path)
		if err != nil {
			return nil, 0, err
		}
		if len(content) > maxResourceUploadBytes {
			return nil, 0, &workspaceRequestError{
				status:  http.StatusRequestEntityTooLarge,
				code:    "payload_too_large",
				message: "资源正文超过 16 MiB 上限: " + change.Path,
			}
		}
		items = append(items, preparedWorkspaceChange{change: change, content: []byte(content)})
	}
	for _, item := range items {
		change := item.change
		if change.Action == "delete" {
			if err := s.work.DeleteArtifact(ctx, project, change.Category, change.Resource); err != nil {
				return nil, 0, err
			}
			s.audit.Record(ctx, auth.AuditEntry{
				Actor:    p.Actor(),
				Action:   "resource.delete",
				Tenant:   p.Tenant,
				Project:  project,
				Category: change.Category,
				Resource: change.Resource,
				Status:   http.StatusNoContent,
			})
			continue
		}
		if _, err := s.work.PutArtifact(ctx, project, change.Category, change.Resource, item.content, ""); err != nil {
			return nil, 0, err
		}
		s.audit.Record(ctx, auth.AuditEntry{
			Actor:    p.Actor(),
			Action:   "resource.put",
			Tenant:   p.Tenant,
			Project:  project,
			Category: change.Category,
			Resource: change.Resource,
			Status:   http.StatusOK,
		})
	}
	state.ContextKey = ""
	state.ContextDigest = ""
	state.SyncKey = ""
	state.SyncDigest = ""
	state.SyncFiles = nil
	if err := save(); err != nil {
		return nil, 0, err
	}
	return changes, len(items), nil
}

// applyWorkspaceArtifacts 把沙箱内的变更写回 qtcloud-work 工作区产物。
func (s *agentSupport) applyWorkspaceArtifacts(ctx context.Context, p *auth.Principal, agentID string, state *agentState, save func() error, workspace string) ([]WorkspaceChange, int, error) {
	changes, err := s.workspaceArtifactChanges(ctx, agentID, state, workspace)
	if err != nil {
		return nil, 0, err
	}
	if s.work == nil {
		return nil, 0, errWorkNotConfigured
	}
	items := make([]preparedWorkspaceChange, 0, len(changes))
	for _, change := range changes {
		if change.Action == "delete" {
			items = append(items, preparedWorkspaceChange{change: change})
			continue
		}
		content, err := s.pi.GetFile(ctx, agentID, change.Path)
		if err != nil {
			return nil, 0, err
		}
		if len(content) > maxResourceUploadBytes {
			return nil, 0, &workspaceRequestError{
				status:  http.StatusRequestEntityTooLarge,
				code:    "payload_too_large",
				message: "产物正文超过 16 MiB 上限: " + change.Path,
			}
		}
		items = append(items, preparedWorkspaceChange{change: change, content: []byte(content)})
	}
	for _, item := range items {
		change := item.change
		if change.Action == "delete" {
			if err := s.work.DeleteArtifact(ctx, workspace, change.Category, change.Resource); err != nil {
				return nil, 0, err
			}
			s.audit.Record(ctx, auth.AuditEntry{
				Actor:     p.Actor(),
				Action:    "artifact.delete",
				Tenant:    p.Tenant,
				Workspace: workspace,
				Category:  change.Category,
				Resource:  change.Resource,
				Status:    http.StatusNoContent,
			})
			continue
		}
		if _, err := s.work.PutArtifact(ctx, workspace, change.Category, change.Resource, item.content, ""); err != nil {
			return nil, 0, err
		}
		s.audit.Record(ctx, auth.AuditEntry{
			Actor:     p.Actor(),
			Action:    "artifact.put",
			Tenant:    p.Tenant,
			Workspace: workspace,
			Category:  change.Category,
			Resource:  change.Resource,
			Status:    http.StatusOK,
		})
	}
	state.ContextKey = ""
	state.ContextDigest = ""
	state.SyncKey = ""
	state.SyncDigest = ""
	state.SyncFiles = nil
	if err := save(); err != nil {
		return nil, 0, err
	}
	return changes, len(items), nil
}

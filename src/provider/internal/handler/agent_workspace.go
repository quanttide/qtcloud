package handler

// Agent 工作区与项目资源：发送消息前把项目资源写入沙箱，回合后列出差异供用户确认写回。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/pi"
	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workcontext"
)

// WorkspaceChange 是一个工作区文件相对项目资源的待确认变更。
type WorkspaceChange struct {
	Action   string `json:"action"`
	Category string `json:"category"`
	Resource string `json:"resource"`
	Path     string `json:"path"`
	Size     int    `json:"size,omitempty"`
}

func (h *AgentsHandler) syncWorkspace(ctx context.Context, agentID string, rec *agentRecord, project string, snapshot *workcontext.Snapshot) error {
	syncResources := snapshot.SyncResources()
	desired := make(map[string]string, len(syncResources))
	files := make([]string, 0, len(syncResources))
	for _, resource := range syncResources {
		path := workcontext.ResourceWorkspacePath(project, resource.Category, resource.Name)
		if !validWorkspacePath(path) {
			continue
		}
		desired[path] = resource.Content
		files = append(files, path)
	}
	sort.Strings(files)
	digest := snapshot.WorkspaceDigest()
	if rec.WorkspaceProject == project && rec.WorkspaceDigest == digest {
		return nil
	}
	if rec.WorkspaceProject == project {
		for _, old := range rec.WorkspaceFiles {
			if _, ok := desired[old]; ok {
				continue
			}
			if err := h.pi.DeleteFile(ctx, agentID, old); err != nil && !pi.IsNotFound(err) {
				return err
			}
		}
	}
	for _, path := range files {
		if err := h.pi.PutFile(ctx, agentID, path, desired[path]); err != nil {
			return err
		}
	}
	rec.WorkspaceProject = project
	rec.WorkspaceDigest = digest
	rec.WorkspaceFiles = files
	return h.saveAgentRecord(*rec)
}

func parseWorkspaceResourcePath(project, path string) (string, string, bool) {
	prefix := workcontext.WorkspaceRoot(project) + "/categories/"
	if !strings.HasPrefix(path, prefix) {
		return "", "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) != 3 || parts[1] != "resources" {
		return "", "", false
	}
	category, resource := parts[0], parts[2]
	if category == "" || category == "." || category == ".." || !validResourceName(resource) {
		return "", "", false
	}
	return category, resource, true
}

func (h *AgentsHandler) workspaceChanges(ctx context.Context, p *auth.Principal, rec *agentRecord, project string) ([]WorkspaceChange, error) {
	projectRec, err := loadProjectRecord(h.st, p.Tenant, project)
	if err != nil {
		return nil, err
	}
	enabled := make(map[string]bool, len(projectRec.Categories))
	for _, category := range projectRec.Categories {
		enabled[category] = true
	}
	files, err := h.pi.ListFiles(ctx, rec.ID, workcontext.WorkspaceRoot(project)+"/")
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
		content, err := h.pi.GetFile(ctx, rec.ID, path)
		if err != nil {
			return nil, err
		}
		key := fmt.Sprintf("%s/%s/%s/%s", p.Tenant, project, category, resource)
		existing, err := h.st.GetObject(key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				changes = append(changes, WorkspaceChange{Action: "create", Category: category, Resource: resource, Path: path, Size: len(content)})
				continue
			}
			return nil, err
		}
		if string(existing) != content {
			changes = append(changes, WorkspaceChange{Action: "update", Category: category, Resource: resource, Path: path, Size: len(content)})
		}
	}
	if rec.WorkspaceProject == project {
		for _, old := range rec.WorkspaceFiles {
			if present[old] {
				continue
			}
			category, resource, ok := parseWorkspaceResourcePath(project, old)
			if !ok || !enabled[category] {
				continue
			}
			key := fmt.Sprintf("%s/%s/%s/%s", p.Tenant, project, category, resource)
			if _, err := h.st.StatObject(key); err != nil {
				if errors.Is(err, store.ErrNotFound) {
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
	switch {
	case errors.As(err, &piErr):
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "qtcloud-pi 调用失败: "+err.Error())
	case errors.Is(err, store.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
	default:
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取工作区变更失败: "+err.Error())
	}
}

func (h *AgentsHandler) tenantWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	project, ok := resolveWorkspaceProject(r, "")
	if !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "project 不能为空")
		return
	}
	h.workspaceChangesFor(w, r, p, "", project)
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
	h.workspaceChangesFor(w, r, p, projectName, project)
}

func (h *AgentsHandler) workspaceChangesFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, pathProject, project string) {
	agentID := r.PathValue("agentId")
	rec, ok, status, code, msg := h.loadAgentRecord(p, pathProject, agentID)
	if !ok {
		writeError(w, r, status, code, msg)
		return
	}
	changes, err := h.workspaceChanges(r.Context(), p, rec, project)
	if err != nil {
		writeWorkspaceFailure(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project": project,
		"changes": changes,
	})
}

func (h *AgentsHandler) tenantWorkspaceApply(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	project, ok := readWorkspaceApplyProject(r, "")
	if !ok {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "project 不能为空")
		return
	}
	h.workspaceApplyFor(w, r, p, "", project)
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
	h.workspaceApplyFor(w, r, p, projectName, project)
}

type preparedWorkspaceChange struct {
	change  WorkspaceChange
	content []byte
}

func (h *AgentsHandler) workspaceApplyFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, pathProject, project string) {
	agentID := r.PathValue("agentId")
	rec, ok, status, code, msg := h.loadAgentRecord(p, pathProject, agentID)
	if !ok {
		writeError(w, r, status, code, msg)
		return
	}
	changes, err := h.workspaceChanges(r.Context(), p, rec, project)
	if err != nil {
		writeWorkspaceFailure(w, r, err)
		return
	}
	items := make([]preparedWorkspaceChange, 0, len(changes))
	for _, change := range changes {
		if change.Action == "delete" {
			items = append(items, preparedWorkspaceChange{change: change})
			continue
		}
		content, err := h.pi.GetFile(r.Context(), agentID, change.Path)
		if err != nil {
			writeWorkspaceFailure(w, r, err)
			return
		}
		if len(content) > maxResourceUploadBytes {
			writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "资源正文超过 16 MiB 上限: "+change.Path)
			return
		}
		items = append(items, preparedWorkspaceChange{change: change, content: []byte(content)})
	}
	for _, item := range items {
		change := item.change
		key := fmt.Sprintf("%s/%s/%s/%s", p.Tenant, project, change.Category, change.Resource)
		if change.Action == "delete" {
			if err := h.st.DeleteObject(key); err != nil {
				writeError(w, r, http.StatusInternalServerError, "internal_error", "删除资源失败: "+err.Error())
				return
			}
			h.audit.Record(r.Context(), auth.AuditEntry{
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
		if _, err := h.st.PutObjectIfMatch(key, item.content, ""); err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "写入资源失败: "+err.Error())
			return
		}
		h.audit.Record(r.Context(), auth.AuditEntry{
			Actor:    p.Actor(),
			Action:   "resource.put",
			Tenant:   p.Tenant,
			Project:  project,
			Category: change.Category,
			Resource: change.Resource,
			Status:   http.StatusOK,
		})
	}
	rec.ContextProject = ""
	rec.ContextDigest = ""
	rec.WorkspaceProject = ""
	rec.WorkspaceDigest = ""
	rec.WorkspaceFiles = nil
	if err := h.saveAgentRecord(*rec); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存 Agent 归属失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project": project,
		"applied": len(items),
		"changes": changes,
	})
}

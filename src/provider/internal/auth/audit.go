package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// Actor 是触发写操作的主体。
type Actor struct {
	Kind    string `json:"kind"` // "admin_token" | "user" | "agent"
	Sub     string `json:"sub,omitempty"`
	TokenID string `json:"tokenId,omitempty"`
}

// AuditEntry 是落桶审计对象（audit/<YYYY-MM-DD>/<ulid>.json）的结构。
type AuditEntry struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Actor     Actor  `json:"actor"`
	Action    string `json:"action"`
	Tenant    string `json:"tenant,omitempty"`
	Project   string `json:"project,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	Category  string `json:"category,omitempty"`
	Resource  string `json:"resource,omitempty"`
	Status    int    `json:"status"`
}

// AuditLogger 先打结构化 slog，再落 audit/<YYYY-MM-DD>/<ulid>.json；落桶失败不阻断业务。
type AuditLogger struct {
	st  storage.Storage
	now func() time.Time
}

// NewAuditLogger 构造审计记录器。
func NewAuditLogger(st storage.Storage) *AuditLogger {
	return &AuditLogger{
		st:  st,
		now: time.Now,
	}
}

// Record 记录一条审计事件。
func (a *AuditLogger) Record(ctx context.Context, entry AuditEntry) {
	if a == nil {
		return
	}
	now := a.now()
	if entry.ID == "" {
		entry.ID = NewULID(now)
	}
	if entry.Timestamp == "" {
		entry.Timestamp = now.Format(time.RFC3339)
	}

	slog.InfoContext(ctx, "audit",
		"id", entry.ID,
		"action", entry.Action,
		"actor_kind", entry.Actor.Kind,
		"actor_sub", entry.Actor.Sub,
		"actor_token_id", entry.Actor.TokenID,
		"tenant", entry.Tenant,
		"project", entry.Project,
		"workspace", entry.Workspace,
		"category", entry.Category,
		"resource", entry.Resource,
		"status", entry.Status,
	)

	if a.st == nil {
		return
	}
	raw, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		slog.ErrorContext(ctx, "audit marshal failed", "id", entry.ID, "err", err)
		return
	}
	key := fmt.Sprintf("audit/%s/%s.json", now.Format("2006-01-02"), entry.ID)
	if err := a.st.PutObject(key, raw); err != nil {
		slog.ErrorContext(ctx, "audit write failed", "key", key, "err", err)
	}
}

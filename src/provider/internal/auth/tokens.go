package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

// AgentTokenPrefix 是项目级 agent 凭据的固定前缀。
const AgentTokenPrefix = "qtpt_"

// TokenRecord 是落桶的项目级 agent 凭据记录（仅存哈希，不存明文）。
type TokenRecord struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	TokenHash string `json:"tokenHash"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

// TokenView 是列表接口返回的脱敏视图，不含明文与哈希。
type TokenView struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

// TokenCreateRequest 是 POST /projects/{project}/tokens 的可选请求体。
type TokenCreateRequest struct {
	Name      string `json:"name,omitempty"`
	ExpiresIn int64  `json:"expiresIn,omitempty"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

// TokenCreateResponse 是签发时一次性返回明文 token 的响应体。
type TokenCreateResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Token     string `json:"token"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

type tokenFile struct {
	Tokens []TokenRecord `json:"tokens"`
}

// Tokens 管理项目级 agent 凭据的签发、列举、吊销与校验。
type Tokens struct {
	st  store.Store
	now func() time.Time
}

// NewTokens 构造项目级 agent 凭据管理器。
func NewTokens(st store.Store) *Tokens {
	return &Tokens{st: st, now: time.Now}
}

// TokensKey 返回项目凭据落桶键：projects/<租户>/<项目>.tokens.json。
func TokensKey(tenant, project string) string {
	return fmt.Sprintf("projects/%s/%s.tokens.json", tenant, project)
}

// Generate 签发新的 qtpt_* 凭据并仅存哈希，返回含明文 token 的响应。
func (t *Tokens) Generate(tenant, project string, req TokenCreateRequest) (*TokenCreateResponse, error) {
	now := t.now()
	var expiresAt string
	if req.ExpiresAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.ExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("%w: expiresAt 须为 RFC3339 格式", ErrUnauthorized)
		}
		if !parsed.After(now) {
			return nil, fmt.Errorf("%w: expiresAt 必须晚于当前时间", ErrUnauthorized)
		}
		expiresAt = parsed.Format(time.RFC3339)
	} else if req.ExpiresIn > 0 {
		expiresAt = now.Add(time.Duration(req.ExpiresIn) * time.Second).Format(time.RFC3339)
	}

	rawToken, err := randomAgentToken()
	if err != nil {
		return nil, err
	}
	id := NewULID(now)
	rec := TokenRecord{
		ID:        id,
		Name:      strings.TrimSpace(req.Name),
		TokenHash: hashToken(rawToken),
		CreatedAt: now.Format(time.RFC3339),
		ExpiresAt: expiresAt,
	}

	tf, err := t.loadFile(tenant, project)
	if err != nil {
		return nil, err
	}
	tf.Tokens = append(tf.Tokens, rec)
	if err := t.saveFile(tenant, project, tf); err != nil {
		return nil, err
	}

	return &TokenCreateResponse{
		ID:        rec.ID,
		Name:      rec.Name,
		Token:     rawToken,
		CreatedAt: rec.CreatedAt,
		ExpiresAt: rec.ExpiresAt,
	}, nil
}

// List 返回项目下全部 agent 凭据的脱敏列表。
func (t *Tokens) List(tenant, project string) ([]TokenView, error) {
	tf, err := t.loadFile(tenant, project)
	if err != nil {
		return nil, err
	}
	views := make([]TokenView, 0, len(tf.Tokens))
	for _, rec := range tf.Tokens {
		views = append(views, TokenView{
			ID:        rec.ID,
			Name:      rec.Name,
			CreatedAt: rec.CreatedAt,
			ExpiresAt: rec.ExpiresAt,
		})
	}
	return views, nil
}

// Revoke 吊销指定 tokenID；不存在时幂等返回 nil。
func (t *Tokens) Revoke(tenant, project, tokenID string) error {
	tf, err := t.loadFile(tenant, project)
	if err != nil {
		return err
	}
	filtered := make([]TokenRecord, 0, len(tf.Tokens))
	removed := false
	for _, rec := range tf.Tokens {
		if rec.ID == tokenID {
			removed = true
			continue
		}
		filtered = append(filtered, rec)
	}
	if !removed {
		return nil
	}
	tf.Tokens = filtered
	return t.saveFile(tenant, project, tf)
}

// Verify 校验 qtpt_* 凭据，返回绑定的租户、项目与 tokenID。
func (t *Tokens) Verify(rawToken string) (tenant, project, tokenID string, err error) {
	if !strings.HasPrefix(rawToken, AgentTokenPrefix) {
		return "", "", "", ErrUnauthorized
	}
	wantHash := hashToken(rawToken)
	listing, err := t.st.ListObjects("projects/", "")
	if err != nil {
		return "", "", "", err
	}
	now := t.now()
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".tokens.json") {
			continue
		}
		rel := strings.TrimPrefix(obj.Key, "projects/")
		rel = strings.TrimSuffix(rel, ".tokens.json")
		parts := strings.Split(rel, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		raw, err := t.st.GetObject(obj.Key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return "", "", "", err
		}
		var tf tokenFile
		if err := json.Unmarshal(raw, &tf); err != nil {
			continue
		}
		for _, rec := range tf.Tokens {
			if subtle.ConstantTimeCompare([]byte(rec.TokenHash), []byte(wantHash)) == 1 {
				if rec.ExpiresAt != "" {
					if exp, parseErr := time.Parse(time.RFC3339, rec.ExpiresAt); parseErr == nil && !now.Before(exp) {
						return "", "", "", ErrTokenExpired
					}
				}
				return parts[0], parts[1], rec.ID, nil
			}
		}
	}
	return "", "", "", ErrUnauthorized
}

func (t *Tokens) loadFile(tenant, project string) (*tokenFile, error) {
	raw, err := t.st.GetObject(TokensKey(tenant, project))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return &tokenFile{Tokens: []TokenRecord{}}, nil
		}
		return nil, err
	}
	var tf tokenFile
	if err := json.Unmarshal(raw, &tf); err != nil {
		return nil, fmt.Errorf("auth: parse tokens: %w", err)
	}
	if tf.Tokens == nil {
		tf.Tokens = []TokenRecord{}
	}
	return &tf, nil
}

func (t *Tokens) saveFile(tenant, project string, tf *tokenFile) error {
	raw, err := json.MarshalIndent(tf, "", "  ")
	if err != nil {
		return err
	}
	return t.st.PutObject(TokensKey(tenant, project), raw)
}

func randomAgentToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return AgentTokenPrefix + base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

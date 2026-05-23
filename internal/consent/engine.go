package consent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/graphdb"
)

// ConsentSet maps a role or specific user identifier (e.g. "family",
// "employer", "user:alice123") to per-field permissions.
type ConsentSet map[string]map[string]bool

type Engine struct {
	graph graphdb.Store
	audit audit.Logger
}

func NewEngine(graph graphdb.Store, auditLog audit.Logger) *Engine {
	return &Engine{graph: graph, audit: auditLog}
}

func (e *Engine) Set(ctx context.Context, owner string, set ConsentSet) error {
	b, err := json.Marshal(set)
	if err != nil {
		return fmt.Errorf("marshal consents: %w", err)
	}
	if err := e.graph.SetConsents(ctx, owner, string(b)); err != nil {
		return err
	}
	e.audit.Log(audit.Event{
		Actor:    owner,
		Action:   "consent.set",
		Resource: "user:" + owner,
		Result:   "ok",
		Detail:   map[string]any{"consents": set},
	})
	return nil
}

func (e *Engine) Get(ctx context.Context, owner string) (ConsentSet, error) {
	raw, err := e.graph.GetConsents(ctx, owner)
	if err != nil {
		return nil, err
	}
	if raw == "" {
		return ConsentSet{}, nil
	}
	var set ConsentSet
	if err := json.Unmarshal([]byte(raw), &set); err != nil {
		return nil, fmt.Errorf("unmarshal consents: %w", err)
	}
	return set, nil
}

// AllowedFields returns the subset of requested fields that the requester is
// permitted to read on owner's profile. The owner always has full access to
// their own data.
func (e *Engine) AllowedFields(ctx context.Context, owner, requester string, requesterRoles []string, requested []string) ([]string, error) {
	if owner == requester {
		return requested, nil
	}
	set, err := e.Get(ctx, owner)
	if err != nil {
		return nil, err
	}

	keys := append([]string{"user:" + requester}, requesterRoles...)
	allowed := make([]string, 0, len(requested))
	for _, f := range requested {
		field := normalizeField(f)
		for _, k := range keys {
			perms, ok := set[k]
			if !ok {
				continue
			}
			if perms[field] {
				allowed = append(allowed, f)
				break
			}
		}
	}
	return allowed, nil
}

func normalizeField(f string) string {
	return "view_" + f
}

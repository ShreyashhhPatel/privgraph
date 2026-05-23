package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
	"github.com/shreyvp/privgraph/internal/graphdb"
	"github.com/shreyvp/privgraph/internal/models"
	"github.com/shreyvp/privgraph/internal/vectordb"
)

func CreateUser(d Deps) http.HandlerFunc {
	type req struct {
		UserID    string            `json:"user_id"`
		Profile   *models.Profile   `json:"profile"`
		Health    *models.Health    `json:"health"`
		Portfolio *models.Portfolio `json:"portfolio"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if in.UserID == "" {
			in.UserID = uuid.NewString()
		}

		payload := map[string]any{}
		profession := ""
		if in.Profile != nil {
			payload["profile"] = in.Profile
			profession = in.Profile.Profession
		}
		if in.Health != nil {
			payload["health"] = in.Health
		}
		if in.Portfolio != nil {
			payload["portfolio"] = in.Portfolio
		}

		vec, err := d.Embedder.Embed(payload)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "embed: "+err.Error())
			return
		}

		metadata := map[string]any{"user_id": in.UserID}
		if profession != "" {
			metadata["profession"] = profession
		}
		if in.Profile != nil && in.Profile.Location != "" {
			metadata["location"] = in.Profile.Location
		}

		if err := d.Vec.Upsert(r.Context(), vectordb.Point{
			ID:       in.UserID,
			Vector:   vec,
			Metadata: metadata,
		}); err != nil {
			writeErr(w, http.StatusInternalServerError, "vector upsert: "+err.Error())
			return
		}

		attrs := map[string]string{}
		if in.Profile != nil && in.Profile.Location != "" {
			attrs["location"] = in.Profile.Location
		}
		if err := d.Graph.UpsertUser(r.Context(), graphdb.UserNode{
			UserID:     in.UserID,
			Profession: profession,
			Attributes: attrs,
		}); err != nil {
			writeErr(w, http.StatusInternalServerError, "graph upsert: "+err.Error())
			return
		}

		// Sensitive fields (health, portfolio) are encrypted before any non-vector
		// storage. Since we currently keep them only in-memory for the create
		// response, we re-encrypt to demonstrate the storage pattern.
		stored := map[string]any{"profile": in.Profile}
		if in.Health != nil {
			ct, err := encryptJSON(d, in.Health)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "encrypt health: "+err.Error())
				return
			}
			stored["health_enc"] = ct
		}
		if in.Portfolio != nil {
			ct, err := encryptJSON(d, in.Portfolio)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "encrypt portfolio: "+err.Error())
				return
			}
			stored["portfolio_enc"] = ct
		}

		actor := actorID(r)
		d.Audit.Log(audit.Event{
			Actor:    actor,
			Action:   "user.create",
			Resource: "user:" + in.UserID,
			Result:   "ok",
		})

		writeJSON(w, http.StatusCreated, map[string]any{
			"user_id": in.UserID,
			"stored":  stored,
		})
	}
}

func GetUser(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := chi.URLParam(r, "id")
		claims, _ := auth.FromContext(r.Context())
		requested := parseFieldsParam(r.URL.Query().Get("fields"))
		if len(requested) == 0 {
			requested = []string{"profile", "health", "portfolio"}
		}

		allowed, err := d.Consent.AllowedFields(r.Context(), ownerID, claims.UserID, claims.Roles, requested)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "consent: "+err.Error())
			return
		}

		if len(allowed) == 0 {
			d.Audit.Log(audit.Event{
				Actor:    claims.UserID,
				Action:   "user.read",
				Resource: "user:" + ownerID,
				Result:   "denied",
			})
			writeErr(w, http.StatusForbidden, "no fields permitted")
			return
		}

		node, err := d.Graph.GetUser(r.Context(), ownerID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "graph: "+err.Error())
			return
		}
		if node == nil {
			writeErr(w, http.StatusNotFound, "user not found")
			return
		}

		out := map[string]any{"user_id": ownerID, "allowed_fields": allowed}
		for _, f := range allowed {
			switch f {
			case "profile":
				out["profile"] = map[string]any{
					"profession": node.Profession,
					"location":   node.Attributes["location"],
				}
			case "health":
				// Health is encrypted at rest; in a real impl the encrypted blob
				// would live in a sensitive-store and be fetched + decrypted here.
				out["health"] = map[string]any{"note": "encrypted-blob-not-fetched-in-mvp"}
			case "portfolio":
				out["portfolio"] = map[string]any{"note": "encrypted-blob-not-fetched-in-mvp"}
			}
		}

		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "user.read",
			Resource: "user:" + ownerID,
			Result:   "ok",
			Detail:   map[string]any{"fields": allowed},
		})

		writeJSON(w, http.StatusOK, out)
	}
}

func DeleteUser(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := chi.URLParam(r, "id")
		claims, _ := auth.FromContext(r.Context())
		if claims.UserID != ownerID {
			writeErr(w, http.StatusForbidden, "can only delete self")
			return
		}
		if err := d.Vec.Delete(r.Context(), ownerID); err != nil {
			writeErr(w, http.StatusInternalServerError, "vector delete: "+err.Error())
			return
		}
		if err := d.Graph.DeleteUser(r.Context(), ownerID); err != nil {
			writeErr(w, http.StatusInternalServerError, "graph delete: "+err.Error())
			return
		}
		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "user.delete",
			Resource: "user:" + ownerID,
			Result:   "ok",
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

func encryptJSON(d Deps, v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return d.Encryptor.Encrypt(b)
}

func parseFieldsParam(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	cur := ""
	for _, ch := range s {
		if ch == ',' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(ch)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func actorID(r *http.Request) string {
	if c, ok := auth.FromContext(r.Context()); ok {
		return c.UserID
	}
	return "anonymous"
}

package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
	"github.com/shreyvp/privgraph/internal/vectordb"
)

func VectorSearch(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		queryID := chi.URLParam(r, "id")
		claims, _ := auth.FromContext(r.Context())

		profession := r.URL.Query().Get("profession")
		k, _ := strconv.Atoi(r.URL.Query().Get("k"))
		if k <= 0 {
			k = 5
		}

		vec, err := d.Embedder.Embed(map[string]any{"profile": map[string]any{"profession": profession}})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "embed: "+err.Error())
			return
		}

		filter := map[string]any{}
		if profession != "" {
			filter["profession"] = profession
		}

		results, err := d.Vec.Search(r.Context(), vec, k, filter)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "search: "+err.Error())
			return
		}

		// Filter results so only users who have granted profile visibility to
		// the requester appear (privacy-preserving search).
		visible := make([]vectordb.SearchResult, 0, len(results))
		for _, res := range results {
			ownerID, _ := res.Metadata["user_id"].(string)
			if ownerID == "" || ownerID == claims.UserID {
				visible = append(visible, res)
				continue
			}
			allowed, _ := d.Consent.AllowedFields(r.Context(), ownerID, claims.UserID, claims.Roles, []string{"profile"})
			if len(allowed) > 0 {
				visible = append(visible, res)
			}
		}

		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "vector.search",
			Resource: "user:" + queryID,
			Result:   "ok",
			Detail:   map[string]any{"k": k, "returned": len(visible), "filter": filter},
		})

		writeJSON(w, http.StatusOK, map[string]any{
			"query_id": queryID,
			"results":  visible,
		})
	}
}

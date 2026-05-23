package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
	"github.com/shreyvp/privgraph/internal/consent"
)

// Share is a convenience endpoint: the owner declares "user X may see fields
// [profile, health]" — this is just a write to the consents map under the
// key "user:X". It exists so the share flow shown in the architecture
// sequence diagram has a direct API.
func Share(d Deps) http.HandlerFunc {
	type req struct {
		Target string   `json:"target"`
		Fields []string `json:"fields"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.FromContext(r.Context())
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if in.Target == "" || len(in.Fields) == 0 {
			writeErr(w, http.StatusBadRequest, "target and fields required")
			return
		}

		set, err := d.Consent.Get(r.Context(), claims.UserID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "consent get: "+err.Error())
			return
		}
		key := "user:" + in.Target
		perms := set[key]
		if perms == nil {
			perms = map[string]bool{}
		}
		for _, f := range in.Fields {
			perms["view_"+f] = true
		}
		if set == nil {
			set = consent.ConsentSet{}
		}
		set[key] = perms

		if err := d.Consent.Set(r.Context(), claims.UserID, set); err != nil {
			writeErr(w, http.StatusInternalServerError, "consent set: "+err.Error())
			return
		}

		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "share.grant",
			Resource: "user:" + in.Target,
			Result:   "ok",
			Detail:   map[string]any{"fields": in.Fields},
		})

		writeJSON(w, http.StatusOK, map[string]any{
			"owner":  claims.UserID,
			"target": in.Target,
			"fields": in.Fields,
		})
	}
}

package handlers

import (
	"encoding/json"
	"net/http"
)

// IssueDevToken is a development-only helper: it mints a JWT for any user ID
// the caller asks for. In production this is replaced by an OAuth2/OIDC flow
// (Keycloak / ORY Hydra) — the API only validates tokens it did not issue.
func IssueDevToken(d Deps) http.HandlerFunc {
	type req struct {
		UserID string   `json:"user_id"`
		Roles  []string `json:"roles"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if in.UserID == "" {
			writeErr(w, http.StatusBadRequest, "user_id required")
			return
		}
		tok, err := d.Tokens.Issue(in.UserID, in.Roles)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "issue: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": tok, "user_id": in.UserID, "roles": in.Roles})
	}
}

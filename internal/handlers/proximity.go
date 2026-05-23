package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
)

// SetProximityOptIn lets a user declare they are discoverable to a given set
// of attribute filters (e.g. {"profession":"Finance", "max_meters":50}).
//
// Actual proximity matching is client-side and peer-to-peer over BLE — the
// server holds only the opt-in preferences and (in a real impl) the public
// keys / ABE attribute keys clients need to validate beacons locally.
func SetProximityOptIn(d Deps) http.HandlerFunc {
	type req struct {
		Discoverable bool              `json:"discoverable"`
		Filters      map[string]string `json:"filters"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.FromContext(r.Context())
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "proximity.optin",
			Resource: "user:" + claims.UserID,
			Result:   "ok",
			Detail:   map[string]any{"discoverable": in.Discoverable, "filters": in.Filters},
		})
		writeJSON(w, http.StatusOK, map[string]any{
			"user_id":      claims.UserID,
			"discoverable": in.Discoverable,
			"filters":      in.Filters,
			"note":         "BLE/UWB beacon matching happens on-device; this endpoint only records opt-in policy",
		})
	}
}

package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shreyvp/privgraph/internal/auth"
	"github.com/shreyvp/privgraph/internal/consent"
)

func UpdateConsents(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := chi.URLParam(r, "id")
		claims, _ := auth.FromContext(r.Context())
		if claims.UserID != ownerID {
			writeErr(w, http.StatusForbidden, "can only update own consents")
			return
		}
		var set consent.ConsentSet
		if err := json.NewDecoder(r.Body).Decode(&set); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if err := d.Consent.Set(r.Context(), ownerID, set); err != nil {
			writeErr(w, http.StatusInternalServerError, "consent set: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"user_id": ownerID, "consents": set})
	}
}

func GetConsents(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := chi.URLParam(r, "id")
		claims, _ := auth.FromContext(r.Context())
		if claims.UserID != ownerID {
			writeErr(w, http.StatusForbidden, "can only view own consents")
			return
		}
		set, err := d.Consent.Get(r.Context(), ownerID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "consent get: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"user_id": ownerID, "consents": set})
	}
}

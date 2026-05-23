package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
)

func AddFriend(d Deps) http.HandlerFunc {
	type req struct {
		TargetID string `json:"target_id"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := chi.URLParam(r, "id")
		claims, _ := auth.FromContext(r.Context())
		if claims.UserID != ownerID {
			writeErr(w, http.StatusForbidden, "can only modify own friends")
			return
		}
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if in.TargetID == "" {
			writeErr(w, http.StatusBadRequest, "target_id required")
			return
		}
		if err := d.Graph.AddFriend(r.Context(), ownerID, in.TargetID); err != nil {
			writeErr(w, http.StatusInternalServerError, "add friend: "+err.Error())
			return
		}
		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "friend.add",
			Resource: "user:" + in.TargetID,
			Result:   "ok",
		})
		writeJSON(w, http.StatusCreated, map[string]any{"user_id": ownerID, "target_id": in.TargetID})
	}
}

func ListFriends(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := chi.URLParam(r, "id")
		ids, err := d.Graph.Friends(r.Context(), ownerID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list friends: "+err.Error())
			return
		}
		if ids == nil {
			ids = []string{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"user_id": ownerID, "friends": ids})
	}
}

func RemoveFriend(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := chi.URLParam(r, "id")
		targetID := chi.URLParam(r, "targetID")
		claims, _ := auth.FromContext(r.Context())
		if claims.UserID != ownerID {
			writeErr(w, http.StatusForbidden, "can only modify own friends")
			return
		}
		if err := d.Graph.RemoveFriend(r.Context(), ownerID, targetID); err != nil {
			writeErr(w, http.StatusInternalServerError, "remove friend: "+err.Error())
			return
		}
		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "friend.remove",
			Resource: "user:" + targetID,
			Result:   "ok",
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

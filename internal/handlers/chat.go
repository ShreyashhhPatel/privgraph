package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
)

// CreateChat is a stub that returns a room ID and the public keys the
// initiator needs to perform an MLS / Signal Double Ratchet group handshake.
//
// In production this endpoint relays ciphertext only; the server never holds
// plaintext or group keys. See ARCHITECTURE.md "Secure Communication".
func CreateChat(d Deps) http.HandlerFunc {
	type req struct {
		Participants []string `json:"participants"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.FromContext(r.Context())
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if len(in.Participants) < 1 {
			writeErr(w, http.StatusBadRequest, "at least one participant required")
			return
		}
		roomID := uuid.NewString()
		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "chat.create",
			Resource: "room:" + roomID,
			Result:   "ok",
			Detail:   map[string]any{"participants": in.Participants},
		})
		writeJSON(w, http.StatusCreated, map[string]any{
			"room_id":      roomID,
			"participants": append([]string{claims.UserID}, in.Participants...),
			"protocol":     "mls-stub",
			"note":         "MLS / Double Ratchet handshake to be performed by clients; server relays ciphertext only",
		})
	}
}

// RelayMessage is a stub showing that the server only carries opaque
// ciphertext between clients. No decryption happens server-side.
func RelayMessage(d Deps) http.HandlerFunc {
	type req struct {
		RoomID     string `json:"room_id"`
		Ciphertext string `json:"ciphertext"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.FromContext(r.Context())
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if in.RoomID == "" || in.Ciphertext == "" {
			writeErr(w, http.StatusBadRequest, "room_id and ciphertext required")
			return
		}
		d.Audit.Log(audit.Event{
			Actor:    claims.UserID,
			Action:   "chat.relay",
			Resource: "room:" + in.RoomID,
			Result:   "ok",
			Detail:   map[string]any{"ciphertext_bytes": len(in.Ciphertext)},
		})
		writeJSON(w, http.StatusAccepted, map[string]any{"queued": true})
	}
}

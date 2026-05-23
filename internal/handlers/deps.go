package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
	"github.com/shreyvp/privgraph/internal/consent"
	"github.com/shreyvp/privgraph/internal/crypto"
	"github.com/shreyvp/privgraph/internal/embedding"
	"github.com/shreyvp/privgraph/internal/graphdb"
	"github.com/shreyvp/privgraph/internal/vectordb"
)

type Deps struct {
	Vec       vectordb.Store
	Graph     graphdb.Store
	Consent   *consent.Engine
	Encryptor *crypto.FieldEncryptor
	Embedder  embedding.Service
	Audit     audit.Logger
	Tokens    *auth.JWTService
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

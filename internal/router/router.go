package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/shreyvp/privgraph/internal/auth"
	"github.com/shreyvp/privgraph/internal/handlers"
)

func New(d handlers.Deps, tokens *auth.JWTService) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(20 * time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Dev-only token issuer. Remove or guard behind an internal-only flag in prod.
	r.Post("/auth/dev-token", handlers.IssueDevToken(d))

	// Authenticated routes.
	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(tokens))

		r.Post("/users", handlers.CreateUser(d))
		r.Get("/users/{id}", handlers.GetUser(d))
		r.Delete("/users/{id}", handlers.DeleteUser(d))

		r.Put("/users/{id}/consents", handlers.UpdateConsents(d))
		r.Get("/users/{id}/consents", handlers.GetConsents(d))

		r.Post("/users/{id}/friends", handlers.AddFriend(d))
		r.Get("/users/{id}/friends", handlers.ListFriends(d))
		r.Delete("/users/{id}/friends/{targetID}", handlers.RemoveFriend(d))

		r.Post("/share", handlers.Share(d))

		r.Get("/users/{id}/vector-search", handlers.VectorSearch(d))

		r.Post("/chats", handlers.CreateChat(d))
		r.Post("/chats/relay", handlers.RelayMessage(d))

		r.Put("/proximity/optin", handlers.SetProximityOptIn(d))
	})

	return r
}

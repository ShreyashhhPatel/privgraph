package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/shreyvp/privgraph/internal/audit"
	"github.com/shreyvp/privgraph/internal/auth"
	"github.com/shreyvp/privgraph/internal/config"
	"github.com/shreyvp/privgraph/internal/consent"
	"github.com/shreyvp/privgraph/internal/crypto"
	"github.com/shreyvp/privgraph/internal/embedding"
	"github.com/shreyvp/privgraph/internal/graphdb"
	"github.com/shreyvp/privgraph/internal/handlers"
	"github.com/shreyvp/privgraph/internal/router"
	"github.com/shreyvp/privgraph/internal/vectordb"
)

func main() {
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	encryptor, err := crypto.NewFieldEncryptor(cfg.FieldEncKey)
	if err != nil {
		logger.Error("field encryptor init failed", "err", err)
		os.Exit(1)
	}

	auditLog, err := audit.NewFileLogger(cfg.AuditLogPath)
	if err != nil {
		logger.Error("audit log init failed", "err", err)
		os.Exit(1)
	}
	defer auditLog.Close()

	vec, err := vectordb.NewQdrant(cfg.QdrantURL, cfg.QdrantCollection, cfg.QdrantVectorSize)
	if err != nil {
		logger.Error("vector db init failed", "err", err)
		os.Exit(1)
	}
	if err := vec.EnsureCollection(ctx); err != nil {
		logger.Warn("vector collection ensure failed (will retry on use)", "err", err)
	}

	graph, err := graphdb.NewNeo4j(ctx, cfg.Neo4jURI, cfg.Neo4jUser, cfg.Neo4jPassword)
	if err != nil {
		logger.Error("graph db init failed", "err", err)
		os.Exit(1)
	}
	defer graph.Close(ctx)
	if err := graph.EnsureSchema(ctx); err != nil {
		logger.Warn("graph schema ensure failed", "err", err)
	}

	embedSvc := embedding.NewDeterministicStub(cfg.QdrantVectorSize)
	consentEngine := consent.NewEngine(graph, auditLog)
	tokenSvc := auth.NewJWTService(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL)

	deps := handlers.Deps{
		Vec:       vec,
		Graph:     graph,
		Consent:   consentEngine,
		Encryptor: encryptor,
		Embedder:  embedSvc,
		Audit:     auditLog,
		Tokens:    tokenSvc,
	}

	r := router.New(deps, tokenSvc)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("server starting", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}
}

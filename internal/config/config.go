package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr string

	JWTSecret string
	JWTIssuer string
	JWTTTL    time.Duration

	FieldEncKey []byte

	QdrantURL        string
	QdrantCollection string
	QdrantVectorSize int

	Neo4jURI      string
	Neo4jUser     string
	Neo4jPassword string

	AuditLogPath string
}

func Load() (*Config, error) {
	c := &Config{
		HTTPAddr:         getEnv("HTTP_ADDR", ":8080"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		JWTIssuer:        getEnv("JWT_ISSUER", "privgraph"),
		QdrantURL:        getEnv("QDRANT_URL", "http://localhost:6333"),
		QdrantCollection: getEnv("QDRANT_COLLECTION", "user_profiles"),
		Neo4jURI:         getEnv("NEO4J_URI", "bolt://localhost:7687"),
		Neo4jUser:        getEnv("NEO4J_USER", "neo4j"),
		Neo4jPassword:    os.Getenv("NEO4J_PASSWORD"),
		AuditLogPath:     getEnv("AUDIT_LOG_PATH", "./audit.log"),
	}

	if c.JWTSecret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	if len(c.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 chars")
	}
	if c.Neo4jPassword == "" {
		return nil, errors.New("NEO4J_PASSWORD is required")
	}

	ttl, err := time.ParseDuration(getEnv("JWT_TTL", "24h"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_TTL: %w", err)
	}
	c.JWTTTL = ttl

	keyHex := os.Getenv("FIELD_ENC_KEY_HEX")
	if keyHex == "" {
		return nil, errors.New("FIELD_ENC_KEY_HEX is required (32 bytes hex for AES-256)")
	}
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("FIELD_ENC_KEY_HEX is not valid hex: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("FIELD_ENC_KEY_HEX must decode to 32 bytes, got %d", len(key))
	}
	c.FieldEncKey = key

	vsz, err := strconv.Atoi(getEnv("QDRANT_VECTOR_SIZE", "128"))
	if err != nil || vsz <= 0 {
		return nil, fmt.Errorf("invalid QDRANT_VECTOR_SIZE: %v", err)
	}
	c.QdrantVectorSize = vsz

	return c, nil
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

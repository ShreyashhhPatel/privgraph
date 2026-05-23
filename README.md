# PrivGraph

A privacy-preserving Go backend for managing sensitive personal data (profile, health, portfolio) as **vector embeddings + metadata**, plus a **social graph** of consented relationships. Built around a Chi router with Qdrant for vector search, Neo4j for relationships, AES-256-GCM field-level encryption, dynamic consent, and audit logging.

> Status: working MVP scaffold. Core flows (create user → store embedding → friend graph → consent-checked read → vector search) run end-to-end via `docker compose up`. Cryptographic proximity (BLE) and E2EE group messaging are stubbed at the API surface — the protocols belong on the client and are out of scope for this server.

## Architecture at a glance

```
┌───────────────┐        ┌──────────────────────────────────┐
│ Client (app)  │────────▶  API (Go + Chi)                  │
│  • holds keys │  HTTPS │   ├── Auth middleware (JWT/OIDC) │
│  • E2EE chat  │        │   ├── Consent middleware (OPA-  │
│  • BLE beacon │        │   │   compatible engine, inline) │
└───────────────┘        │   ├── Audit log (append-only)    │
                         │   └── Handlers                   │
                         └────┬──────────────┬──────────────┘
                              │              │
                  ┌───────────▼──┐   ┌───────▼────────┐
                  │ Qdrant       │   │ Neo4j          │
                  │ embeddings + │   │ users +        │
                  │ metadata     │   │ FRIEND_OF      │
                  │              │   │ + consents     │
                  └──────────────┘   └────────────────┘
```

Full diagrams: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Quickstart

```bash
# 1. Bring up Qdrant + Neo4j + the API
docker compose up -d --build

# 2. Wait ~20s for Neo4j to finish starting, then seed
./scripts/seed.sh
```

The seed script creates Alice and Bob, has Alice grant Bob read access to her profile + health, and runs a vector search filtered by `profession=Finance`. Requires `jq`.

### Local (no Docker)

```bash
cp .env.example .env
# edit NEO4J_PASSWORD, JWT_SECRET, FIELD_ENC_KEY_HEX as needed

# bring up only the databases via compose
docker compose up -d qdrant neo4j

make tidy
make run
```

## API

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| `GET`  | `/healthz` | — | Liveness |
| `POST` | `/auth/dev-token` | — | Dev-only JWT issuer (replace with Keycloak/ORY in prod) |
| `POST` | `/users` | bearer | Create user; embeds payload, stores vector + graph node, encrypts sensitive fields |
| `GET`  | `/users/{id}?fields=profile,health,portfolio` | bearer | Read user; consent-checked, returns only allowed fields |
| `DELETE` | `/users/{id}` | bearer (self) | Delete user (right to erasure) |
| `PUT`  | `/users/{id}/consents` | bearer (self) | Replace consent set |
| `GET`  | `/users/{id}/consents` | bearer (self) | Read own consent set |
| `POST` | `/users/{id}/friends` | bearer (self) | Add `FRIEND_OF` edge (bidirectional) |
| `GET`  | `/users/{id}/friends` | bearer | List friends |
| `DELETE` | `/users/{id}/friends/{targetID}` | bearer (self) | Remove edge |
| `POST` | `/share` | bearer | Convenience: grant a specific user view on listed fields |
| `GET`  | `/users/{id}/vector-search?profession=X&k=5` | bearer | Vector search, filtered by metadata + consent |
| `POST` | `/chats` | bearer | Stub: returns room ID; real MLS handshake is client-side |
| `POST` | `/chats/relay` | bearer | Stub: server only carries ciphertext |
| `PUT`  | `/proximity/optin` | bearer | Records opt-in policy; matching is on-device |

Full spec: [api/openapi.yaml](api/openapi.yaml).

## What's privacy-preserving about it

| Concern | Mechanism |
|---|---|
| Health/portfolio at rest | AES-256-GCM field encryption with key from env/Vault (`internal/crypto`) |
| Inter-service transport | TLS (terminate at ingress in prod) |
| Auth | OAuth2/OIDC compatible JWT (HS256 for dev, swap to RS256 + JWKS for Keycloak/ORY) |
| Per-field access | Dynamic consent set keyed by role or specific user (`internal/consent`) |
| Vector search leakage | Search results filtered post-hoc by consent before returning |
| Audit | Append-only JSON-lines audit log for every sensitive action |
| Group chat content | E2EE on client (MLS/Signal); server stores ciphertext only |
| Proximity | BLE/UWB matching is peer-to-peer with private-proximity-testing; server stores opt-in only |

Compliance mapping: [docs/COMPLIANCE.md](docs/COMPLIANCE.md).

## Layout

```
cmd/api/                 entrypoint
internal/
  config/                env loading + validation
  auth/                  JWT issuance + Chi middleware
  audit/                 append-only JSON-lines log
  crypto/                AES-256-GCM field encryptor (+ tests)
  embedding/             deterministic stub embedder (+ tests)
  vectordb/              Qdrant REST client behind a Store interface
  graphdb/               Neo4j driver behind a Store interface
  consent/               consent set evaluation
  models/                user/profile types
  handlers/              HTTP handlers
  router/                Chi route wiring
api/openapi.yaml         OpenAPI 3.0 spec
docs/                    architecture, roadmap, compliance, threat model
scripts/seed.sh          end-to-end smoke test
deploy/                  k8s manifests (skeleton)
```

## What's stubbed and why

- **Embedding model.** `internal/embedding` produces a deterministic pseudo-vector from a JSON payload. Swap in OpenAI / Sentence-Transformers / a local ONNX model behind the same `Service` interface.
- **OAuth2 / OIDC.** Replaced by a dev JWT issuer at `/auth/dev-token`. In production, point `auth.Middleware` at Keycloak / ORY JWKS and remove the dev endpoint.
- **OPA.** Consent is enforced inline in Go via `internal/consent`. The data model is identical to the Rego example in `docs/ARCHITECTURE.md`, so an OPA sidecar can replace the engine without touching handlers.
- **MLS / Signal.** `POST /chats` returns a room ID; the client-side group handshake and ratchet are not implemented here (they belong on devices).
- **BLE / UWB proximity.** `PUT /proximity/optin` records the opt-in policy only. Actual beacon exchange and PSI matching live on the device.
- **Vault / KMS.** Field encryption key is loaded from env. In prod, source it from Vault or AWS KMS.

## Build, test, run

```bash
make tidy     # download deps
make build    # binary -> bin/privgraph
make test     # unit tests (crypto, embedding)
make lint     # go vet
make up       # docker compose up
make down     # docker compose down -v
make seed     # ./scripts/seed.sh
```

## Roadmap

See [docs/ROADMAP.md](docs/ROADMAP.md) for the 6-month plan with milestones.

## License

MIT. See [LICENSE](LICENSE).

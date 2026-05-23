# Roadmap

A 6-month implementation plan toward a production-ready deployment. The MVP in this repo covers most of months 1–3 at a scaffold level.

## Month 1 — Skeleton
- [x] Go module, Chi router, env config, structured logging
- [x] JWT auth middleware (HS256 for dev)
- [x] Health endpoint, dev token issuer
- [x] CI: `go vet`, `go test`, build matrix

## Month 2 — Data plane
- [x] Qdrant client behind `vectordb.Store` interface
- [x] Neo4j client behind `graphdb.Store` interface
- [x] Embedding pipeline (stub now; plug in real model)
- [x] User CRUD with field-level AES-256-GCM
- [ ] Add a real embedder service (OpenAI or local ONNX) behind the same interface
- [ ] Migrations for Neo4j constraints, Qdrant collection bootstrapping in CI

## Month 3 — Consent & access control
- [x] Consent set stored on user node
- [x] Per-field, per-role / per-user consent resolution
- [x] Consent-filtered vector search
- [x] Audit log for every sensitive action
- [ ] Replace inline engine with OPA sidecar; load policies from a versioned bundle
- [ ] Add ABAC attributes (jurisdiction, data-classification) to OPA input

## Month 4 — Comms & proximity
- [ ] MLS group sessions: server-side ciphertext relay + delivery receipts
- [ ] Device key registration and rotation endpoints
- [ ] Proximity service: ABE key distribution for opt-in attribute filters
- [ ] Reference client (Go / mobile) that drives the P2P proximity protocol

## Month 5 — Hardening
- [ ] Swap dev JWT for Keycloak / ORY (RS256, JWKS, refresh tokens, MFA, WebAuthn)
- [ ] Source field-encryption key from Vault transit or AWS KMS
- [ ] Rate limiting and abuse detection (per-IP, per-user)
- [ ] Differential privacy on analytics endpoints
- [ ] Pen-test pass; SAST/DAST in CI; SBOM + Dependabot

## Month 6 — Deploy & compliance
- [ ] Helm chart, k8s manifests (statefulsets for Qdrant/Neo4j, HPA for API)
- [ ] Backup + DR runbook (encrypted snapshots, cross-region replication)
- [ ] DPIA, RoPA, data-retention schedule, subject-rights workflow
- [ ] Production cutover plan with rollback

## Out of scope (deferred)
- Homomorphic encryption for vector queries on encrypted embeddings — reconsider once HE library performance meets product latency SLOs.
- On-device federated learning — needs a mobile SDK first.
- Multi-region active-active for Neo4j — single-region with read replicas first.

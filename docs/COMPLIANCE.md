# Compliance mapping

Concrete pointers from each regulation to the code path that addresses it.

## GDPR (EU)

| Article | Requirement | Where in this repo |
|---|---|---|
| Art. 5(1)(c) | Data minimization | Only `profession` + `location` enter vector metadata; sensitive fields are encrypted blobs (`internal/handlers/users.go`) |
| Art. 5(1)(f) | Integrity & confidentiality | AES-256-GCM at rest (`internal/crypto`), TLS at ingress (k8s), JWT auth (`internal/auth`) |
| Art. 17 | Right to erasure | `DELETE /users/{id}` removes from both Qdrant and Neo4j (`internal/handlers/users.go::DeleteUser`) |
| Art. 20 | Right to portability | `GET /users/{id}?fields=…` returns a structured JSON export to the owner |
| Art. 25 | Privacy by design / default | Consent middleware default-denies; opt-in proximity; on-device E2EE keys |
| Art. 30 | Records of processing | Audit log (`internal/audit`) records every read/write of personal data |
| Art. 32 | Security of processing | Pseudonymization (user_id is the only identifier in vector metadata) + encryption + access control |
| Art. 33 | Breach notification | Audit log provides the forensic trail; ship to SIEM for real-time alerting |

## HIPAA (US health)

| Safeguard | Requirement | Where |
|---|---|---|
| §164.312(a)(1) | Access control | JWT + consent engine; per-role and per-individual permissions |
| §164.312(a)(2)(iv) | Encryption at rest | `internal/crypto` (AES-256-GCM) for `health` and `portfolio` |
| §164.312(b) | Audit controls | Append-only audit log; ship to immutable store in prod |
| §164.312(c)(1) | Integrity | GCM AEAD tag detects tampering on decrypt; audit log integrity in prod via SIEM forwarding |
| §164.312(e)(1) | Transmission security | TLS (ingress), E2EE for messages (MLS / Signal on clients) |
| §164.308(a)(1)(ii)(D) | Information system activity review | All endpoints emit audit events with actor, resource, result |

Business associate agreement template + procedures live in `docs/compliance/baa/` (TODO).

## PIPEDA (Canada) — Ten Principles

| # | Principle | Where |
|---|---|---|
| 1 | Accountability | DPO contact + audit log retention policy (docs) |
| 2 | Identifying purposes | OpenAPI spec documents purpose per endpoint (`api/openapi.yaml`) |
| 3 | Consent | Dynamic consent set; revocation is immediate |
| 4 | Limiting collection | Only requested fields are stored; embedder receives only what's supplied |
| 5 | Limiting use, disclosure, retention | Consent-checked reads; `DELETE /users/{id}` for retention exit |
| 6 | Accuracy | `POST /users` is idempotent on `user_id` — MERGE semantics in Neo4j, upsert in Qdrant |
| 7 | Safeguards | AES-256-GCM, TLS, JWT, audit log — "appropriate to sensitivity" |
| 8 | Openness | This repo + `docs/` + OpenAPI spec |
| 9 | Individual access | `GET /users/{id}?fields=…` from the owner returns full data |
| 10 | Challenging compliance | Audit log gives the data subject and DPO a queryable trail |

### Ontario PHIPA notes

PHIPA imposes additional confidentiality and audit requirements on health information custodians. The audit log captures the minimum required fields (actor, resource, action, result, timestamp). Retention should be ≥ 10 years for PHI access logs in Ontario.

## What is NOT yet compliance-ready in the MVP

- The dev JWT issuer at `/auth/dev-token` MUST be removed before any deployment. Replace with Keycloak / ORY.
- Field encryption key is loaded from `FIELD_ENC_KEY_HEX` env var. In prod, source from Vault transit or AWS KMS and rotate quarterly.
- Audit log is a local file. In prod, ship to an immutable store (Kafka, S3 Object Lock, ledger DB) and forward to SIEM.
- No DPIA / RoPA / breach-runbook documents in this repo yet — those are deliverables of Month 6 on the roadmap.

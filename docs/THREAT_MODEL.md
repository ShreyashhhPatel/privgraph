# Threat model

A compact STRIDE-style threat model for the MVP.

## Assets
- User profile data (low sensitivity: name, profession, location)
- Health fields (high sensitivity: conditions, vitals)
- Portfolio fields (high sensitivity: net worth, holdings)
- Social graph (sensitive: relationship inference risk)
- Consent set (controls everything else)
- Audit log (forensic trail)

## Trust boundaries
1. Internet ↔ API ingress
2. API ↔ Qdrant / Neo4j (intra-cluster)
3. API ↔ Vault / KMS
4. Client ↔ Client (BLE proximity, E2EE chat — server is not in the trust path)

## Threats

| # | Threat | Vector | Mitigation in repo | Residual / follow-up |
|---|---|---|---|---|
| T1 | Stolen JWT used to read another user's data | Token leakage / replay | Short TTL (24h dev, tune in prod), `iss` check, Bearer over TLS | Add refresh tokens + DPoP / token binding |
| T2 | Cross-tenant read via missing consent check | Handler bug | Consent engine called in every handler that touches user data; tests on the engine | Add e2e test that fuzzes role/field combos |
| T3 | DB dump exposes health/portfolio | Backup leak, ops mistake | `health`/`portfolio` are AES-256-GCM encrypted before any non-vector store; vector metadata never includes them | Move key to Vault transit; rotate quarterly |
| T4 | Vector embedding inversion → infer profile | Adversary with vector + model | Embedder is server-side; embeddings never returned to clients | Apply DP noise on returned similarity scores; rate-limit search |
| T5 | Server reads chat plaintext | Compromised API host | E2EE on client (MLS); server only sees ciphertext (`POST /chats/relay`) | Verify zero plaintext in logs via fuzz test |
| T6 | Server tracks user locations | Curious operator | Proximity matching is P2P over BLE; server stores opt-in policy only, never coordinates | Add anonymous broadcast IDs that rotate every 15 min on clients |
| T7 | Colluding users + server triangulate Alice | Multiple attackers | Private Proximity Testing requires per-pair shared tags; server doesn't issue location queries | Use OPRF-based PSI on clients |
| T8 | Audit log tampered to hide a read | Insider with file access | Append-only mode (`O_APPEND`), file mode 0600 | Ship to immutable store (S3 Object Lock); sign batches |
| T9 | Consent revocation race: in-flight read after revoke | Eventual consistency | Each request reads consents fresh from Neo4j on the hot path | Add a short-TTL cache only if needed for performance |
| T10 | Friend inference via vector neighborhood | Adversary running search | Search results filtered post-hoc by consent — only profile-consented users are returned | Add k-anonymity floor + per-requester rate limit |
| T11 | Brute force the dev JWT secret | Weak `JWT_SECRET` | Config validates ≥ 32 chars | Switch to RS256 + Keycloak JWKS in prod |
| T12 | SSRF / metadata exfil via embedder | If embedder is a remote URL | Embedder is in-process in MVP | When swapping to a real service, restrict outbound egress + validate URLs |

## Out-of-scope assumptions
- Client devices use hardware-backed key storage (iOS Secure Enclave / Android Keystore).
- TLS termination is at the ingress controller; the API listens on plain HTTP behind it.
- The cloud provider's host OS and hypervisor are not in the threat model.

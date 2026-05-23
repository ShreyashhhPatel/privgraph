# Architecture

## Components

```mermaid
flowchart LR
  subgraph Client["Client (mobile / web)"]
    UI[App UI]
    KEYS[(On-device keys<br/>Curve25519 / device SE)]
    BLE[BLE / UWB beacon]
    UI --- KEYS
    UI --- BLE
  end

  subgraph Server["Backend (Go + Chi)"]
    AUTH[Auth middleware<br/>JWT / OIDC]
    CON[Consent middleware<br/>OPA-compatible engine]
    H[Handlers]
    AUD[(Audit log<br/>append-only)]
    AUTH --> CON --> H --> AUD
  end

  subgraph Stores
    Q[(Qdrant<br/>embeddings + metadata)]
    N[(Neo4j<br/>User, FRIEND_OF,<br/>consents JSON)]
    V[(Vault / KMS<br/>field-enc keys)]
  end

  UI -- HTTPS --> AUTH
  BLE <-. P2P BLE/UWB .-> BLE
  H --> Q
  H --> N
  H --> V
```

## Data model

```mermaid
erDiagram
  USER ||--o{ FRIEND_OF : has
  USER ||--o{ CONSENT_ENTRY : grants
  USER {
    string user_id PK
    string profession
    string location
    string consents_json
  }
  FRIEND_OF {
    string from_user FK
    string to_user FK
    date   since
  }
  CONSENT_ENTRY {
    string scope        "role or user:<id>"
    string field        "view_profile, view_health, ..."
    bool   allowed
  }
```

**Vector store record (Qdrant):**

```json
{
  "id": "alice123",
  "vector": [0.12, -0.34, ...],   // 128-dim in MVP, configurable
  "payload": {
    "user_id": "alice123",
    "profession": "Finance",
    "location": "Toronto"
  }
}
```

Sensitive fields (`health`, `portfolio`) never enter vector metadata. They are AES-256-GCM encrypted with a per-deployment key at rest.

## Profile ingestion

```mermaid
sequenceDiagram
  participant App as Alice App
  participant API as API (Chi)
  participant E as Embedder
  participant Q as Qdrant
  participant N as Neo4j
  participant V as Vault/KMS

  App->>API: POST /users (profile, health, portfolio)
  API->>V: fetch field-enc key (boot)
  API->>E: Embed(payload)
  E-->>API: vector[128]
  API->>Q: upsert(id, vector, {profession, location})
  API->>N: MERGE User {user_id} SET profession, attributes
  API-->>App: 201 {user_id, stored: {profile, health_enc, portfolio_enc}}
```

## Consent-checked read

```mermaid
sequenceDiagram
  participant Bob
  participant API as API (Chi)
  participant N as Neo4j

  Bob->>API: GET /users/alice123?fields=profile,health,portfolio
  Note over API: Auth middleware validates Bob's JWT
  API->>N: GetConsents(owner=alice123)
  N-->>API: { "user:bob456": {"view_profile": true, "view_health": true} }
  API->>API: intersect requested ∩ allowed = {profile, health}
  API->>N: GetUser(alice123)
  N-->>API: node attrs
  API-->>Bob: 200 {profile:{...}, health:{note:"encrypted-blob"}}
  Note over API: audit.Log({actor:bob, action:user.read, fields:[profile,health]})
```

If no fields are permitted, the API returns `403 Forbidden` and logs `result=denied`.

## Three-way E2EE chat (server is opaque relay)

```mermaid
sequenceDiagram
  participant Alice
  participant API
  participant Bob
  participant Carol

  Alice->>API: POST /chats {participants:[bob,carol]}
  API-->>Alice: {room_id, participants}
  Alice->>API: POST /chats/relay {room_id, ciphertext=MLS_welcome}
  API->>Bob: deliver ciphertext
  API->>Carol: deliver ciphertext
  Note over Alice,Carol: MLS group handshake completes on devices
  Alice->>API: POST /chats/relay {room_id, ciphertext=msg}
  API->>Bob: ciphertext
  API->>Carol: ciphertext
  Note over API: server stores no keys; audit log records metadata only
```

## Privacy-preserving proximity (P2P, server holds policy only)

```mermaid
sequenceDiagram
  participant AliceApp
  participant BobApp
  participant API

  Alice->>API: PUT /proximity/optin {discoverable:true, filters:{profession:Finance, max_meters:50}}
  Note over AliceApp,BobApp: Server is not involved in matching beyond policy storage
  AliceApp-->>BobApp: BLE beacon (ABE ciphertext tagged "Finance")
  BobApp->>BobApp: decrypt beacon? (Bob.profession="Finance" => OK)
  BobApp-->>AliceApp: optional 2nd-hop ACK / friend request
```

## Consent policy shape

The engine evaluates a JSON consent set stored on each user node:

```json
{
  "family":        {"view_profile": true,  "view_health": true,  "view_portfolio": false},
  "employer":      {"view_profile": true,  "view_health": false, "view_portfolio": true},
  "user:bob456":   {"view_profile": true,  "view_health": true}
}
```

Resolution order on a read: `user:<requester>` → each role on the JWT (`family`, `employer`, …). The first match wins per field. The owner always has full access to their own data.

The same shape maps 1:1 to an OPA Rego policy:

```rego
package privgraph.policy

default allow = false

allow {
  input.action == "read"
  field := concat("", ["view_", input.field])

  some scope
  scope == sprintf("user:%s", [input.requester])
  data.users[input.owner].consents[scope][field] == true
}

allow {
  input.action == "read"
  field := concat("", ["view_", input.field])
  some role
  role := input.requester_roles[_]
  data.users[input.owner].consents[role][field] == true
}
```

To switch from the in-process engine to an OPA sidecar, swap `consent.Engine` for an HTTP caller against OPA's `/v1/data/privgraph/policy/allow`.

## Field-level encryption

- Algorithm: AES-256-GCM (`crypto/aes` + `crypto/cipher`).
- Key: 32 random bytes, hex-encoded in `FIELD_ENC_KEY_HEX` for dev; sourced from Vault transit / AWS KMS DataKey in prod.
- Storage format: `base64(nonce || ciphertext || tag)`.
- Each encryption uses a fresh random nonce (verified by test `TestFieldEncryptor_DifferentNonces`).

## Audit log

JSON-lines, append-only, one event per line:

```json
{"ts":"2026-05-22T16:31:00Z","actor":"bob456","action":"user.read","resource":"user:alice123","result":"ok","detail":{"fields":["profile","health"]}}
```

In production, ship to an immutable store (Kafka with topic compaction off, S3 Object Lock, or a ledger-style append-only DB) and forward to your SIEM.

## Threat model summary

See [THREAT_MODEL.md](THREAT_MODEL.md).

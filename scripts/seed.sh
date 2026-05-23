#!/usr/bin/env bash
# Seeds two users (Alice, Bob), establishes a friend edge, grants Alice→Bob
# read on profile+health, and runs a vector search. Requires `jq`.
set -euo pipefail

API="${API:-http://localhost:8080}"

issue_token() {
  local uid="$1"
  curl -fsS -X POST "${API}/auth/dev-token" \
    -H 'Content-Type: application/json' \
    -d "{\"user_id\":\"${uid}\",\"roles\":[\"user\"]}" | jq -r .token
}

ALICE_TOKEN=$(issue_token alice123)
BOB_TOKEN=$(issue_token bob456)

echo "== create alice =="
curl -fsS -X POST "${API}/users" \
  -H "Authorization: Bearer ${ALICE_TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id":"alice123",
    "profile":{"age":30,"profession":"Finance","location":"Toronto"},
    "health":{"bp":120,"conditions":["hypertension"]},
    "portfolio":{"net_worth":1200000,"risk":5}
  }' | jq .

echo "== create bob =="
curl -fsS -X POST "${API}/users" \
  -H "Authorization: Bearer ${BOB_TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id":"bob456",
    "profile":{"age":35,"profession":"Finance","location":"Toronto"}
  }' | jq .

echo "== alice grants bob read on profile + health =="
curl -fsS -X POST "${API}/share" \
  -H "Authorization: Bearer ${ALICE_TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"target":"bob456","fields":["profile","health"]}' | jq .

echo "== alice friends bob =="
curl -fsS -X POST "${API}/users/alice123/friends" \
  -H "Authorization: Bearer ${ALICE_TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"target_id":"bob456"}' | jq .

echo "== bob reads alice =="
curl -fsS "${API}/users/alice123?fields=profile,health,portfolio" \
  -H "Authorization: Bearer ${BOB_TOKEN}" | jq .

echo "== bob vector-searches finance professionals =="
curl -fsS "${API}/users/bob456/vector-search?profession=Finance&k=5" \
  -H "Authorization: Bearer ${BOB_TOKEN}" | jq .

package vectordb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// qdrantNamespace is the UUID v5 namespace used to deterministically map an
// arbitrary string user ID to a UUID that Qdrant accepts as a point ID. The
// original string is preserved in the point payload as "user_id".
var qdrantNamespace = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

func toPointID(id string) string {
	if _, err := uuid.Parse(id); err == nil {
		return id
	}
	return uuid.NewSHA1(qdrantNamespace, []byte(id)).String()
}

type Qdrant struct {
	baseURL    string
	collection string
	vectorSize int
	http       *http.Client
}

func NewQdrant(baseURL, collection string, vectorSize int) (*Qdrant, error) {
	return &Qdrant{
		baseURL:    baseURL,
		collection: collection,
		vectorSize: vectorSize,
		http:       &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (q *Qdrant) EnsureCollection(ctx context.Context) error {
	url := fmt.Sprintf("%s/collections/%s", q.baseURL, q.collection)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := q.http.Do(req)
	if err != nil {
		return fmt.Errorf("check collection: %w", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	body := map[string]any{
		"vectors": map[string]any{
			"size":     q.vectorSize,
			"distance": "Cosine",
		},
	}
	return q.doPUT(ctx, url, body, nil)
}

func (q *Qdrant) Upsert(ctx context.Context, p Point) error {
	url := fmt.Sprintf("%s/collections/%s/points?wait=true", q.baseURL, q.collection)
	payload := p.Metadata
	if payload == nil {
		payload = map[string]any{}
	}
	if _, ok := payload["user_id"]; !ok {
		payload["user_id"] = p.ID
	}
	body := map[string]any{
		"points": []map[string]any{{
			"id":      toPointID(p.ID),
			"vector":  p.Vector,
			"payload": payload,
		}},
	}
	return q.doPUT(ctx, url, body, nil)
}

func (q *Qdrant) Search(ctx context.Context, vector []float32, k int, filter map[string]any) ([]SearchResult, error) {
	url := fmt.Sprintf("%s/collections/%s/points/search", q.baseURL, q.collection)
	body := map[string]any{
		"vector":       vector,
		"limit":        k,
		"with_payload": true,
	}
	if len(filter) > 0 {
		body["filter"] = buildFilter(filter)
	}

	var out struct {
		Result []struct {
			ID      any            `json:"id"`
			Score   float32        `json:"score"`
			Payload map[string]any `json:"payload"`
		} `json:"result"`
	}
	if err := q.doPOST(ctx, url, body, &out); err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(out.Result))
	for _, r := range out.Result {
		// Prefer the original string user_id stored in the payload over the
		// Qdrant-internal UUID point ID.
		id := fmt.Sprint(r.ID)
		if uid, ok := r.Payload["user_id"].(string); ok && uid != "" {
			id = uid
		}
		results = append(results, SearchResult{
			ID:       id,
			Score:    r.Score,
			Metadata: r.Payload,
		})
	}
	return results, nil
}

func (q *Qdrant) Delete(ctx context.Context, id string) error {
	url := fmt.Sprintf("%s/collections/%s/points/delete?wait=true", q.baseURL, q.collection)
	body := map[string]any{"points": []string{toPointID(id)}}
	return q.doPOST(ctx, url, body, nil)
}

func buildFilter(filter map[string]any) map[string]any {
	must := make([]map[string]any, 0, len(filter))
	for k, v := range filter {
		must = append(must, map[string]any{
			"key":   k,
			"match": map[string]any{"value": v},
		})
	}
	return map[string]any{"must": must}
}

func (q *Qdrant) doPUT(ctx context.Context, url string, body, out any) error {
	return q.do(ctx, http.MethodPut, url, body, out)
}

func (q *Qdrant) doPOST(ctx context.Context, url string, body, out any) error {
	return q.do(ctx, http.MethodPost, url, body, out)
}

func (q *Qdrant) do(ctx context.Context, method, url string, body, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := q.http.Do(req)
	if err != nil {
		return fmt.Errorf("qdrant %s %s: %w", method, url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("qdrant %s %s: status %d body=%s", method, url, resp.StatusCode, string(b))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

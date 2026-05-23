package embedding

import (
	"math"
	"testing"
)

func TestDeterministic(t *testing.T) {
	s := NewDeterministicStub(64)
	in := map[string]any{"profile": map[string]any{"profession": "Finance"}}
	a, err := s.Embed(in)
	if err != nil {
		t.Fatalf("embed a: %v", err)
	}
	b, err := s.Embed(in)
	if err != nil {
		t.Fatalf("embed b: %v", err)
	}
	if len(a) != 64 {
		t.Fatalf("wrong dim: got %d", len(a))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("not deterministic at %d: %v vs %v", i, a[i], b[i])
		}
	}

	var norm float64
	for _, v := range a {
		norm += float64(v) * float64(v)
	}
	norm = math.Sqrt(norm)
	if math.Abs(norm-1.0) > 1e-4 {
		t.Fatalf("vector not unit length: got norm %v", norm)
	}
}

func TestDifferentInputsDifferVectors(t *testing.T) {
	s := NewDeterministicStub(32)
	a, _ := s.Embed(map[string]any{"x": 1})
	b, _ := s.Embed(map[string]any{"x": 2})
	same := true
	for i := range a {
		if a[i] != b[i] {
			same = false
			break
		}
	}
	if same {
		t.Fatal("different inputs produced identical embeddings")
	}
}

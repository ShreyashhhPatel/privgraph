package embedding

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"math"
)

type Service interface {
	Embed(payload map[string]any) ([]float32, error)
}

type DeterministicStub struct {
	dim int
}

// NewDeterministicStub returns an embedding service that produces a
// deterministic pseudo-vector from a JSON payload. It is a placeholder for a
// real model (e.g. OpenAI, Sentence-Transformers, local ONNX) and exists so the
// pipeline is end-to-end runnable without a model server.
func NewDeterministicStub(dim int) *DeterministicStub {
	return &DeterministicStub{dim: dim}
}

func (s *DeterministicStub) Embed(payload map[string]any) ([]float32, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	out := make([]float32, s.dim)
	var norm float64
	seed := sha256.Sum256(raw)
	for i := 0; i < s.dim; i++ {
		idx := i % len(seed)
		mix := sha256.Sum256(append(seed[:], byte(i), byte(i>>8)))
		u := binary.LittleEndian.Uint32(mix[:4])
		v := float64(int32(u)) / float64(math.MaxInt32)
		out[i] = float32(v) + float32(seed[idx])/256.0 - 0.5
		norm += float64(out[i]) * float64(out[i])
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range out {
			out[i] = float32(float64(out[i]) / norm)
		}
	}
	return out, nil
}

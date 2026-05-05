package search

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/vector"
)

func TestLoadPlainJSONAndFraudScore(t *testing.T) {
	idx, err := LoadPlainJSON(filepath.Join("..", "..", "resources", "example-references.json"))
	if err != nil {
		t.Fatal(err)
	}
	if idx.Len() != 6 {
		t.Fatalf("len = %d, want 6", idx.Len())
	}

	query := [vector.Dimensions]float64{0.9506, 0.8333, 1.0, 0.2174, 0.8333, -1, -1, 0.9523, 1.0, 0, 1, 1, 0.75, 0.0055}
	score, ok := idx.FraudScore(context.Background(), query)
	if !ok {
		t.Fatal("search was canceled")
	}
	if score < 0.6 || score > 1 {
		t.Fatalf("score = %v, want fraud-like score in [0.6, 1]", score)
	}
}

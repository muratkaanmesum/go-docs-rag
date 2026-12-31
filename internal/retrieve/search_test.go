package retrieve

import (
	"slices"
	"testing"
)

func TestModes(t *testing.T) {
	for _, m := range Modes() {
		if _, err := NewSearcher(m, 20); err != nil {
			t.Errorf("listed mode %q is rejected: %v", m, err)
		}
	}
	for _, m := range []string{"", "nope", "vector-rerank", "rerank-rerank"} {
		if _, err := NewSearcher(m, 20); err == nil {
			t.Errorf("mode %q should be rejected", m)
		}
	}
	for _, m := range []string{"vector", "hybrid", "rerank", "hybrid-rerank", "hybrid-bm25", "hybrid-splade-rerank"} {
		if !slices.Contains(Modes(), m) {
			t.Errorf("mode %q is missing", m)
		}
	}
}

package retrieve

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Searcher func(ctx context.Context, conn *pgx.Conn, question string, qvec []float32, k int) ([]Result, error)

func vectorLeg(ctx context.Context, conn *pgx.Conn, _ string, qvec []float32, k int) ([]Result, error) {
	return Vector(ctx, conn, qvec, k)
}

// legs lists the rankings each mode fuses. "hybrid" keeps the Month 2 ts_rank_cd leg so its numbers stay reproducible.
var legs = map[string][]Searcher{
	"vector":        {vectorLeg},
	"bm25":          {BM25},
	"splade":        {Splade},
	"hybrid":        {vectorLeg, Keyword},
	"hybrid-bm25":   {vectorLeg, BM25},
	"hybrid-splade": {vectorLeg, BM25, Splade},
}

// Modes returns every mode name NewSearcher accepts.
func Modes() []string {
	out := []string{"rerank"}
	for m := range legs {
		out = append(out, m)
		if m != "vector" {
			out = append(out, m+"-rerank")
		}
	}
	slices.Sort(out)
	return out
}

// NewSearcher picks a retrieval mode by name; pool is the candidate count per leg, and also how
// many fused candidates the reranker reads. "rerank" is the vector leg plus the reranker.
func NewSearcher(mode string, pool int) (Searcher, error) {
	if !slices.Contains(Modes(), mode) {
		return nil, fmt.Errorf("unknown retrieval mode %q (have %s)", mode, strings.Join(Modes(), ", "))
	}
	if mode == "rerank" {
		mode = "vector-rerank"
	}
	base, rerank := strings.CutSuffix(mode, "-rerank")
	return func(ctx context.Context, conn *pgx.Conn, q string, qvec []float32, k int) ([]Result, error) {
		// Plain vector search asks for exactly k: HNSW recall depends on the limit.
		depth := pool
		if len(legs[base]) == 1 && !rerank {
			depth = k
		}
		var lists [][]Result
		for _, leg := range legs[base] {
			list, err := leg(ctx, conn, q, qvec, depth)
			if err != nil {
				return nil, err
			}
			lists = append(lists, list)
		}
		fused := RRF(lists...)
		if rerank {
			return Rerank(ctx, q, fused[:min(pool, len(fused))], k)
		}
		return fused[:min(k, len(fused))], nil
	}, nil
}

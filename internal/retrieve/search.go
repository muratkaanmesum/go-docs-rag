package retrieve

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Searcher func(ctx context.Context, conn *pgx.Conn, question string, qvec []float32, k int) ([]Result, error)

// NewSearcher picks a retrieval mode by name; pool is the candidate count per leg.
func NewSearcher(mode string, pool int) Searcher {
	switch mode {
	case "vector":
		return func(ctx context.Context, conn *pgx.Conn, _ string, qvec []float32, k int) ([]Result, error) {
			return Vector(ctx, conn, qvec, k)
		}
	case "hybrid":
		return func(ctx context.Context, conn *pgx.Conn, q string, qvec []float32, k int) ([]Result, error) {
			return Hybrid(ctx, conn, q, qvec, k, pool)
		}
	case "rerank":
		return func(ctx context.Context, conn *pgx.Conn, q string, qvec []float32, k int) ([]Result, error) {
			cands, err := Vector(ctx, conn, qvec, pool)
			if err != nil {
				return nil, err
			}
			return Rerank(ctx, q, cands, k)
		}
	case "hybrid-rerank":
		return func(ctx context.Context, conn *pgx.Conn, q string, qvec []float32, k int) ([]Result, error) {
			cands, err := Hybrid(ctx, conn, q, qvec, pool, pool)
			if err != nil {
				return nil, err
			}
			return Rerank(ctx, q, cands, k)
		}
	}
	return func(context.Context, *pgx.Conn, string, []float32, int) ([]Result, error) {
		return nil, fmt.Errorf("unknown retrieval mode %q", mode)
	}
}

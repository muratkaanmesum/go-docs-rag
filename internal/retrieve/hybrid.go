package retrieve

import (
	"context"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
)

// Keyword ranks chunks by Postgres full-text match. plainto_tsquery ANDs every word,
// which a natural-language question almost never satisfies, so the terms are ORed and
// ts_rank_cd decides the order. Rows still carry their cosine distance for display.
func Keyword(ctx context.Context, conn *pgx.Conn, question string, qvec []float32, k int) ([]Result, error) {
	rows, err := conn.Query(ctx,
		`WITH q AS (SELECT NULLIF(replace(plainto_tsquery('english', $2)::text, '&', '|'), '')::tsquery AS tsq)
		 SELECT `+columns+`
		 FROM chunks, q
		 WHERE tsv @@ q.tsq
		 ORDER BY ts_rank_cd(tsv, q.tsq) DESC
		 LIMIT $3`,
		pgvector.NewVector(qvec), question, k)
	if err != nil {
		return nil, err
	}
	return collect(rows)
}

// RRFK is the Reciprocal Rank Fusion constant; 60 is the paper's value and EKB's default.
const RRFK = 60

// Hybrid fuses the vector and keyword top-`pool` lists with RRF and returns the top k.
func Hybrid(ctx context.Context, conn *pgx.Conn, question string, qvec []float32, k, pool int) ([]Result, error) {
	vec, err := Vector(ctx, conn, qvec, pool)
	if err != nil {
		return nil, err
	}
	kw, err := Keyword(ctx, conn, question, qvec, pool)
	if err != nil {
		return nil, err
	}
	fused := RRF(vec, kw)
	if len(fused) > k {
		fused = fused[:k]
	}
	return fused, nil
}

// RRF merges ranked lists: each chunk scores the sum of 1/(RRFK+rank) over the lists it appears in.
func RRF(lists ...[]Result) []Result {
	scores := map[int64]float64{}
	byID := map[int64]Result{}
	var order []int64
	for _, list := range lists {
		for rank, r := range list {
			if _, ok := byID[r.ID]; !ok {
				byID[r.ID] = r
				order = append(order, r.ID)
			}
			scores[r.ID] += 1 / float64(RRFK+rank+1)
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return scores[order[i]] > scores[order[j]] })
	out := make([]Result, len(order))
	for i, id := range order {
		out[i] = byID[id]
	}
	return out
}

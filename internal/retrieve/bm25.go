package retrieve

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
)

// Okapi BM25 parameters at their usual values: k1 limits how much repeating a term helps,
// b sets how strongly long chunks are penalised.
const (
	bm25K1 = 1.2
	bm25B  = 0.75
)

// BM25 ranks chunks by Okapi BM25 over the same lexemes as Keyword. Unlike ts_rank_cd it weighs
// each term by its rarity (idf), so "modcacherw" counts for far more than "use".
func BM25(ctx context.Context, conn *pgx.Conn, question string, qvec []float32, k int) ([]Result, error) {
	rows, err := conn.Query(ctx,
		`WITH matches AS (
		     SELECT t.chunk_id, t.tf, t.dl, count(*) OVER (PARTITION BY t.lexeme) AS df
		     FROM unnest(to_tsvector('english', $2)) q
		     JOIN chunk_terms t ON t.lexeme = q.lexeme
		 ), scores AS (
		     SELECT m.chunk_id,
		            sum(ln(1 + (s.n - m.df + 0.5) / (m.df + 0.5))
		                * m.tf * ($4::float8 + 1)
		                / (m.tf + $4::float8 * (1 - $5::float8 + $5::float8 * m.dl / s.avgdl))) AS score
		     FROM matches m, corpus_stats s
		     GROUP BY m.chunk_id
		 )
		 SELECT `+columns+`
		 FROM chunks JOIN scores ON chunk_id = id
		 ORDER BY score DESC, id
		 LIMIT $3`,
		pgvector.NewVector(qvec), question, k, bm25K1, bm25B)
	if err != nil {
		return nil, err
	}
	return collect(rows)
}

package retrieve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
)

// SpladeDim is the size of the BERT vocabulary: one dimension per word piece.
const SpladeDim = 30522

var spladeClient = &http.Client{Timeout: 2 * time.Minute}

// EmbedSparse returns one SPLADE vector per text from splade/server.py (TEI /embed_sparse contract).
func EmbedSparse(ctx context.Context, texts []string) ([]pgvector.SparseVector, error) {
	base := os.Getenv("SPLADE_URL")
	if base == "" {
		base = "http://127.0.0.1:8788"
	}
	body, err := json.Marshal(map[string]any{"inputs": texts})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/embed_sparse", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := spladeClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("SPLADE server unreachable (is splade/server.py running?): %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("splade: %s: %s", resp.Status, msg)
	}
	var vecs [][]struct {
		Index int32   `json:"index"`
		Value float32 `json:"value"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&vecs); err != nil {
		return nil, fmt.Errorf("splade: decode: %w", err)
	}
	if len(vecs) != len(texts) {
		return nil, fmt.Errorf("splade: got %d vectors for %d texts", len(vecs), len(texts))
	}
	out := make([]pgvector.SparseVector, len(vecs))
	for i, v := range vecs {
		weights := make(map[int32]float32, len(v))
		for _, w := range v {
			if w.Index < 0 || w.Index >= SpladeDim {
				return nil, fmt.Errorf("splade: index %d out of range", w.Index)
			}
			weights[w.Index] = w.Value
		}
		out[i] = pgvector.NewSparseVectorFromMap(weights, SpladeDim)
	}
	return out, nil
}

// Splade ranks chunks by the dot product of learned sparse weights.
// ponytail: exact scan, fine for a few thousand chunks; add an HNSW sparsevec_ip_ops index if the corpus grows.
func Splade(ctx context.Context, conn *pgx.Conn, question string, qvec []float32, k int) ([]Result, error) {
	var missing bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM chunks WHERE splade IS NULL)`).Scan(&missing); err != nil {
		return nil, err
	}
	if missing {
		return nil, errors.New("some chunks have no SPLADE vector; run cmd/splade")
	}
	vecs, err := EmbedSparse(ctx, []string{question})
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(ctx,
		`SELECT `+columns+` FROM chunks ORDER BY splade <#> $2, id LIMIT $3`,
		pgvector.NewVector(qvec), vecs[0], k)
	if err != nil {
		return nil, err
	}
	return collect(rows)
}

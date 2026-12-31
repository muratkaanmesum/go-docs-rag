package retrieve

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

// Runs only with TEST_DATABASE_URL set. Temp tables shadow the real ones, so no stored row is touched.
func TestBM25PrefersRareTermAndShortChunk(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if err := pgxvec.RegisterTypes(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `
		CREATE TEMP TABLE chunks (id int, url text DEFAULT '', page_title text DEFAULT '', heading_path text DEFAULT '',
			content text, embedding vector(2) DEFAULT '[1,0]');
		INSERT INTO chunks (id, content) VALUES
			(1, 'module module module module module'),
			(2, 'modcacherw module'),
			(3, 'modcacherw module cache write permission directory build list version'),
			(4, 'module cache'),
			(5, 'channel select');
		CREATE TEMP TABLE chunk_terms AS
			SELECT c.id AS chunk_id, t.lexeme, cardinality(t.positions) AS tf,
			       sum(cardinality(t.positions)) OVER (PARTITION BY c.id) AS dl
			FROM chunks c, unnest(to_tsvector('english', c.content)) t;
		CREATE TEMP TABLE corpus_stats AS SELECT 5::float8 AS n, sum(tf)::float8 / 5 AS avgdl FROM chunk_terms`); err != nil {
		t.Fatal(err)
	}
	got, err := BM25(ctx, conn, "modcacherw module", []float32{1, 0}, 10)
	if err != nil {
		t.Fatal(err)
	}
	// 2 and 3 hold the rare word, 2 is shorter; 1 only repeats the common one; 5 matches nothing.
	want := []int64{2, 3, 1, 4}
	if len(got) != len(want) {
		t.Fatalf("got %d results, want %d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Errorf("rank %d: got chunk %d, want %d", i+1, got[i].ID, id)
		}
	}
}

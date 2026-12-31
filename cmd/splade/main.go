// Command splade fills in the SPLADE vector of every chunk that has none. It commits batch by
// batch, so an interrupted run continues where it stopped.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	pgxvec "github.com/pgvector/pgvector-go/pgx"

	"go-docs-rag/internal/retrieve"
)

func main() {
	batch := flag.Int("batch", 32, "chunks per request")
	flag.Parse()
	ctx := context.Background()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://rag@localhost:5432/rag"
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)
	if err := pgxvec.RegisterTypes(ctx, conn); err != nil {
		log.Fatal(err)
	}

	start, done := time.Now(), 0
	for {
		n, err := encodeBatch(ctx, conn, *batch)
		if err != nil {
			log.Fatal(err)
		}
		if n == 0 {
			break
		}
		done += n
		fmt.Fprintf(os.Stderr, "\rencoded %d", done)
	}
	fmt.Fprintln(os.Stderr)
	fmt.Printf("encoded %d chunks in %s\n", done, time.Since(start).Round(time.Second))
}

func encodeBatch(ctx context.Context, conn *pgx.Conn, size int) (int, error) {
	// Similar lengths batch together, which keeps padding low.
	rows, err := conn.Query(ctx, `SELECT id, content FROM chunks WHERE splade IS NULL ORDER BY length(content), id LIMIT $1`, size)
	if err != nil {
		return 0, err
	}
	type chunk struct {
		ID      int64
		Content string
	}
	chunks, err := pgx.CollectRows(rows, pgx.RowToStructByPos[chunk])
	if err != nil || len(chunks) == 0 {
		return 0, err
	}
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Content
	}
	vecs, err := retrieve.EmbedSparse(ctx, texts)
	if err != nil {
		return 0, err
	}
	b := &pgx.Batch{}
	for i, c := range chunks {
		b.Queue(`UPDATE chunks SET splade = $1 WHERE id = $2`, vecs[i], c.ID)
	}
	return len(chunks), conn.SendBatch(ctx, b).Close()
}

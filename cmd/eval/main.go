// Command eval measures retrieval: for each question in the eval set, is an expected page in the top k?
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	pgxvec "github.com/pgvector/pgvector-go/pgx"

	"go-docs-rag/internal/ingest"
	"go-docs-rag/internal/retrieve"
)

type question struct {
	Question string   `json:"question"`
	Expected []string `json:"expected"`
	Type     string   `json:"type"`
}

func main() {
	file := flag.String("file", "eval/questions.jsonl", "eval set")
	mode := flag.String("mode", "vector", "retrieval: "+strings.Join(retrieve.Modes(), " | "))
	k := flag.Int("k", 5, "cut-off for Recall@k")
	pool := flag.Int("pool", 20, "candidates per leg for hybrid and rerank")
	answers := flag.String("answers", "", "instead of Recall@k, answer every unanswerable question and -sample others, and write them to this Markdown file")
	sample := flag.Int("sample", 10, "with -answers, how many answerable questions to include")
	model := flag.String("model", "claude-sonnet-5-5", "with -answers, Claude model ID")
	flag.Parse()
	search, err := retrieve.NewSearcher(*mode, *pool)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	qs, err := load(*file)
	if err != nil {
		log.Fatal(err)
	}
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
	if err := checkExpected(ctx, conn, qs); err != nil {
		log.Fatal(err)
	}

	embedder := ingest.NewEmbedder()
	if *answers != "" {
		a := answerRun{conn: conn, embedder: embedder, search: search, k: *k, model: *model, mode: *mode}
		if err := a.write(ctx, *answers, pick(qs, *sample)); err != nil {
			log.Fatal(err)
		}
		return
	}
	hits, total := 0, 0
	var at1, at3 int
	byType := map[string][2]int{}
	var mrr float64
	var took []time.Duration
	for _, q := range qs {
		if len(q.Expected) == 0 {
			continue // unanswerable: nothing to retrieve, checked at answer time (Month 3)
		}
		vecs, _, err := embedder.Embed(ctx, []string{q.Question})
		if err != nil {
			log.Fatal(err)
		}
		start := time.Now()
		results, err := search(ctx, conn, q.Question, vecs[0], *k)
		if err != nil {
			log.Fatal(err)
		}
		took = append(took, time.Since(start))
		total++
		t := byType[q.Type]
		t[1]++
		rank := firstHit(results, q.Expected)
		if rank == 1 {
			at1++
		}
		if rank > 0 && rank <= 3 {
			at3++
		}
		if rank > 0 {
			hits++
			t[0]++
			mrr += 1 / float64(rank)
		} else {
			fmt.Printf("MISS  %s\n      expected %s\n", q.Question, strings.Join(q.Expected, ", "))
			for i, r := range results {
				fmt.Printf("      %d. %s\n", i+1, page(r.URL))
			}
		}
		byType[q.Type] = t
	}

	fmt.Printf("\nmode=%s k=%d pool=%d\n", *mode, *k, *pool)
	n := float64(total)
	fmt.Printf("Recall@%d = %d/%d = %.3f   MRR@%d = %.3f   Recall@1 = %.3f   Recall@3 = %.3f\n",
		*k, hits, total, float64(hits)/n, *k, mrr/n, float64(at1)/n, float64(at3)/n)
	slices.Sort(took)
	fmt.Printf("median search time %s (without embedding the question)\n", took[len(took)/2].Round(time.Millisecond))
	types := make([]string, 0, len(byType))
	for t := range byType {
		types = append(types, t)
	}
	slices.Sort(types)
	for _, t := range types {
		fmt.Printf("  %-11s %d/%d\n", t, byType[t][0], byType[t][1])
	}
}

// page strips scheme, anchor and trailing slash, so "https://go.dev/doc/x/#y" and "go.dev/doc/x" compare equal.
func page(url string) string {
	url, _, _ = strings.Cut(url, "#")
	url = strings.TrimPrefix(url, "https://")
	return strings.TrimSuffix(url, "/")
}

// firstHit returns the 1-based rank of the first result on an expected page, or 0.
func firstHit(results []retrieve.Result, expected []string) int {
	for i, r := range results {
		for _, e := range expected {
			if page(r.URL) == page(e) {
				return i + 1
			}
		}
	}
	return 0
}

// checkExpected fails on an expected page that is not in the index, so a typo can't count as a miss.
func checkExpected(ctx context.Context, conn *pgx.Conn, qs []question) error {
	rows, err := conn.Query(ctx, `SELECT DISTINCT split_part(url, '#', 1) FROM chunks`)
	if err != nil {
		return err
	}
	urls, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	indexed := map[string]bool{}
	for _, u := range urls {
		indexed[page(u)] = true
	}
	for _, q := range qs {
		for _, e := range q.Expected {
			if !indexed[page(e)] {
				return fmt.Errorf("expected page %q (question %q) is not in the index", e, q.Question)
			}
		}
	}
	return nil
}

func load(path string) ([]question, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var qs []question
	sc := bufio.NewScanner(f)
	for line := 1; sc.Scan(); line++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var q question
		if err := json.Unmarshal(sc.Bytes(), &q); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		qs = append(qs, q)
	}
	return qs, sc.Err()
}

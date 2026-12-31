package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"

	"go-docs-rag/internal/answer"
	"go-docs-rag/internal/ingest"
	"go-docs-rag/internal/retrieve"
)

type answerRun struct {
	conn     *pgx.Conn
	embedder *ingest.Embedder
	search   retrieve.Searcher
	k        int
	model    string
	mode     string
}

// pick returns every unanswerable question plus n answerable ones, evenly spaced through the file
// so the sample is not chosen by hand.
func pick(qs []question, n int) []question {
	var answerable, out []question
	for _, q := range qs {
		if len(q.Expected) == 0 {
			out = append(out, q)
		} else {
			answerable = append(answerable, q)
		}
	}
	n = min(n, len(answerable))
	for i := range n {
		out = append(out, answerable[i*len(answerable)/n])
	}
	return out
}

func (a answerRun) write(ctx context.Context, path string, qs []question) error {
	found := make([][]retrieve.Result, len(qs))
	for i, q := range qs {
		vecs, _, err := a.embedder.Embed(ctx, []string{q.Question})
		if err != nil {
			return err
		}
		if found[i], err = a.search(ctx, a.conn, q.Question, vecs[0], a.k); err != nil {
			return err
		}
	}

	texts, errs := make([]string, len(qs)), make([]error, len(qs))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i, q := range qs {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			texts[i], errs[i] = answer.Ask(ctx, a.model, q.Question, found[i])
		})
	}
	wg.Wait()

	var b strings.Builder
	var refused, unanswerable, wronglyRefused int
	for i, q := range qs {
		if errs[i] != nil {
			return fmt.Errorf("answer %q: %w", q.Question, errs[i])
		}
		r := answer.Refused(texts[i], len(found[i]))
		check := "Hand check:"
		if len(q.Expected) == 0 {
			unanswerable++
			check = "FAIL: should have been refused"
			if r {
				refused++
				check = "PASS: refused"
			}
		} else if r {
			wronglyRefused++
			check = "FAIL: refused an answerable question"
		}
		fmt.Fprintf(&b, "\n## %d. %s\n\nType: %s\n\n%s\n\n", i+1, q.Question, q.Type, texts[i])
		for _, s := range answer.Sources(texts[i], found[i]) {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		fmt.Fprintf(&b, "\n**%s**\n", check)
	}
	summary := fmt.Sprintf("mode=%s model=%s: refused %d/%d unanswerable, wrongly refused %d/%d answerable",
		a.mode, a.model, refused, unanswerable, wronglyRefused, len(qs)-unanswerable)
	fmt.Println(summary)
	return os.WriteFile(path, []byte("# Answer check\n\n"+summary+"\n"+b.String()), 0o644)
}

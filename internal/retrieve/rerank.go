package retrieve

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// rerankClient is shared so connections are reused across questions.
var rerankClient = &http.Client{Timeout: 2 * time.Minute}

func rerankURL() string {
	if u := os.Getenv("RERANK_URL"); u != "" {
		return u
	}
	return "http://127.0.0.1:8787"
}

// Rerank scores every candidate against the question with a cross-encoder (TEI /rerank
// contract) and returns the k best. Unlike the embedding, the cross-encoder reads
// question and chunk together, so it can judge whether the chunk actually answers it.
func Rerank(ctx context.Context, question string, candidates []Result, k int) ([]Result, error) {
	texts := make([]string, len(candidates))
	for i, c := range candidates {
		texts[i] = c.Content
	}
	body, err := json.Marshal(map[string]any{"query": question, "texts": texts})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rerankURL()+"/rerank", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := rerankClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("reranker unreachable (is reranker/server.py running?): %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("rerank: %s: %s", resp.Status, msg)
	}
	var ranked []struct {
		Index int     `json:"index"`
		Score float64 `json:"score"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ranked); err != nil {
		return nil, fmt.Errorf("rerank: decode: %w", err)
	}
	out := make([]Result, 0, k)
	for _, r := range ranked {
		if r.Index < 0 || r.Index >= len(candidates) {
			return nil, fmt.Errorf("rerank: index %d out of range", r.Index)
		}
		if len(out) == k {
			break
		}
		out = append(out, candidates[r.Index])
	}
	return out, nil
}

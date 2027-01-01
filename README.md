# go-docs-rag

Ask a question about Go and get an answer built only from the go.dev docs, the Go blog, the language spec and the memory model, with a link to the exact section behind every claim. If the docs don't cover it, it says so.

This is a three-month learning project. The point was less the assistant than measuring it: every retrieval change below was run against the same question set and kept or dropped on its numbers.

## Architecture

```mermaid
flowchart LR
    subgraph Ingest
        A["go.dev Markdown + HTML"] --> B["Clean, split at h1-h3"]
        B --> C["bge-m3 embedding"]
        B --> D["Lexemes + BM25 statistics"]
    end
    C --> E[("Postgres + pgvector")]
    D --> E
    Q["Question"] --> V["Vector top 20"]
    Q --> K["BM25 top 20"]
    E --> V
    E --> K
    V --> F["Reciprocal Rank Fusion"]
    K --> F
    F --> R["Reranker (optional)"]
    R --> L["Claude, top 5 excerpts"]
    F --> L
    L --> G["Cited answer, or a refusal"]
```

The corpus is 395 pages cut into 3,641 chunks. Everything lives in one Postgres database.

## Results

47 answerable questions, top 5 results, 20 candidates per leg. A hit means an expected page is in the top 5. MRR also rewards ranking it higher.

| Retrieval | Recall@5 | MRR@5 | Recall@1 | Median search time |
|---|---|---|---|---|
| Vector (baseline) | 47/47 = 1.000 | 0.839 | 0.723 | about 10 ms |
| Vector + `ts_rank_cd` | 45/47 = 0.957 | 0.805 | 0.702 | about 40 ms |
| Vector + reranker | 47/47 = 1.000 | 0.866 | 0.766 | 4.1 s |
| Vector + `ts_rank_cd` + reranker | 46/47 = 0.979 | 0.862 | 0.766 | |
| BM25 alone | 43/47 = 0.915 | 0.741 | 0.617 | |
| SPLADE alone | 45/47 = 0.957 | 0.874 | 0.809 | about 50 ms |
| **Vector + BM25 (default)** | **47/47 = 1.000** | **0.890** | **0.809** | about 15 ms |
| Vector + BM25 + SPLADE | 47/47 = 1.000 | 0.887 | 0.787 | about 60 ms |
| Vector + BM25 + reranker | 47/47 = 1.000 | 0.855 | 0.745 | |
| Vector + BM25 + SPLADE + reranker | 47/47 = 1.000 | 0.855 | 0.745 | |

Chunk size, with vector + BM25:

| Longest section before splitting | Chunks | MRR@5 | Recall@1 |
|---|---|---|---|
| 300 words | 4,694 | 0.848 | 0.723 |
| **600 words (default)** | 3,641 | 0.890 | 0.809 |
| 800 words | 3,462 | 0.892 | 0.809 |

Recall@5 is 47/47 for all three. Times are from an Apple M3 with 16 GB, and leave out embedding the question. Blank times were not measured fairly, because the reranker had already scored most of those chunks.

What the numbers say:

- **The scoring formula mattered more than the extra models.** Replacing `ts_rank_cd` with BM25 turned the keyword leg from a loss into the best result. `ts_rank_cd` ignores how rare a word is; BM25 does not.
- **BM25 is weak alone and strong as a second opinion.** It has the lowest score of any single leg and still lifts vector search from 0.839 to 0.890.
- **The reranker helped plain vector search and hurt the better hybrid.** It reorders everything it is given, so it also overrules good rankings.
- **SPLADE added nothing on top of BM25 here.** Exact identifiers were already 10/10 without it.

One question is worth 0.021, so differences of that size are noise. Recall@5 is already full at the baseline, which is why MRR and Recall@1 decide here.

## Refusals

Two checks stand between the reader and an invented answer:

1. The prompt allows only the excerpts and gives the exact sentence to use when they don't contain the answer.
2. An answer that cites no real excerpt is replaced by that sentence, whatever the model wrote (`answer.Grounded`).

The question set has six unanswerable questions. Three are far from Go (Kubernetes, CSS, React) and three are close to it (GORM, Cobra, Go 1.28, whose release notes are only a placeholder in this corpus).

The answer check asked `claude-sonnet-5-5` all six, plus 10 answerable questions spaced evenly through the set:

| Prompt | Unanswerable refused | Answerable wrongly refused |
|---|---|---|
| "say" the refusal sentence | 2/6 | 0/10 |
| reply with exactly that sentence and nothing else | **5/6** | 0/10 |

With the first prompt the model often wrote the refusal sentence and then described, with citations, what the excerpts covered instead. Nothing was invented, but the reader got sources for a non-answer. The question left is Go 1.28: the model says the release notes are empty and then cites plans for 1.28 from a blog post, labelled as plans. That still counts as a miss here.

The 10 answers were compared claim by claim with the sections they cite, by Claude rather than by a person: 10/10 supported. That sample is small, and the prompt was tuned on the same six questions it is scored on. The answers are in [eval/answers.md](eval/answers.md).

## Run it

You need Go 1.25, Docker, and [Ollama](https://ollama.com) with `ollama pull bge-m3`. Answers also need `ANTHROPIC_API_KEY` (and `ANTHROPIC_BASE_URL` when going through a proxy).

```sh
./fetch-corpus.sh          # pinned commits of golang/website and golang/go
docker compose up -d       # Postgres + pgvector on 127.0.0.1:5432, schema applied on first start
go run ./cmd/ingest        # about 17 minutes the first time; later runs embed only changed text

go run ./cmd/ask "How do I set up a Go workspace?"
go run ./cmd/web           # the same in a browser, http://127.0.0.1:7070
```

Set `DATABASE_URL` if Postgres is somewhere else.

**Existing database:** apply the schema again before running this version. Every statement added since the first release is safe to repeat.

```sh
docker compose exec -T db psql -U rag -d rag < schema.sql
```

The reranker and SPLADE modes each need a small Python model server. They take a few GB of memory, so start only the one you need.

```sh
uv run --python 3.12 --with sentence-transformers --with torch python reranker/server.py
uv run --python 3.12 --with 'sentence-transformers>=5' --with torch python splade/server.py
go run ./cmd/splade        # once, to encode every chunk
```

## Measure it

```sh
go run ./cmd/eval -mode hybrid-bm25               # Recall@5, MRR, misses
go run ./cmd/eval -mode hybrid-bm25 -answers eval/answers.md   # refusals + 10 answers to check by hand
TEST_DATABASE_URL=postgres://rag@localhost:5432/rag go test ./...
```

Modes: `vector`, `bm25`, `splade`, `hybrid` (ts_rank), `hybrid-bm25`, `hybrid-splade`. Add `-rerank` to any of them; for `vector` the name is just `rerank`.

## Known limits

- The hit test is per page, so a right page with a wrong section still counts.
- The questions were written by the author of the project, who knows what the docs contain.
- `ts_rank_cd` is kept only so the Month 2 numbers can be reproduced.

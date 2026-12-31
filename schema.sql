CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS chunks (
    id              SERIAL PRIMARY KEY,
    url             TEXT NOT NULL,
    page_title      TEXT NOT NULL,
    heading_path    TEXT NOT NULL,
    doc_type        TEXT NOT NULL,
    published       DATE,
    content         TEXT NOT NULL,
    embedding_model TEXT NOT NULL,
    embedding       vector(1024) NOT NULL,
    tsv             tsvector GENERATED ALWAYS AS (to_tsvector('english', content)) STORED
);

CREATE INDEX IF NOT EXISTS chunks_embedding_idx ON chunks USING hnsw (embedding vector_cosine_ops);
CREATE INDEX IF NOT EXISTS chunks_tsv_idx ON chunks USING gin (tsv);

-- Everything below is safe to run again, so it is also the migration for an existing database.

-- BM25 needs term frequency, document length, document frequency and corpus size, which a tsvector
-- alone does not give cheaply. cmd/ingest refreshes both views after every load.
CREATE MATERIALIZED VIEW IF NOT EXISTS chunk_terms AS
SELECT c.id AS chunk_id, t.lexeme, cardinality(t.positions) AS tf,
       sum(cardinality(t.positions)) OVER (PARTITION BY c.id) AS dl
FROM chunks c, unnest(c.tsv) t;

CREATE INDEX IF NOT EXISTS chunk_terms_lexeme_idx ON chunk_terms (lexeme) INCLUDE (chunk_id, tf, dl);

CREATE MATERIALIZED VIEW IF NOT EXISTS corpus_stats AS
SELECT count(DISTINCT chunk_id)::float8 AS n, sum(tf)::float8 / count(DISTINCT chunk_id) AS avgdl
FROM chunk_terms
HAVING count(*) > 0;

-- One weight per BERT vocabulary entry, filled by cmd/splade. NULL means not encoded yet.
ALTER TABLE chunks ADD COLUMN IF NOT EXISTS splade sparsevec(30522);

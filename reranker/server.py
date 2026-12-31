"""Cross-encoder reranker over HTTP, with the same /rerank contract as HuggingFace TEI.

POST /rerank {"query": "...", "texts": ["...", ...]} -> [{"index": 0, "score": 0.97}, ...] sorted by score.

Run: uv run --python 3.12 --with sentence-transformers --with torch python reranker/server.py
"""

import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import torch
from sentence_transformers import CrossEncoder

MODEL = os.environ.get("RERANK_MODEL", "BAAI/bge-reranker-v2-m3")
ADDR = os.environ.get("RERANK_ADDR", "127.0.0.1")
PORT = int(os.environ.get("RERANK_PORT", "8787"))
MAX_TEXTS = 100

model = CrossEncoder(MODEL, max_length=1024)
# A pair always scores the same, and the eval modes rerank mostly the same chunks for each question.
# ponytail: grows without bound, about 1 KB per pair; restart the server if it runs for long.
scored = {}


def score(query, texts):
    new = [t for t in dict.fromkeys(texts) if (query, t) not in scored]
    if new:
        scored.update(zip(((query, t) for t in new), map(float, model.predict([(query, t) for t in new], batch_size=8))))
        if torch.backends.mps.is_available():
            torch.mps.empty_cache()  # unified memory: give it back between requests
    return [scored[query, t] for t in texts]


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path != "/rerank":
            self.send_error(404)
            return
        try:
            body = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))))
            query, texts = body["query"], body["texts"]
            if not isinstance(query, str) or not isinstance(texts, list) or len(texts) > MAX_TEXTS:
                raise ValueError(f"need a string query and at most {MAX_TEXTS} texts")
        except (ValueError, KeyError, TypeError) as e:
            self.send_error(400, str(e))
            return
        scores = score(query, texts)
        out = sorted(({"index": i, "score": s} for i, s in enumerate(scores)), key=lambda r: -r["score"])
        data = json.dumps(out).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


if __name__ == "__main__":
    print(f"reranker {MODEL} on http://{ADDR}:{PORT}", flush=True)
    ThreadingHTTPServer((ADDR, PORT), Handler).serve_forever()

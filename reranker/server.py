"""Cross-encoder reranker over HTTP, with the same /rerank contract as HuggingFace TEI.

POST /rerank {"query": "...", "texts": ["...", ...]} -> [{"index": 0, "score": 0.97}, ...] sorted by score.

Run: uv run --python 3.12 --with sentence-transformers --with torch python reranker/server.py
"""

import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from sentence_transformers import CrossEncoder

MODEL = os.environ.get("RERANK_MODEL", "BAAI/bge-reranker-v2-m3")
ADDR = os.environ.get("RERANK_ADDR", "127.0.0.1")
PORT = int(os.environ.get("RERANK_PORT", "8787"))
MAX_TEXTS = 100

model = CrossEncoder(MODEL, max_length=1024)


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
        scores = model.predict([(query, t) for t in texts]) if texts else []
        out = sorted(({"index": i, "score": float(s)} for i, s in enumerate(scores)), key=lambda r: -r["score"])
        data = json.dumps(out).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


if __name__ == "__main__":
    print(f"reranker {MODEL} on http://{ADDR}:{PORT}", flush=True)
    ThreadingHTTPServer((ADDR, PORT), Handler).serve_forever()

"""SPLADE sparse encoder over HTTP, with the same /embed_sparse contract as HuggingFace TEI.

POST /embed_sparse {"inputs": ["...", ...]} -> [[{"index": 2175, "value": 1.79}, ...], ...] in input order.

Texts over the model's 512-token window are encoded in windows and max-pooled, which is the
pooling SPLADE already applies across tokens, so nothing is cut off silently.

Run: uv run --python 3.12 --with 'sentence-transformers>=5' --with torch python splade/server.py
"""

import json
import os
from http.server import BaseHTTPRequestHandler, HTTPServer

import torch
from sentence_transformers import SparseEncoder

MODEL = os.environ.get("SPLADE_MODEL", "prithivida/Splade_PP_en_v1")
ADDR = os.environ.get("SPLADE_ADDR", "127.0.0.1")
PORT = int(os.environ.get("SPLADE_PORT", "8788"))
MAX_TEXTS = 100
WINDOW = 500

model = SparseEncoder(MODEL)
tokenizer = model.tokenizer


def encode(texts):
    windows, owner = [], []
    for i, text in enumerate(texts):
        ids = tokenizer(text, add_special_tokens=False, verbose=False)["input_ids"]
        if len(ids) <= WINDOW:
            windows.append(text)
            owner.append(i)
            continue
        for start in range(0, len(ids), WINDOW):
            windows.append(tokenizer.decode(ids[start : start + WINDOW]))
            owner.append(i)
    vecs = model.encode(windows, batch_size=4, convert_to_sparse_tensor=False, show_progress_bar=False).cpu()
    if torch.backends.mps.is_available():
        torch.mps.empty_cache()  # each token yields 30,522 logits; the cache otherwise grew to 11 GB
    out = []
    for i in range(len(texts)):
        rows = [j for j, o in enumerate(owner) if o == i]
        pooled = torch.max(vecs[rows], dim=0).values
        nz = pooled.nonzero().squeeze(1)
        out.append([{"index": int(k), "value": float(pooled[k])} for k in nz])
    return out


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path != "/embed_sparse":
            self.send_error(404)
            return
        try:
            texts = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))))["inputs"]
            if not isinstance(texts, list) or not all(isinstance(t, str) for t in texts) or len(texts) > MAX_TEXTS:
                raise ValueError(f"inputs must be at most {MAX_TEXTS} strings")
        except (ValueError, KeyError, TypeError) as e:
            self.send_error(400, str(e))
            return
        data = json.dumps(encode(texts) if texts else []).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


if __name__ == "__main__":
    print(f"splade {MODEL} on http://{ADDR}:{PORT}", flush=True)
    HTTPServer((ADDR, PORT), Handler).serve_forever()

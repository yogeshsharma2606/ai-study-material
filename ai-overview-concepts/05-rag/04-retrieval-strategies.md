# Retrieval Strategies

## What is it?

**Retrieval** is the step where a query embedding (and optionally keywords or filters) is used to fetch the most relevant chunks from your vector store. Naive top-k vector search is only the starting point. Production RAG systems combine multiple strategies to improve **recall** (finding all relevant info) and **precision** (avoiding irrelevant noise).

### Core retrieval methods

| Method | Mechanism | Strength | Weakness |
|--------|-----------|----------|----------|
| **Dense (vector)** | Embedding similarity | Paraphrases, semantic match | Rare terms, exact IDs |
| **Sparse (BM25/TF-IDF)** | Keyword frequency | Exact terms, SKUs, names | Synonyms, paraphrases |
| **Hybrid** | Fuse dense + sparse scores | Best of both | Tuning weight is tricky |
| **Metadata filter** | Pre-filter by date, tenant, type | Scoped search | Wrong filter = zero results |
| **Multi-query** | LLM rewrites query into variants | Recall on vague queries | Extra latency + cost |

### Advanced techniques

**Re-ranking:** After retrieving top 50–100 candidates with fast ANN, a cross-encoder re-ranker (e.g., `bge-reranker`, Cohere Rerank) scores query–passage pairs jointly and reorders. Cross-encoders are slower but far more accurate than bi-encoders (embedding models).

```
Query → ANN top-100 (fast, bi-encoder) → Re-ranker top-10 (slow, cross-encoder) → LLM
```

**HyDE (Hypothetical Document Embeddings):** LLM generates a hypothetical answer; embed *that* instead of the raw query. Helps when user questions are short or poorly phrased.

**Query expansion:** Generate sub-questions or synonyms, retrieve for each, merge with reciprocal rank fusion (RRF).

**Reciprocal Rank Fusion (RRF):**
```
score(d) = Σ 1 / (k + rank_i(d))   # k=60 typical, across multiple retrieval lists
```

**Parent document retrieval:** Search small child chunks, return parent section for LLM context.

### Retrieval parameter tuning

| Parameter | Typical range | Effect |
|-----------|---------------|--------|
| `top_k` | 3–20 for LLM context | Higher k = more recall, more noise |
| `score_threshold` | 0.7+ cosine | Filters low-confidence matches |
| `hybrid_alpha` | 0.3–0.7 | Weight toward dense vs. sparse |
| `rerank_top_n` | 50–100 → 5–10 | Balance reranker cost vs. quality |

## Real-Life Example

An e-commerce support bot handles product questions across 500k SKU descriptions.

**Baseline (dense only, top-5):**
- "compatible charger for model XZ-200" failed — embedding model didn't align SKU strings well
- Recall@10: 58%

**After hybrid (BM25 + dense, RRF fusion):**
- SKU exact match boosted by sparse leg
- Recall@10: 79%

**After re-ranker (top-50 → top-8):**
- Cross-encoder disambiguated "XZ-200" vs. "XZ-2000" accessories
- Recall@10: 86%, precision@5: 91%

**Latency budget:** ANN 40ms + rerank 120ms + LLM 2s = acceptable for async chat, not for autocomplete (they skipped reranking on typeahead).

## Key Takeaways

- **Hybrid search** is the default recommendation for production; pure dense misses exact matches.
- **Re-ranking** is the highest ROI upgrade after hybrid, if latency allows.
- Tune `top_k` for the LLM — more chunks ≠ better answers; noise confuses generation.
- Use **RRF** to merge multiple retrieval lists without normalizing incompatible scores.
- **Multi-query / HyDE** help vague questions but add cost; use for hard queries or a fallback path.
- Measure recall and precision separately; optimizing one can hurt the other.
- Match retrieval strategy to query type — SKU lookup ≠ conceptual "how does warranty work?"

## Common Mistakes

1. **top_k = 1** — Single chunk rarely has full context; 5–10 is typical.
2. **top_k = 50 straight to LLM** — Floods context window with noise; retrieve many, rerank few.
3. **No sparse leg for keyword-heavy domains** — Product IDs, error codes, legal citations need BM25.
4. **Skipping re-ranker because "embeddings are good enough"** — Bi-encoders compress meaning; cross-encoders compare full interaction.
5. **Same strategy for all query types** — Route factual lookups to keyword-heavy, exploratory to dense-heavy.
6. **Ignoring score distributions** — A fixed 0.8 threshold on cosine may never trigger; calibrate on your data.
7. **Not logging retrieved chunks** — Without retrieval logs you cannot debug wrong answers.

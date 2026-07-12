# Module 6 — Embeddings and Semantic Search

## 1. TL;DR

An **embedding** is a fixed-size vector (list of floats) that represents the *meaning* of text. Similar meanings → vectors close together in high-dimensional space. **Cosine similarity** measures angle between vectors (1.0 = identical direction, 0 = orthogonal). **Chunking** splits long documents so each chunk embeds cleanly and retrieves precisely.

Embeddings power semantic search: find "MFA reset help" even when the doc says "two-factor authentication enrollment." Keywords fail on paraphrase; embeddings handle it.

This repo uses `text-embedding-004` via `client.Embed()` and `gemini.CosineSimilarity()`.

---

## 2. Concept

### What embeddings capture

Traditional search (BM25/keyword):
- Query: "laptop won't boot"
- Misses doc: "notebook fails POST diagnostics"

Semantic search (embeddings):
- Both map to nearby vectors — match found

Embeddings encode:
- Synonyms and paraphrase
- Topical relatedness
- Some semantic role (question vs statement)

They do **not** encode:
- Exact numbers reliably
- Boolean logic
- Private data they never saw (you embed your docs at runtime)

### Vector properties

| Property | Typical value |
|----------|---------------|
| Dimensions | 768–3072 depending on model |
| Values | Float32, normalized |
| Model | `text-embedding-004` (this repo) |

### Cosine similarity

```
similarity = (A · B) / (||A|| × ||B||)
```

Range: -1 to 1 (for normalized embeddings, usually 0 to 1).

| Score | Interpretation |
|-------|----------------|
| > 0.85 | Near duplicate / very similar |
| 0.7–0.85 | Strong match |
| 0.5–0.7 | Related topic |
| < 0.5 | Weak / unrelated |

Always calibrate thresholds on **your** data — generic cutoffs mislead.

### Chunking for embeddings

| Strategy | Pros | Cons |
|----------|------|------|
| **Fixed size + overlap** | Predictable token budget | May split mid-sentence |
| **Paragraph / section** | Semantic boundaries | Variable sizes |
| **Recursive** | Hierarchical (book → chapter → para) | More complex |

**Overlap (50–100 tokens):** prevents answers sitting on chunk boundaries from being lost.

**Metadata per chunk:** `source`, `page`, `section_title`, `updated_at` — critical for citations and filtering.

---

## 3. How It Really Works

```mermaid
flowchart LR
    subgraph Ingest
        DOC[Wiki pages]
        CH[Chunker]
        EMB_IN[EmbedContent API]
        VDB[(Vector store)]
    end

    subgraph Query
        Q[User query]
        EMB_Q[Embed query]
        SEARCH[Cosine similarity / ANN]
        TOP[Top-k chunks]
    end

    DOC --> CH --> EMB_IN --> VDB
    Q --> EMB_Q --> SEARCH
    VDB --> SEARCH
    SEARCH --> TOP
```

**ANN (Approximate Nearest Neighbor):** At millions of vectors, brute-force cosine is slow. Libraries (Qdrant, ScaNN) use indexes (HNSW) for sub-10ms search.

**Brute force OK for:** <10k chunks in learning labs — lab 03 loops all tickets.

---

## 4. Why / When / Trade-offs

### Why embeddings vs keyword search

| Embeddings | Keywords |
|------------|----------|
| Paraphrase robust | Exact term match |
| Cross-language potential (multilingual models) | Fast, explainable |
| Needs vector infra | Struggles with typos/synonyms |

### When pure embeddings fail

- SKU codes: `XR-771-BLK-42` — embed hash-like strings poorly
- Rare acronyms — use **hybrid search** (BM25 + vectors)
- Exact phrase legal clauses — keyword component helps

### Trade-offs

| Smaller chunks | Larger chunks |
|----------------|---------------|
| Precise retrieval | More context per hit |
| More index entries | Fewer entries |
| May lack surrounding context | May dilute relevance score |

---

## 5. Real-Life Scenario

**Company:** TechCorp internal IT wiki — 2,400 articles, 40k chunks after processing.

**Problem:** Support engineers search "MFA reset phone" — keyword search returns 200 pages mentioning "MFA policy" but not the how-to.

**Embedding pipeline:**

1. **Crawl** Confluence → HTML → markdown → text
2. **Chunk** by heading section, max 500 tokens, 80 overlap
3. **Metadata:** `article_id`, `title`, `section`, `last_updated`
4. **Embed** with `text-embedding-004`, upsert to Qdrant collection `it_wiki`
5. **Query:** engineer types "How do I reset MFA on my phone?"
6. **Embed query** → ANN top-5 → re-rank optional
7. **Display** titles + section snippets + deep links

**Results (top 3):**

| Rank | Score | Section |
|------|-------|---------|
| 1 | 0.84 | "Reset Duo Mobile after device replacement" |
| 2 | 0.79 | "Enroll two-factor authentication on iOS" |
| 3 | 0.71 | "MFA troubleshooting FAQ" |

Keyword search top result was "Corporate MFA mandate policy 2024."

**Tuning moment:** Query "vpn" matched "VPN setup macOS" and "VPN deprecated Windows 8" equally. **Fix:** metadata filter `last_updated > 2023` + boost title match in hybrid re-rank.

**Lesson:** Embeddings solve vocabulary mismatch; metadata filters solve recency and authority.

---

## 6. Gotchas & Failure Modes

| Gotcha | Symptom | Fix |
|--------|---------|-----|
| Embed query != embed doc model | Random similarity | Same model, same API version |
| Huge chunks | Low similarity scores | Reduce chunk size |
| No normalization | Distance metrics wrong | Use cosine on normalized vectors |
| Stale index | Old policy ranked high | Re-embed on change, version metadata |
| Language mismatch | Poor cross-lingual | Multilingual embedding model |
| Duplicate chunks | Repeated results | Deduplicate by `article_id` |

**Failure mode — embedding numbers:** "What is refund for order #8842?" embeds near generic refund policy, not order DB. **Fix:** structured lookup for IDs, embeddings for prose.

---

## 7. Interview Q&A

**Q: What is an embedding?**

A: A dense vector representation of text meaning. Similar texts have vectors close in cosine distance.

*Follow-up: How many dimensions?*
Model-dependent; `text-embedding-004` produces fixed-dimension vectors — check docs for current size.

---

**Q: Why cosine similarity instead of Euclidean distance?**

A: Cosine measures direction (semantic orientation), insensitive to magnitude when vectors are normalized. Standard for text embeddings.

---

**Q: How do you choose chunk size?**

A: Start 300–800 tokens with 10–20% overlap. Evaluate retrieval hit rate on golden questions. Smaller for precise FAQ; larger for narrative docs.

---

**Q: Embeddings vs fine-tuning for search?**

A: Embeddings index your documents at runtime; fine-tuning changes model behavior. Search almost always uses embeddings (or hybrid), not fine-tuning.

*Follow-up: What is hybrid search?*
Combine BM25 keyword score + vector score (weighted sum or RRF) for best of both.

---

## 8. Try It

**Lab:** [03-embeddings](../labs/03-embeddings/)

Ranks support tickets by similarity to an MFA query:

```bash
cd labs/03-embeddings
go run .
```

Minimal snippet:

```go
query := "How do I reset MFA on my phone?"
qVec, _ := client.Embed(ctx, query)

for _, ticket := range tickets {
    vec, _ := client.Embed(ctx, ticket.Text)
    score := gemini.CosineSimilarity(qVec, vec)
    fmt.Printf("[%s] %.4f — %s\n", ticket.ID, score, ticket.Text)
}
```

Ticket `T-102` (two-factor authentication enrollment) should rank highest.

---

## 9. Further Reading

- [Embeddings](https://ai.google.dev/gemini-api/docs/embeddings)
- [Models — embedding models](https://ai.google.dev/gemini-api/docs/models/gemini)
- [RAG overview](https://ai.google.dev/gemini-api/docs/rag)

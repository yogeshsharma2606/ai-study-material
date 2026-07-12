# Embeddings

## What is it?

An **embedding** is a dense numerical vector (typically 384 to 3072 dimensions) that represents the semantic meaning of text. Models trained for embedding map sentences, paragraphs, or documents into a high-dimensional space where **semantically similar content sits close together** and unrelated content sits far apart.

The core idea is **semantic search**: instead of matching exact keywords (like SQL `LIKE` or Elasticsearch BM25), you find content whose *meaning* is similar to the query. "How do I reset my password?" and "forgot login credentials" should land near each other in vector space even though they share few words.

### How embedding models work

Modern embedding models (e.g., OpenAI `text-embedding-3-small`, Cohere `embed-v3`, open-source `BGE`, `E5`, `nomic-embed`) are typically based on transformer encoders. During training they learn to pull related text pairs closer and push unrelated pairs apart using contrastive loss:

- **Positive pairs**: question + answer, query + relevant passage, paraphrases
- **Negative pairs**: query + random unrelated document (hard negatives improve quality)

The output is a fixed-length float array. Similarity is measured with **cosine similarity** (angle between vectors, range −1 to 1) or **dot product** (magnitude-sensitive; common when vectors are normalized).

### Key properties to understand

| Property | Why it matters |
|----------|----------------|
| **Dimensionality** | Higher dims can capture nuance but cost more storage and compute |
| **Context window** | Max tokens per input; exceeding it truncates or errors |
| **Normalization** | L2-normalized vectors make dot product equivalent to cosine similarity |
| **Multilingual support** | Some models handle 100+ languages; others are English-only |
| **Domain fit** | General models may underperform on legal, medical, or code corpora |

### Embedding vs. generation models

| | Embedding model | LLM (GPT, Claude) |
|---|---|---|
| Output | Fixed-size vector | Variable-length text |
| Use case | Search, clustering, classification | Generation, reasoning |
| Latency | Milliseconds per batch | Seconds per response |
| Cost | Cents per million tokens | Dollars per million tokens |

You almost never use an LLM's hidden states directly for production RAG; dedicated embedding models are cheaper, faster, and optimized for retrieval.

### Practical considerations

**Batching**: Embed documents in batches of 32–256 to amortize API overhead. For 100k documents at 500 tokens each, expect minutes to hours depending on provider and rate limits.

**Caching**: Hash each chunk's text and store its vector. Re-embedding unchanged content on every pipeline run wastes money.

**Model versioning**: Changing embedding models invalidates your entire index. Plan migrations: re-embed all documents, rebuild the index, run eval before cutover.

**Asymmetric retrieval**: Some models (e.g., E5, BGE) expect different prefixes for queries vs. documents — `"query: "` and `"passage: "`. Skipping prefixes degrades retrieval quality noticeably.

## Real-Life Example

A SaaS company builds an internal support bot over 12,000 Confluence pages.

**Setup:**
- Model: `text-embedding-3-small` (1536 dimensions, 8191 token context)
- Average page: 800 words → ~4 chunks of 200 words each → ~48,000 vectors
- Storage: 48,000 × 1536 × 4 bytes ≈ 295 MB of raw vectors (before index overhead)

**Query flow:**
1. User asks: *"Can I export audit logs to S3?"*
2. Query is embedded → vector `[0.023, -0.041, ...]`
3. Vector DB returns top 5 chunks from pages about "Compliance Export", "S3 Integration", and "Audit Trail API"
4. LLM synthesizes an answer citing those chunks

**Problem they hit:** Early on they used the same model for queries and documents but forgot the `query:` / `passage:` prefixes required by their open-source E5 model. Retrieval recall@5 was 42%. After adding prefixes and switching to a retrieval-tuned model, recall@5 jumped to 78%.

**Fine-tuning decision:** Their domain uses heavy acronyms (SOC2, RBAC, SCIM). They collected 2,000 query–relevant-chunk pairs from support tickets and fine-tuned a small embedding model. MRR improved another 12 points — worth it at their scale, not worth it for a 500-page wiki.

## Key Takeaways

- Embeddings turn text into vectors so you can search by **meaning**, not keywords.
- Choose models based on dimension, context length, language, and domain — not just leaderboard scores.
- **Normalize vectors** and use consistent similarity metrics (cosine vs. dot product) across index and query.
- Respect model-specific conventions (prefixes, input formatting).
- **Cache embeddings** and version them; changing models requires a full re-index.
- Evaluate retrieval quality (recall@k, MRR, nDCG) before worrying about generation quality.
- Embedding cost is usually negligible compared to LLM generation cost, but at millions of chunks it adds up — batch and cache aggressively.

## Common Mistakes

1. **Using generation models for embeddings** — Expensive, slow, and not optimized for similarity search. Use dedicated embedding endpoints.
2. **Ignoring token limits** — Chunking 2,000-token paragraphs into an 512-token model silently truncates; you lose the answer buried at the end.
3. **Mixing embedding models** — Indexing with Model A and querying with Model B produces meaningless similarity scores.
4. **Skipping evaluation** — Assuming "it found something" means "it found the right thing." Always measure recall on a labeled set.
5. **Not normalizing vectors** — If your DB assumes unit vectors but you store raw outputs, distance rankings break.
6. **Embedding boilerplate** — Headers, footers, and nav menus in every chunk pollute vectors. Strip templates before embedding.
7. **Treating all text equally** — Titles and headings carry more signal; consider prepending them to chunks or using hierarchical embeddings.

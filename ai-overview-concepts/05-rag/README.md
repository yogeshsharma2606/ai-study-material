# Chapter 05: RAG (Retrieval-Augmented Generation)

RAG connects large language models to external knowledge sources so answers are grounded in your data instead of model memory alone. This chapter covers the full pipeline: turning text into vectors, storing and searching them, chunking documents, retrieval strategies, and citing sources.

## Topics

| # | Topic | File |
|---|-------|------|
| 1 | Embeddings | [01-embeddings.md](./01-embeddings.md) |
| 2 | Vector Databases | [02-vector-databases.md](./02-vector-databases.md) |
| 3 | Chunking | [03-chunking.md](./03-chunking.md) |
| 4 | Retrieval Strategies | [04-retrieval-strategies.md](./04-retrieval-strategies.md) |
| 5 | Citations & Grounding | [05-citations-grounding.md](./05-citations-grounding.md) |

## How to Read This Chapter

1. Start with **embeddings** — everything downstream depends on vector quality.
2. Read **vector databases** to understand where and how vectors are stored and queried.
3. Study **chunking** before building any pipeline; bad chunks ruin good embeddings.
4. Learn **retrieval strategies** to improve recall and precision beyond naive top-k search.
5. Finish with **citations & grounding** to make outputs trustworthy and auditable.

## RAG Pipeline at a Glance

```
Documents → Chunk → Embed → Store in Vector DB
                                    ↓
User Query → Embed → Retrieve top-k chunks → Augment prompt → LLM → Answer + Citations
```

## Prerequisites

- Basic understanding of LLMs and prompts (Chapters 01–03)
- Familiarity with Python or any language used in your stack

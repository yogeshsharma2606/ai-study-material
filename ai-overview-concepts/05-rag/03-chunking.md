# Chunking

## What is it?

**Chunking** is the process of splitting documents into smaller segments before embedding and indexing. It is one of the highest-leverage decisions in a RAG pipeline: chunks are the atomic unit of retrieval. If the right information is split across chunk boundaries or buried inside oversized chunks, retrieval fails no matter how good your embedding model is.

### Why chunk at all?

Embedding models have **token limits** (512–8192 tokens). More importantly, large documents produce vague vectors that average over many topics — a 50-page PDF about "Company Policies" embeds into a vector that is similar to everything and specific about nothing.

Chunking aims to create segments that are:
- **Small enough** to be semantically focused
- **Large enough** to contain complete thoughts or answers
- **Overlapping** (optionally) so context isn't lost at boundaries

### Common chunking strategies

| Strategy | How it works | Best for |
|----------|--------------|----------|
| **Fixed-size** | Split every N tokens/chars with overlap | Simple baselines, uniform docs |
| **Recursive** | Split by `\n\n`, then `\n`, then `.`, then space | General text, markdown |
| **Semantic** | Use embeddings to find natural break points | Long narrative, varied structure |
| **Document-structure** | Split by headings, sections, HTML tags | Wiki, technical docs, legal |
| **Agentic** | LLM decides split points | Complex layouts, tables |

### Key parameters

- **Chunk size**: 256–512 tokens is a common starting point; code and tables often need larger (1024+)
- **Overlap**: 10–20% of chunk size (e.g., 50 tokens overlap on 500-token chunks) preserves sentences split at boundaries
- **Separators**: Respect markdown headers, HTML tags, and paragraph breaks before arbitrary character cuts

### Special content types

| Content | Chunking advice |
|---------|-----------------|
| **Tables** | Keep rows together; convert to markdown or JSON; don't split mid-row |
| **Code** | Split by function/class; include file path in metadata |
| **PDFs** | Extract text with layout awareness (Unstructured, Docling); watch for headers/footers |
| **Slides** | One chunk per slide or speaker notes block |
| **Chat logs** | Group by conversation turn or time window |

## Real-Life Example

A legal tech company indexed 8,000 court filings (avg. 40 pages each).

**Attempt 1 — Fixed 500-token chunks:**
- Recall@5 for case citation questions: 51%
- Problem: Statute references split across chunks ("§ 1983" in one chunk, explanation in the next)

**Attempt 2 — Structure-aware (by section heading):**
- Recall@5: 69%
- Problem: Some sections were 3,000 tokens (entire argument in one chunk diluted the vector)

**Attempt 3 — Hierarchical:**
- Parent chunks: section level (stored, not always retrieved)
- Child chunks: 400 tokens within each section, 80-token overlap
- Retrieval: search children, return parent context to LLM
- Recall@5: 84%

**Metadata added per chunk:** `case_id`, `section_title`, `page_range`, `filing_date` — enabled filtered search ("only 9th Circuit after 2020").

## Key Takeaways

- Chunking quality directly bounds retrieval quality — tune it before swapping embedding models.
- **Structure-aware** chunking beats blind fixed-size for most real documents.
- Use **overlap** to handle boundary effects; 10–20% is a solid default.
- **Parent-child / hierarchical** chunking gives precise search with rich context at generation time.
- Strip boilerplate (nav, copyright, repeated headers) before chunking.
- Store chunk metadata (`source`, `page`, `section`) for citations and debugging.
- Evaluate chunking strategies with the same labeled query set you'd use for retrieval eval.

## Common Mistakes

1. **One-size-fits-all chunk size** — Code needs different sizing than FAQ prose.
2. **Zero overlap** — Answers that span two chunks are never retrieved together.
3. **Chunking raw PDF text** — Extracted text without layout loses paragraph structure and produces garbage splits.
4. **Embedding empty or tiny chunks** — "Page 3 of 47" chunks add noise; set minimum chunk size.
5. **Ignoring tables and lists** — Naive splitting breaks markdown tables into unreadable fragments.
6. **Not versioning chunk strategy** — Changing chunk size requires full re-embed and re-index; document what you used.
7. **Huge chunks "for more context"** — A 4,000-token chunk embeds poorly; give context at prompt time, not index time.

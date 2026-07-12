# Module 5 — Context and Tokens

## 1. TL;DR

The **context window** is the maximum tokens a model can process in one request (input + output combined). **Token counting** is essential for cost estimation, chunking decisions, and avoiding silent truncation. **Overflow** happens when your prompt exceeds the limit — the API may truncate or reject. **Sliding window** and **summarization** strategies fit long conversations into a fixed budget. **Context caching** (where supported) stores repeated prefix tokens to reduce cost and latency on subsequent calls with the same system prompt or documents.

If you ignore token math, your lawyer-grade 500-page doc pipeline will fail silently or bankrupt your API budget.

---

## 2. Concept

### Context window anatomy

One API call's budget:

```
[ system instructions | few-shot examples | RAG chunks | chat history | user message ] → [ model output ]
|<--------------------------- INPUT ----------------------------------------->|  |<- OUTPUT ->|
|<--------------------------- TOTAL CONTEXT WINDOW ----------------------------->|
```

For `gemini-2.0-flash`, input context is large (~1M tokens) but you still pay per token and attention degrades on huge inputs. **Fitting ≠ using wisely.**

### Token counting

| Method | Accuracy | When |
|--------|----------|------|
| `chars / 4` heuristic | ±20% | Quick estimates (used in `internal/chunk`) |
| `CountTokens` API | Exact | Production budgeting |
| Tokenizer library | Exact | Offline batch planning |

Code and JSON tokenize denser than prose. A "400 character" chunk is not 100 tokens — measure.

### Overflow modes

| Behavior | Provider handling |
|----------|-------------------|
| **Hard reject** | 400 error, request fails |
| **Silent truncate** | Oldest/middle tokens dropped — dangerous |
| **Client-side chunk** | You split; model never sees overflow |

Always check total before sending. Lab 04 prints exceed/fit decisions.

### Sliding window (chat memory)

Keep last N turns or last M tokens of history. Drop the middle, keep system + recent messages.

```
[System] [Summary of turns 1-20] [Turn 21] [Turn 22] [User new]
```

Lab 07 implements **compressIfNeeded**: when history exceeds ~6000 tokens, summarize middle turns into bullets, keep system + last 2 exchanges.

### Context caching

When the same long prefix repeats across requests (system prompt, handbook, code repo), **cached content** APIs store that prefix server-side. Subsequent calls reference the cache — pay reduced rate on cached input tokens, faster time-to-first-token.

Use when:
- Same 50-page doc queried 1000×/day
- Stable system prompt + RAG corpus per tenant

Skip when:
- Prefix changes every request
- One-off analysis

Check current Gemini caching docs for minimum token thresholds and TTL.

---

## 3. How It Really Works

```mermaid
flowchart TB
    DOC[500-page document]
    COUNT[Count tokens]
    FIT{Fits in budget<br/>minus reserve?}

    subgraph SingleShot["Single-shot path"]
        FULL[Send full doc + question]
    end

    subgraph Chunked["Chunked / RAG path"]
        CHUNK[Split into chunks<br/>400-800 tokens overlap]
        RETRIEVE[Retrieve top-k relevant]
        PROMPT[Prompt = system + chunks + question]
    end

    subgraph Chat["Long conversation path"]
        HISTORY[Append each turn]
        CHECK{Over threshold?}
        SUMMARIZE[Summarize old turns]
        WINDOW[Sliding window]
    end

    DOC --> COUNT
    COUNT --> FIT
    FIT -->|Yes| FULL
    FIT -->|No| CHUNK
    CHUNK --> RETRIEVE
    RETRIEVE --> PROMPT

    HISTORY --> CHECK
    CHECK -->|No| WINDOW
    CHECK -->|Yes| SUMMARIZE
    SUMMARIZE --> WINDOW
```

---

## 4. Why / When / Trade-offs

### Why token budgeting matters

| Impact | Consequence of ignoring |
|--------|------------------------|
| **Cost** | 500-page doc × 100 users = $$$ |
| **Quality** | Needle-in-haystack — answer buried in noise |
| **Reliability** | Truncation drops your instructions |
| **Latency** | Linear-ish growth with input size |

### When single-shot long context

- One-time doc Q&A, entire doc must be considered holistically
- Cross-references span entire document
- Budget allows and latency acceptable

### When chunk + retrieve

- Doc exceeds ~50% of usable budget
- Only sections relevant per question
- Doc updated frequently (re-embed changed chunks only)

### Trade-offs

| Long context | RAG + small context |
|--------------|---------------------|
| Simpler architecture | Extra vector infra |
| Higher per-request cost | Retrieve only relevant |
| Lost-in-the-middle risk | May miss cross-chunk links |
| No embedding step | Chunking tuning required |

---

## 5. Real-Life Scenario

**Company:** Hart & Vale LLP — employment litigation.

**Task:** Associate asks questions against a **512-page** discovery packet (emails, depositions, exhibits). ~380,000 tokens estimated.

**Model:** `gemini-2.0-flash` (~1M input — technically fits).

**V1 — dump everything:**
```go
prompt := fullDocument + "\n\nQuestion: Who knew about the merger before announcement?"
```
Problems:
- Input cost: $X per query × 40 associates × 20 queries/day
- Latency: 45+ seconds time-to-first-token
- Quality: model cites Exhibit 12 when answer was in Exhibit 91 (lost in the middle)
- One rogue paste of privileged memo without redaction — entire doc in log

**V2 — smart pipeline:**

1. **Preprocess:** OCR → clean text → chunk by paragraph, 600 tokens, 100 overlap
2. **Metadata:** `chunk_id`, `page`, `exhibit`, `doc_type`, `date`
3. **Embed + store** in Qdrant per case
4. **Per query:** embed question → top-8 chunks (~5k tokens) + metadata headers
5. **Prompt:**
   ```
   You are a litigation research assistant. Cite exhibit and page.
   Use ONLY provided excerpts. If insufficient, say so.

   [chunk excerpts with headers]

   Question: ...
   ```
6. **Reserve 2000 tokens** for system + answer
7. **Cache** stable exhibit index as cached prefix (same case, many queries)

**Results:**
- Latency: 3–8 seconds
- Cost: ~85% reduction vs full dump
- Accuracy: citations match real exhibits (human verified sample)
- Partner review: associates get draft memos, not raw model trust

**Edge case:** "Timeline of all communications Q1 2024" — retrieval misses global view. **Fix:** dedicated summarization job precomputes timeline chunk, tagged `doc_type=timeline_summary`.

---

## 6. Gotchas & Failure Modes

| Gotcha | Symptom | Fix |
|--------|---------|-----|
| Chars ≠ tokens | Unexpected overflow | Use CountTokens API |
| No output reserve | Answer truncated mid-sentence | `MaxOutputTokens` + budget reserve |
| Huge chat history | Slow, expensive, confused model | Summarize + sliding window |
| Ignoring middle content | Wrong answers from long prompts | RAG or hierarchical summarize |
| Re-embedding unchanged docs | Wasted compute | Content-hash versioning |
| Cache stale content | Old policy answers | TTL + invalidate on update |

**Failure mode — "it fit so it worked":** 900k-token input technically under 1M limit but model ignores instructions buried at token 50k. Measure quality, not just fit.

---

## 7. Interview Q&A

**Q: What is a context window?**

A: Maximum tokens processable in one request — input plus output. Exceeding it causes rejection or truncation depending on provider.

*Follow-up: Does a 1M window mean you should use 1M?*
No — cost, latency, and lost-in-the-middle effects argue for retrieval and summarization.

---

**Q: How do you handle a document larger than the context window?**

A: Chunk the document, embed chunks, retrieve top-k per query, send only relevant chunks with the question. Optionally hierarchical summarization for global questions.

---

**Q: Explain sliding window vs summarization for chat.**

A: Sliding window drops old turns — simple but loses detail. Summarization compresses old turns into bullets — preserves gist, adds summarization cost/latency. Often combine both.

---

**Q: What is context caching and when is it worth it?**

A: Server-side storage of repeated long prefixes. Worth it for high QPS with identical system docs; not for one-off or constantly changing prompts.

---

## 8. Try It

**Labs:**
- [04-chunking](../labs/04-chunking/) — token budget calculator + chunk strategies
- [07-chat-memory](../labs/07-chat-memory/) — history compression when threshold exceeded

Chunking snippet:

```go
text, _ := os.ReadFile("sample-policy.txt")
total := chunk.EstimateTokens(string(text))
budget := 1_000_000 - 2000 // reserve for system + output

if total > budget {
    chunks := chunk.BySize(string(text), 400, 50)
    fmt.Printf("Need %d chunks\n", len(chunks))
}
```

Chat memory snippet:

```go
history = append(history, genai.NewContentFromText(userLine, genai.RoleUser))
history = compressIfNeeded(ctx, client, history) // summarize if > 6000 tokens
resp, _ := client.Generate(ctx, history, cfg)
```

Run both labs from repo root after `GEMINI_API_KEY` is set.

---

## 9. Further Reading

- [Understand and count tokens](https://ai.google.dev/gemini-api/docs/tokens)
- [Models — context limits](https://ai.google.dev/gemini-api/docs/models/gemini)
- [Context caching](https://ai.google.dev/gemini-api/docs/caching)
- [Long context guide](https://ai.google.dev/gemini-api/docs/long-context)

# Context Window

## What is it?

The **context window** is the maximum number of tokens the model can process in a **single forward pass**—typically counting **input tokens + output tokens** together. It is the model's working memory for one request, not durable storage across sessions.

If your prompt is 120k tokens and the window is 128k, you have at most ~8k tokens left for the model's answer before truncation or failure. Exceeding the limit forces the provider to reject the request, truncate input (often from the middle or start—**never assume** without reading docs), or require a model with a larger window.

### Why limits exist

1. **Attention cost** — Compute and memory grow with sequence length; long windows are expensive to serve
2. **Training distribution** — Models see mostly shorter sequences in training; extreme lengths may degrade quality even when technically supported
3. **Hardware batching** — Serving infrastructure allocates KV-cache per token; long contexts reduce throughput

### Nominal vs effective context

Advertised windows (8k, 32k, 128k, 1M+) are **upper bounds**. **Effective** usable context is lower after:

- System instructions and safety overhead
- Tool definitions and JSON schemas
- Chat history in multi-turn APIs
- Retrieved RAG chunks and citations
- Reserved **output** token budget

Rule of thumb: plan **70–80%** of the window for input if you need a long answer; measure with the real tokenizer.

### The "lost in the middle" problem

Research and production experience show models often **under-weight information in the middle** of very long prompts. Critical facts placed:

- At the **beginning** (system role, instructions) — usually strong influence
- At the **end** (recency, near the question) — often strong influence
- In the **middle** of a 100-page paste — frequently missed or conflated

This is not a bug you can prompt away entirely; it is an attention and training artifact. Design prompts and retrieval accordingly.

### Strategies for long material

**1. Chunking (map-reduce)**

- Split document into overlapping or logical sections
- Summarize or extract per chunk
- Merge intermediate results in a final pass
- Pros: fits any window; parallelizable. Cons: cross-chunk references may break

**2. Retrieval-augmented generation (RAG)**

- Embed chunks in a vector database
- Retrieve top-k relevant passages for the query only
- Inject retrieved text near the user question
- Pros: scales to corpora larger than any window. Cons: retrieval quality becomes the bottleneck

**3. Hierarchical summarization**

- Maintain rolling summaries of older conversation turns
- Keep verbatim only recent turns + summary of history
- Pros: long chat sessions. Cons: summary loss over many compactions

**4. Long-context models**

- Use models explicitly marketed for 128k–1M tokens when holistic reasoning over full docs is required
- Still apply RAG when corpus >> window
- Pros: simpler pipeline for medium docs. Cons: cost, latency, middle-focus issues may persist

**5. External memory / tool use**

- Store facts in a database; model calls tools to fetch records by ID
- Pros: authoritative data, unlimited store. Cons: orchestration complexity

### Multi-turn conversations and context

Each API call usually resends **full history** (or a managed cache). Token count grows linearly with turns. Without pruning:

- Turn 50 may evict turn 1 silently when limits hit
- Costs explode

Patterns: sliding window of last N turns, summarization checkpoint every M turns, or server-side session store with selective injection.

### Gemini-specific notes

- Model families differ: Flash vs Pro vs long-context variants—check current `models.list` documentation
- **Context caching** (when available) reduces cost/latency for repeated long prefixes (e.g., same system prompt + document corpus)
- Count tokens with `countTokens` before large batch jobs

## Real-Life Example

Legal contract review platform:

**Initial design (failed):** Upload 200-page merger agreement; single prompt "list all change-of-control clauses."

- Token count: ~180k input
- Model window: 128k
- Request fails or truncates without clear user feedback

**Revised design:**

1. Parse PDF into clause-indexed segments (~2–4k tokens each)
2. Embedding index over segments
3. User question → retrieve top 15 segments (~30k tokens)
4. Place **retrieved segments after** instructions, **user question last**
5. Reserve `maxOutputTokens: 4096`
6. Model cites segment IDs; UI links to source text

Accuracy improves; cost drops 80% versus attempting full-document single shot on a long-context model. For a minority of queries requiring cross-clause synthesis, a second pass merges only the retrieved subsets.

**Monitoring:** Dashboard tracks `input_token_count`, truncation flags, and user-reported "missed clause" rate by document length quartile.

## Key Takeaways

- Context window = hard cap on tokens per request (input + output)
- Effective space is less than the marketed maximum; always reserve output headroom
- Long prompts suffer middle-attention weakness; structure and RAG beat naive paste
- Multi-turn chats accumulate tokens—implement pruning or summarization
- Measure with real tokenizers; do not ship on word-count guesses

## Common Mistakes

- **Filling the entire window with input** — Leaves zero room for answers; always cap input below window minus expected output
- **Pasting full wikis "because the model supports 1M tokens"** — Latency, cost, and retrieval quality often make RAG superior
- **Assuming truncation strategy** — Middle-drop vs head-drop changes behavior; read provider behavior and test
- **No cross-session memory plan** — Users expect "remember what I said yesterday"; APIs do not unless you persist and reinject
- **Ignoring chat template overhead** — Role markers and metadata consume tokens invisibly
- **Single-shot synthesis on chunked docs without overlap** — Entities split across chunk boundaries disappear; use overlap or entity-aware splitting

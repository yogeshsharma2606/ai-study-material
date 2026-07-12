# Module 7 — RAG

## 1. TL;DR

**Retrieval-Augmented Generation (RAG)** grounds LLM answers in your private data. Pipeline: **ingest** documents → **chunk** → **embed** → **store** in a **vector DB** (this repo uses **Qdrant**) → at query time **retrieve** top-k chunks → **inject** into prompt → **generate** answer with **citations**.

**Hybrid search** combines vector similarity with keyword (BM25) scores for SKU codes, acronyms, and exact phrases. **Citations** tie each claim to a chunk ID so users and auditors verify sources.

RAG does not eliminate hallucination — it reduces it when retrieval is good and prompts enforce grounding.

---

## 2. Concept

### Full RAG pipeline stages

| Stage | Responsibility |
|-------|----------------|
| **1. Load** | PDF, HTML, DB export → plain text |
| **2. Clean** | Strip boilerplate, normalize whitespace |
| **3. Chunk** | Size + overlap + metadata |
| **4. Embed** | `text-embedding-004` per chunk |
| **5. Index** | Upsert to Qdrant with payload (text, source, page) |
| **6. Retrieve** | Embed query → ANN search → optional hybrid re-rank |
| **7. Augment** | Build prompt: system rules + chunks + question |
| **8. Generate** | LLM with low temperature |
| **9. Cite** | Model references chunk IDs; UI shows sources |

### Vector DB — Qdrant

Qdrant stores vectors + metadata (payload). Start locally:

```bash
docker compose up -d   # repo root — exposes 6333, 6334
```

| Concept | Qdrant term |
|---------|-------------|
| Collection | Named index (e.g. `hr_handbook`) |
| Point | One vector + payload |
| Payload | JSON metadata filtered at query time |
| HNSW | Default ANN index |

Go client: `github.com/qdrant/go-client` (see lab 10-vector-db).

### Citations

Prompt pattern:

```
Use ONLY the context below. Cite chunk IDs in brackets, e.g. [chunk-2].
If the answer is not in the context, say "I don't know."

Context:
[chunk-0] Parental leave: 12 weeks paid for primary caregivers...
[chunk-1] MFA must be enrolled within 14 days...

Question: How many weeks of parental leave?
```

Expected: "Primary caregivers receive 12 weeks paid parental leave [chunk-0]."

**Why cite:** Trust, audit, debugging bad retrieval.

### Hybrid search

```
final_score = α * vector_score + (1-α) * bm25_score
```

Or **Reciprocal Rank Fusion (RRF)** — merge ranked lists without normalizing scores.

Use hybrid when:
- Users search product codes, legal citations, ticket IDs
- Pure vector misses exact token matches

---

## 3. How It Really Works

```mermaid
flowchart TB
    subgraph Offline["Offline / on document update"]
        D[HR Handbook PDF]
        C[Chunk + metadata]
        E[Embed chunks]
        QD[(Qdrant)]
        D --> C --> E --> QD
    end

    subgraph Online["Online / per user question"]
        U[User: PTO rollover?]
        EQ[Embed question]
        RET[Retrieve top-k<br/>+ optional BM25 hybrid]
        PROMPT[Build grounded prompt]
        GEM[Gemini generate]
        ANS[Answer + citations]
        U --> EQ --> RET
        QD --> RET
        RET --> PROMPT --> GEM --> ANS
    end
```

**Failure point:** Bad retrieval → right model, wrong answer. Evaluate retrieval separately from generation.

---

## 4. Why / When / Trade-offs

### Why RAG vs fine-tuning

| RAG | Fine-tuning |
|-----|-------------|
| Update docs → re-embed | Update docs → retrain |
| Citations natural | Citations harder |
| Works day one | Needs dataset + pipeline |
| Retrieval can fail visibly | Model absorbs stale facts |

### When RAG is the right pattern

- Internal knowledge bases (HR, IT, legal)
- Customer support over product docs
- Codebase Q&A with file path citations
- Any time answers must reflect *your* current data

### When RAG is NOT enough

- Real-time data (stock prices) → API tools
- Complex multi-hop reasoning across 50 docs → agent + multiple retrieval steps
- Strict schema output → validate in code regardless

### Trade-offs

| More chunks (k=10) | Fewer chunks (k=3) |
|--------------------|-------------------|
| Better recall | Less noise |
| Higher token cost | May miss relevant passage |
| Context dilution | Cheaper, faster |

---

## 5. Real-Life Scenario

**Company:** ACME Corp — 85-page HR handbook, updated quarterly.

**Bot goal:** Employees ask benefits questions in Slack; answers must be accurate and cite handbook sections.

**Architecture:**

1. **Ingest:** On handbook publish, CI job chunks PDF → embeds → upserts Qdrant `hr_handbook_v2025q2`
2. **Alias:** `hr_handbook` → latest collection; old kept 90 days for audit
3. **Slack bot** receives question
4. **Retrieve** top-4 chunks, filter `doc_version=2025q2`
5. **Prompt** with citation rules, temperature 0.1
6. **Post** answer + "Sources: Section 4.2 PTO, Section 7.1 Remote Work" with links

**Query:** "Can I roll over unused vacation?"

**Retrieved chunks:**
- `[chunk-12]` PTO: 15 days/year, rollover max 5 days
- `[chunk-13]` PTO forfeiture on termination

**Answer:** "You may roll over up to 5 unused PTO days per year [chunk-12]. Unused days beyond that do not roll over unless stated in your state addendum."

**Incident:** Employee asks about **parental leave in California**. Handbook silent; CA addendum PDF not yet ingested. Model says "I don't know based on the handbook." **Correct behavior** — better than inventing 8 weeks.

**Fix:** Ingest state addenda as separate collection; router classifies question jurisdiction.

**Hybrid win:** Query "401k match" — keyword match on "401(k)" boosts chunk with immediate vesting detail.

---

## 6. Gotchas & Failure Modes

| Gotcha | Symptom | Fix |
|--------|---------|-----|
| Bad chunk boundaries | Half a policy retrieved | Paragraph chunking + overlap |
| Stale index | Old PTO policy cited | Version collections, TTL |
| k too low | Right doc not retrieved | Increase k, hybrid, re-rank |
| k too high | Conflicting chunks confuse model | Re-rank, metadata filters |
| No "I don't know" rule | Fabrication continues | System prompt + eval set |
| Ignoring retrieval metrics | Tuning blind | MRR, hit@k on golden questions |
| Same embed for Q and A asymmetry | Suboptimal match | Some models offer query-specific embedding types |

**Failure mode — "garbage in, gospel out":** Wrong chunk retrieved with high score → model cites it confidently. **Fix:** human review sample, chunk quality checks, hybrid search.

**Failure mode — no auth on vector DB:** Competitor scrapes your indexed handbook. **Fix:** network isolation, API keys, per-tenant collections.

---

## 7. Interview Q&A

**Q: Explain the RAG pipeline end-to-end.**

A: Chunk documents, embed, store in vector DB. At query time embed question, retrieve similar chunks, inject into prompt, generate with citation instructions, return answer with sources.

*Follow-up: Where do most production RAG systems fail?*
Retrieval — wrong or missing chunks. Measure retrieval and generation separately.

---

**Q: Why use a vector database instead of in-memory search?**

A: ANN indexes (HNSW), persistence, metadata filtering, horizontal scale. In-memory brute force OK only for small corpora.

---

**Q: What is hybrid search and why?**

A: Combines vector similarity with keyword scoring. Vectors handle paraphrase; keywords handle exact codes and rare tokens.

---

**Q: How do citations help?**

A: Users verify claims, auditors trace decisions, engineers debug retrieval by checking which chunk was cited.

*Follow-up: How prevent citing chunks that weren't retrieved?*
Post-validate: every `[chunk-N]` in output must exist in retrieved set; strip or reject otherwise.

---

**Q: RAG vs long context — when choose which?**

A: RAG for large dynamic corpora and cost control. Long context for single-doc deep analysis when cross-chunk reasoning dominates and budget allows. Often combine: RAG to narrow + long context within selected docs.

---

## 8. Try It

**Labs:**
- [05-rag](../labs/05-rag/) — in-memory RAG with grounded vs ungrounded comparison
- [10-vector-db](../labs/10-vector-db/) — Qdrant persistence + hybrid patterns

Start Qdrant:

```bash
docker compose up -d
```

RAG core (from lab 05):

```go
store := vector.NewStore()
chunks := chunk.ByParagraph(handbook, 400)
// ... upsert with embeddings ...
hits, _ := store.SearchText(ctx, client, question, 2, nil)

ragPrompt := fmt.Sprintf(`Use ONLY the context below. Cite chunk IDs.
If unknown, say "I don't know."

Context:
%s

Question: %s`, formatHits(hits), question)

answer, _ := client.GenerateText(ctx, ragPrompt, lowTemp)
```

Run lab 05 first without Docker; lab 10 adds Qdrant durability and production patterns.

---

## 9. Further Reading

- [RAG with Gemini](https://ai.google.dev/gemini-api/docs/rag)
- [Embeddings](https://ai.google.dev/gemini-api/docs/embeddings)
- [Prompt design strategies](https://ai.google.dev/gemini-api/docs/prompting-strategies)
- [Models](https://ai.google.dev/gemini-api/docs/models/gemini)

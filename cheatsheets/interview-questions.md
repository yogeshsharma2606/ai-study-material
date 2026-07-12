# GenAI Interview Question Bank

~70 questions with concise model answers and the **follow-up** an interviewer usually asks. Grouped by topic. Practice saying the answer out loud in 30–60 seconds. Links point to the module with the full treatment.

Legend: **Q:** question · **A:** model answer · **↳** likely follow-up.

---

## Foundations ([M1](../modules/01-ai-mental-model.md), [M3](../modules/03-gemini-api-fundamentals.md))

**Q1. What is the difference between AI, ML, DL, and GenAI?**
**A:** AI is the broad goal of machine intelligence. ML learns patterns from data instead of hand-coded rules. DL uses deep neural networks for complex perception tasks. GenAI *creates* new content (text, images, code) rather than only classifying or predicting.
↳ *Where do LLMs fit?* GenAI specialized for language — next-token predictors trained on large text corpora.

**Q2. When should you NOT use an LLM?**
**A:** When you need exact arithmetic, guaranteed compliance wording, sub-10ms latency at scale, or decisions on structured tabular data with known features. Use rules engines, traditional ML, or deterministic code instead.
↳ *Example?* Payment fee calculation — use `decimal`, not a prompt.

**Q3. What does an LLM actually do at inference time?**
**A:** It predicts the next token given all prior tokens, repeatedly, until a stop condition. It does not query a database of facts; it generates statistically likely continuations.
↳ *So how can it answer factual questions?* Training memorized patterns; RAG or tools ground it in verified data.

**Q4. How do you authenticate to the Gemini API from Go?**
**A:** Set `GEMINI_API_KEY` from Google AI Studio, load via `.env`, create a `genai.Client` with `BackendGeminiAPI`. Never commit keys; use secrets managers in production.
↳ *What about GCP Vertex?* Different backend and IAM auth — this repo uses the consumer Gemini API.

**Q5. What is the difference between `GenerateContent` and `GenerateContentStream`?**
**A:** Same model call; streaming yields partial responses as tokens arrive — better perceived latency for chat UIs. Non-streaming is simpler for batch jobs and JSON parsing.
↳ *Any trade-off?* Streaming complicates error handling mid-response and token counting.

**Q6. How do you handle rate limits (429) in production?**
**A:** Exponential backoff with jitter, request queuing, smaller batch embeds, and quota monitoring. The repo's `internal/gemini` client retries 3× on 429/5xx.
↳ *Client-side only enough?* Add circuit breakers and multi-region keys only if policy allows.

**Q7. What models does this study guide default to?**
**A:** `gemini-2.0-flash` for generation, `text-embedding-004` for embeddings. Pin model IDs in config — do not rely on implicit defaults across deploys.
↳ *Why flash?* Speed/cost balance for learning and most production Q&A patterns.

---

## How LLMs Work ([M2](../modules/02-how-llms-work.md))

**Q8. What is a token?**
**A:** The model's atomic input/output unit — a word piece, not always a whole word. "kubernetes" might be one token; "unhappiness" might split. Billing and context limits are counted in tokens.
↳ *Rule of thumb for English?* ~4 characters per token; always measure for critical paths.

**Q9. What is attention?**
**A:** A mechanism letting each token weigh relevance of other tokens in the sequence. Transformers use self-attention to capture long-range dependencies — why "it" can refer to a noun many words back.
↳ *Do you need the math?* Senior interviews want intuition; engineers implement via API, not matrices.

**Q10. What is the difference between parameters and context window?**
**A:** Parameters are fixed at training time (model capacity). Context window is runtime — how many tokens the model can attend to in one forward pass. A 7B and 70B model can share the same context limit.
↳ *Which limits RAG design?* Context window — it caps retrieved chunks + history + output.

**Q11. Pre-training vs fine-tuning vs inference?**
**A:** Pre-training learns general language from massive text. Fine-tuning (or instruction tuning) adapts behavior on smaller curated data. Inference is what your app does — prompt in, completion out.
↳ *When fine-tune vs RAG?* RAG for changing knowledge; fine-tune for style/format/tool-use at scale.

**Q12. What are system vs user vs model roles?**
**A:** System sets persistent behavior constraints; user is the human request; model (assistant) is prior model turns in multi-turn chat. Separation helps injection defense and caching.
↳ *Gemini specifics?* Often fold system into first user turn or use `SystemInstruction` in config — check current SDK.

---

## Embeddings ([M6](../modules/06-embeddings-semantic-search.md), [Lab 03](../labs/03-embeddings/))

**Q13. What is an embedding?**
**A:** A fixed-length dense vector (e.g. 768 floats) representing semantic meaning of text. Similar meanings map to nearby vectors in high-dimensional space.
↳ *What is it NOT?* Not keyword matching; not human-readable; not unique per document (paraphrases cluster).

**Q14. How does semantic search differ from keyword search?**
**A:** Keyword search matches literal terms (BM25, inverted index). Semantic search matches meaning — "MFA reset" can rank "two-factor authentication enrollment" highly without shared words.
↳ *When add keywords?* Hybrid search when SKUs, legal citations, or exact codes matter.

**Q15. What is cosine similarity and why use it?**
**A:** Measures the angle between two vectors: dot product divided by product of magnitudes. Range −1 to 1; 1 means same direction. Common for normalized embedding comparisons.
↳ *Euclidean distance instead?* Equivalent ranking for normalized vectors; cosine is scale-invariant.

**Q16. Must query and document use the same embedding model?**
**A:** Yes — always. Mixing models (e.g. `text-embedding-004` index with a different query model) breaks geometry; scores become meaningless.
↳ *Model upgrade path?* Re-embed entire corpus; blue/green collection swap.

**Q17. What does EmbedContent return in the Go SDK?**
**A:** `[][]float32` — one vector per input `Content`. This repo wraps it in `client.Embed` and `client.EmbedBatch` using `text-embedding-004`.
↳ *Batch vs single?* Batch reduces API round-trips when indexing many chunks.

**Q18. Why might "password reset" and "forgot login" score high together?**
**A:** Embeddings capture semantic neighborhood — training placed similar intent phrases close together even without lexical overlap.
↳ *Failure case?* Rare domain jargon with no training signal may embed poorly — add few-shot examples or fine-tune.

**Q19. What embedding dimension does `text-embedding-004` use?**
**A:** 768 dimensions per vector in this guide's defaults. Dimension is model-specific — your vector DB collection must match.
↳ *Higher dim always better?* Not necessarily — quality and task fit matter more than raw size.

**Q20. How do you evaluate embedding quality?**
**A:** Build a labeled set of (query, relevant_doc) pairs; measure MRR, recall@k, nDCG on retrieval. A/B in production on downstream answer correctness.
↳ *Quick sanity check?* Hand-pick 10 queries; inspect top-5 chunks manually (Lab 03).

**Q21. Should you normalize embeddings before storage?**
**A:** Depends on metric. Cosine similarity on unnormalized vectors still works via dot product / norms. Some indexes expect normalized vectors — follow DB docs (Qdrant cosine handles both in most setups).
↳ *When normalize explicitly?* When using dot product index configured for unit vectors.

**Q22. What is the cost model for embeddings?**
**A:** Charged per input token (or per request depending on pricing tier). Indexing 1M chunks once, then cheap queries — amortize ingest, watch re-index frequency.
↳ *Optimization?* Cache query embeddings for repeated questions; batch ingest.

---

## Vector Databases ([M7](../modules/07-rag.md), [Lab 10](../labs/10-vector-db/))

**Q23. Why not store embeddings in PostgreSQL alone?**
**A:** You can (pgvector) for small scale. Dedicated vector DBs (Qdrant, Pinecone, Weaviate) optimize approximate nearest neighbor (ANN) search, filtering, and horizontal scaling at millions+ vectors.
↳ *When is pgvector enough?* <100k vectors, team already on Postgres, latency tolerance ~50ms.

**Q24. What is ANN search?**
**A:** Approximate Nearest Neighbor — trades perfect recall for speed using indexes like HNSW. Returns *likely* top-k neighbors in milliseconds instead of brute-force O(n).
↳ *Parameter to tune?* `ef_construct`, `m` in HNSW — higher = better recall, more memory.

**Q25. What metadata should you store with each vector?**
**A:** Source doc ID, chunk index, title, URL, `doc_version`, ACL/tenant ID, raw text (or pointer), ingest timestamp. Enables filtering, citations, and access control.
↳ *Store full text in DB?* Common pattern — avoids second lookup; watch payload size limits.

**Q26. What is a collection in Qdrant?**
**A:** A named index with defined vector size and distance metric (cosine, dot, euclidean). All points in a collection share dimensionality.
↳ *Multi-tenant?* Separate collections per tenant or payload filter on `tenant_id`.

**Q27. How does payload filtering work?**
**A:** Search within vectors matching metadata predicates (e.g. `department == "HR"`). Critical for security — never rely on post-filter alone if ACL is strict; filter at index query.
↳ *Performance impact?* Filtered HNSW still faster than scanning all docs in app memory.

**Q28. In-memory store vs Qdrant (Lab 05 vs Lab 10)?**
**A:** Lab 05 `vector.NewStore()` is brute-force cosine in Go — fine for demos and <1k chunks. Lab 10 Qdrant persists vectors, scales ANN search, survives process restarts.
↳ *Migration path?* Same embed pipeline; swap storage backend behind an interface.

**Q29. How do you update a document in the index?**
**A:** Delete old chunk IDs (or entire doc prefix), re-chunk updated text, re-embed, upsert new points. Event-driven on publish webhooks.
↳ *Zero downtime?* Dual-write to new collection version, alias swap when complete.

**Q30. What distance metric should you use with Gemini embeddings?**
**A:** Cosine similarity is the standard pairing for semantic text embeddings. Configure Qdrant collection with `Cosine` distance.
↳ *Dot product equivalent?* For normalized vectors, ranking matches cosine.

---

## Context Window ([M5](../modules/05-context-and-tokens.md), [Lab 04](../labs/04-chunking/), [Lab 07](../labs/07-chat-memory/))

**Q31. What is the context window?**
**A:** Maximum tokens the model can process in one request — input (prompt + history + RAG) plus output. Exceeding it causes truncation or API errors.
↳ *gemini-2.0-flash limit?* Check current docs — often 1M tokens theoretical; practical limits are cost and latency.

**Q32. How do you budget tokens in a RAG pipeline?**
**A:** Reserve output tokens first, then allocate remaining budget to system prompt, retrieved chunks (top-k), conversation history, and user question. Measure, do not guess.
↳ *Formula?* `input_budget = context_limit - max_output - safety_margin`.

**Q33. What happens when you exceed the context window?**
**A:** API may reject the request, or silently truncate oldest/middle content depending on platform — unpredictable behavior and lost instructions.
↳ *How detect?* Log token counts; watch for missing system prompt in echoed requests.

**Q34. What is chunking and why is it necessary?**
**A:** Splitting large documents into smaller segments (400–800 tokens) that fit retrieval budget and embedding limits. Whole PDFs rarely embed or retrieve well as one vector.
↳ *Overlap?* 50–100 token overlap prevents facts split across boundaries.

**Q35. Fixed-size vs semantic chunking?**
**A:** Fixed (by tokens/chars) is simple and predictable. Semantic (by paragraph, heading, section) preserves meaning boundaries — this repo uses `chunk.ByParagraph`.
↳ *Best practice?* Structure-aware chunking for markdown/HTML; fixed for plain logs.

**Q36. How do you manage long chat history?**
**A:** Sliding window (drop oldest turns), summarization of prior context, or external memory store with retrieval. Lab 07 demonstrates sliding window.
↳ *What gets lost?* References to entities only mentioned in truncated turns — summarize or retrieve.

**Q37. Should static system prompts count against budget?**
**A:** Yes — every token in the request counts. Some platforms offer prompt caching for repeated system text — reduces cost/latency when available.
↳ *Optimization?* Shorten system prompt; move examples to retrieval not inline.

**Q38. Input tokens vs output tokens — billing difference?**
**A:** Both are metered; output often costs more per token. Long CoT chains inflate output cost dramatically.
↳ *Control lever?* `MaxOutputTokens` hard cap.

---

## Temperature ([M2](../modules/02-how-llms-work.md), [Lab 01](../labs/01-text-generation/))

**Q39. What does temperature control?**
**A:** Sampling randomness when choosing the next token. Low temperature sharpens the probability distribution (more deterministic); high temperature flattens it (more diverse/creative).
↳ *Mathematical intuition?* Divides logits before softmax — higher T = more uniform sampling.

**Q40. What temperature for factual RAG answers?**
**A:** 0.0–0.3. You want faithful extraction from context, not creative paraphrase that drifts from source.
↳ *0.0 still varies?* Minor nondeterminism possible on some platforms — pin model version for audits.

**Q41. What temperature for creative writing?**
**A:** 0.8–1.2. Marketing copy, brainstorming, variant generation benefit from diversity.
↳ *Downside?* Hallucination risk and inconsistent brand voice — add human review.

**Q42. What happens at temperature 0.0 in Lab 01?**
**A:** Repeated runs produce identical or near-identical taglines — the model picks the highest-probability tokens each step.
↳ *Use case?* Classification, JSON extraction, regression tests.

**Q43. Temperature vs top-p (nucleus sampling)?**
**A:** Temperature scales all logits. Top-p samples from the smallest set of tokens whose cumulative probability ≥ p. Often tuned together; start with temperature alone.
↳ *Which interviewers care about?* Know both exist; temperature is the primary knob in this repo.

**Q44. Why does JSON generation fail at high temperature?**
**A:** Creative sampling inserts invalid syntax, extra prose, or schema violations. Use temperature 0 + `ResponseSchema` + MIME type `application/json`.
↳ *Recovery?* Retry with repair prompt or parse with fallback extractor.

**Q45. If `cfg` is nil in `GenerateText`, what temperature applies?**
**A:** API/model default — often ~1.0. Always pass explicit config in production factual paths.
↳ *Bug pattern?* Developer thinks they set 0.2 but passed nil — outputs feel random.

---

## Hallucination ([M2](../modules/02-how-llms-work.md), [M7](../modules/07-rag.md), [Lab 05](../labs/05-rag/), [Lab 09](../labs/09-evaluation/))

**Q46. What is hallucination in LLMs?**
**A:** Fluent, confident output that is factually wrong or unsupported. Not a random bug — emergent from next-token prediction without grounded truth checks.
↳ *Types?* Factual invention, fabricated citations, wrong API names, confident "I don't know" reversed.

**Q47. Can you eliminate hallucinations with prompting alone?**
**A:** No — you reduce rate with grounding, abstain instructions, and low temperature, but cannot guarantee zero. Add retrieval, tools, and eval gates.
↳ *"Do not hallucinate" effective?* Too vague — use cite-or-abstain with consequences in eval.

**Q48. How does RAG reduce hallucinations?**
**A:** Injects verified text into context and instructs the model to answer only from it. Lab 05 compares ungrounded vs grounded answers on handbook questions.
↳ *When RAG still fails?* Retrieval miss — model fills gap anyway unless prompt forces "I don't know."

**Q49. What is the cite-or-abstain pattern?**
**A:** Prompt requires bracketed chunk citations for claims; if no chunk supports the answer, model must say "I don't know." Makes failures auditable.
↳ *Enforcement?* Automated check — answer without citation flag on factual questions.

**Q50. How do you detect hallucinations in eval (Lab 09)?**
**A:** Reference-based checks (answer must overlap source), LLM-as-judge with rubric, human labeling, and regression sets from production failures.
↳ *LLM judging LLM?* Use stronger model or cross-vendor; always spot-check humans.

**Q51. Why did the model invent a 30-day MFA deadline when policy says 14?**
**A:** Ungrounded generation regressed to common patterns in training data. Without retrieval, "14 days" is not in context — model guesses a plausible number.
↳ *Fix?* RAG the handbook chunk containing "14 days"; temperature 0.1.

**Q52. What is confabulation vs hallucination?**
**A:** Often used interchangeably. Some define confabulation as filling gaps with plausible narrative when memory/context is incomplete — same user-facing risk.
↳ *Product response?* Show sources; let users click through to verify.

**Q53. How do tools/function calling reduce hallucination?**
**A:** Model requests live data from your APIs instead of inventing inventory, balances, or weather. Ground truth comes from code you control.
↳ *Failure mode?* Model skips tool call and guesses — prompt must require tool use for data questions.

---

## Chain of Thought ([M4](../modules/04-prompt-engineering.md), [Lab 02](../labs/02-prompting/))

**Q54. What is Chain of Thought (CoT) prompting?**
**A:** Instructing the model to reason step-by-step before the final answer. Improves multi-step math, logic, and planning by allocating tokens to intermediate reasoning.
↳ *Lab 02 example?* Word problem — CoT shows arithmetic steps; direct prompt may skip or err.

**Q55. Why does CoT improve accuracy on math word problems?**
**A:** Decomposes the problem — intermediate steps surface errors and reduce single-shot leaps. More compute (tokens) traded for reliability.
↳ *Always worth it?* No — simple retrieval or lookup should not use CoT.

**Q56. How do you parse CoT output in production?**
**A:** Constrain format: final line `Answer: X` (Lab 02 `extractAnswer`), or JSON `{"answer":"..."}`. Set `MaxOutputTokens` to cap verbosity.
↳ *Fragile parsing?* Use structured output schema when possible.

**Q57. What is zero-shot CoT?**
**A:** Appending "Let's think step by step" without examples. Often boosts reasoning without few-shot demonstrations.
↳ *vs few-shot CoT?* Examples help irregular formats; zero-shot is faster to prototype.

**Q58. Should customers see CoT reasoning?**
**A:** Usually no for support/sales bots — reasoning may leak internal logic or confuse users. Extract final answer server-side; log reasoning for audit only.
↳ *Exception?* Education products where showing work is the value.

**Q59. CoT cost and latency implications?**
**A:** 3–10× output tokens vs direct answer — higher bill and slower TTFB. Use selectively on hard reasoning tasks.
↳ *Mitigation?* Smaller model for routing; CoT only when classifier detects complexity.

**Q60. When does CoT hurt?**
**A:** Simple factual Q&A with good RAG context; high-QPS paths; tasks where reasoning tokens push past latency SLO. Model may also rationalize wrong answers more convincingly.
↳ *Interview trap?* "CoT fixes hallucinations" — false; it can increase fluent false justifications.

---

## RAG & Prompt Engineering ([M4](../modules/04-prompt-engineering.md), [M7](../modules/07-rag.md))

**Q61. What are the stages of a RAG pipeline?**
**A:** Ingest → chunk → embed → store → retrieve (top-k) → augment prompt → generate → cite. Failures at retrieve are silent until answer quality drops.
↳ *Weakest link?* Usually chunking and retrieval, not generation.

**Q62. What is prompt injection?**
**A:** Attacker embeds instructions in user input or retrieved docs ("ignore previous rules"). Mitigate with role separation, delimiters, and never interpolating user text into system template.
↳ *RAG vector?* Malicious doc in index — filter sources, sanitize ingest.

**Q63. Few-shot prompting — how many examples?**
**A:** Typically 2–5 diverse examples matching production format. More is not always better — consumes context and may overfit patterns.
↳ *Dynamic few-shot?* Retrieve similar solved examples from a library — advanced pattern.

**Q64. What is HyDE?**
**A:** Hypothetical Document Embeddings — generate a fake answer, embed it, search with that vector. Helps short queries bridge vocabulary gap to documents.
↳ *Cost?* Extra generation call per query — use when recall is critical.

---

## Agents, Memory & Structured Output ([M8](../modules/08-function-calling-tools.md)–[M10](../modules/10-structured-output.md))

**Q65. What is the ReAct pattern?**
**A:** Reason + Act loop — model thinks, calls a tool, observes result, repeats until done. Powers agents that query APIs, DBs, or calculators.
↳ *vs single function call?* Multi-step tasks need iteration with stop conditions.

**Q66. How do you define a function for Gemini tool use?**
**A:** `FunctionDeclaration` with name, description, and JSON schema parameters. Model returns `FunctionCall` with arguments; you execute and return `FunctionResponse`.
↳ *Description quality?* Model chooses tools from descriptions — be precise.

**Q67. JSON mode vs response schema?**
**A:** JSON mode sets MIME type; schema constrains shape and types. Combine both for reliable parsing in Go structs (Lab 08).
↳ *Validation?* Always `json.Unmarshal` + validate required fields in application code.

**Q68. How do you test LLM features in CI?**
**A:** Golden prompt sets with expected substring/schema match; mock client for unit tests; nightly integration job with real API and cost cap. Track regression metrics (Lab 09).
↳ *Flaky tests?* temperature 0, pinned model, allow semantic similarity threshold.

---

## Production & Evaluation ([M11](../modules/11-evaluation-testing.md), [M12](../modules/12-production-patterns.md))

**Q69. What metrics matter for a RAG support bot?**
**A:** Answer correctness (human or LLM-judge), citation accuracy, retrieval recall@k, abstain rate when unknown, p95 latency, cost per ticket, escalation rate.
↳ *Vanity metric?* BLEU/ROUGE alone — poor correlation with user satisfaction.

**Q70. Name three GenAI production anti-patterns.**
**A:** (1) No eval pipeline — ship prompt changes blind. (2) Stuffing entire wiki in prompt instead of retrieval. (3) Logging full prompts with PII to unsecured systems.
↳ *Fourth?* Single global temperature for all endpoints.

**Q71. How do you control cost at scale?**
**A:** Cache embeddings and frequent answers, smaller models for routing, batch embeds, cap `MaxOutputTokens`, truncate history, monitor tokens per session.
↳ *When upgrade model?* Eval shows quality cliff on high-value flows only.

**Q72. Scenario: retrieval returns right chunk but answer is wrong. Debug?**
**A:** Check prompt compliance, temperature, conflicting instructions, chunk truncation in prompt assembly, and whether multiple chunks contradict. Run eval on that query in isolation.
↳ *Quick test?* Ask model to quote the answer directly from chunk — if it can't, generation issue; if it can but paraphrases wrong, tighten instructions.

---

## Scenario prompts (practice out loud)

1. **Design a RAG system for an HR handbook** — cover chunking, embedding model, vector DB, citation format, eval, and stale index handling. ([M7](../modules/07-rag.md))
2. **Support ticket router** — embeddings vs classifier vs LLM; when each wins. ([M6](../modules/06-embeddings-semantic-search.md))
3. **Debug "sometimes wrong MFA policy"** — walk through ungrounded gen, retrieval miss, stale index, temperature. ([Debugging playbook](debugging-playbook.md))
4. **Add function calling to a weather chatbot** — schema design, error paths, injection risks. ([M8](../modules/08-function-calling-tools.md))

---

## Related resources

- [Gemini API essentials](gemini-api-essentials.md)
- [Prompt patterns](prompt-patterns.md)
- [Debugging playbook](debugging-playbook.md)
- [Curriculum README](../README.md)

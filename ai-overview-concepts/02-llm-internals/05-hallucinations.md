# Hallucinations

## What is it?

A **hallucination** is model-generated content that is **fluent, confident, and wrong**—fabricated facts, nonexistent citations, incorrect APIs, or invented policy details. Hallucination is not a rare bug; it is a **structural consequence** of training objectives that reward plausible continuations, not verified truth.

### Why models hallucinate

1. **Next-token prediction** — The model learns statistical patterns of how text continues, including how authoritative-sounding false statements appear in training corpora
2. **No grounded truth module** — Standard LLMs do not query a knowledge base or run consistency checks unless you add tools
3. **Pressure to answer** — Instruction tuning encourages helpfulness; models may guess rather than refuse when uncertain
4. **Confabulation of detail** — Specific numbers, dates, and names are high-entropy; the model may sample plausible-sounding specifics
5. **Context interference** — Wrong retrieved chunks or misleading prompt examples steer confident errors
6. **Reasoning shortcuts** — Pattern completion mimics explanation without reliable multi-step verification

Hallucinations differ from **errors** in traditional software: they do not throw exceptions; they read convincingly.

### Taxonomy (useful for metrics)

| Type | Example |
|------|---------|
| **Factual** | "Python 3.12 released in 2019" |
| **Citation** | Fake paper title, DOI, or case law |
| **Intrinsic** | Contradicts provided source document |
| **Extrinsic** | Sounds fine but wrong vs external world |
| **Tool / API** | `getUserById(99999)` for nonexistent endpoint |
| **Visual** (multimodal) | Describing objects not in the image |

Measure by type; mitigation differs.

### Mitigation layers (defense in depth)

**Layer 1 — Prompting and persona**

- Require citations tied to provided sources only
- Instruct: "If not in context, say you don't know"
- Lower temperature for extraction tasks (reduces wording variance, **not** a silver bullet)

**Layer 2 — Grounding (RAG)**

- Retrieve evidence; force answers to quote spans
- Reject or downgrade answers with low retrieval scores
- Show sources in UI so users verify

**Layer 3 — Tool use and calculators**

- Math, lookups, and database queries via code/API—not mental arithmetic
- Gemini function calling: model proposes tool calls; your server executes authoritatively

**Layer 4 — Structured output and validation**

- JSON schema, regex checks, enum fields
- Post-validate: does cited paragraph ID exist? does date parse?

**Layer 5 — Secondary verification**

- Smaller model or rule engine cross-checks claims against KB
- Human review for high-stakes paths
- LLM-as-judge **with caution**—judges hallucinate too

**Layer 6 — Refusal and abstention**

- Calibrate thresholds to prefer "I cannot confirm" over guessing
- Product UX must reward safe refusal, not punish it

### When hallucination risk is highest

- Obscure facts with sparse training signal
- Requests for exact quotes, legal/medical/financial advice
- Long chains of reasoning without intermediate checks
- Multilingual or dated knowledge past training cutoff
- Combining multiple source documents with conflicting facts

### Evaluation

Build a **golden set** of questions with known answers from your domain. Track:

- **Faithfulness** — Answer supported by provided context?
- **Citation accuracy** — Does quoted text exist verbatim?
- **Abstention quality** — Correct "don't know" on unanswerable items?

Regression-test when changing models, prompts, or retrieval index.

## Real-Life Example

Hospital admin pilot: "Summarize patient handoff notes and list active medications."

**Incident:** Model adds **lisinopril 10mg** not present in any note—nurse nearly acts on it.

**Root cause analysis:**

- No requirement to quote source sentences
- RAG retrieved partial med list from older visit summary in chunk index
- Model merged timelines confabulating a "current" regimen
- High helpfulness prompt ("always provide a complete med list")

**Remediation:**

1. Prompt: only list meds explicitly in **today's note**; quote line; else "none documented"
2. Retrieval filtered by `encounter_id` and date
3. Output schema: `{ "medication": string, "source_quote": string }` validated—empty quote rejects row
4. Nurse UI highlights quotes in source panel
5. Eval set of 200 de-identified notes; block release until faithfulness > 98% on meds

Hallucinations dropped but did not reach zero; workflow assumes **human verification** for clinical actions.

## Key Takeaways

- Hallucination = plausible falsehood; expect it in any open-ended generation
- Training optimizes fluency, not truth—mitigation is systems engineering
- RAG + citations + validation + abstention beats prompt-only fixes
- Match automation level to stakes; clinical, legal, and financial domains need hard gates
- Measure faithfulness on your data; generic benchmarks do not transfer

## Common Mistakes

- **Trusting confident tone** — Users and stakeholders equate fluency with accuracy
- **RAG without citation enforcement** — Retrieval helps only if answers must stick to retrieved text
- **Blaming users for "bad prompts"** — Product owners must design safe defaults
- **Using LLM-as-judge as sole QA** — Circular validation; use human or deterministic checks
- **Suppressing refusals** — "Never say I don't know" increases fabrication rate
- **Assuming newer models eliminated hallucinations** — Reduced, not removed; still verify
- **Fine-tuning on small FAQ sets to "add facts"** — Risk of overfitting phrasing while retaining confabulation elsewhere; prefer RAG for dynamic facts

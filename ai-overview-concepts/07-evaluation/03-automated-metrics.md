# Automated Metrics

## What is it?

**Automated metrics** score LLM outputs programmatically — without a human in the loop for every example — enabling evaluation at scale in CI pipelines, A/B tests, and regression suites. They range from classical NLP scores to LLM-as-judge and RAG-specific faithfulness checks.

### Metric categories

| Category | Examples | Best for |
|----------|----------|----------|
| **Reference-based** | BLEU, ROUGE, METEOR | Summarization vs. gold text |
| **Embedding similarity** | BERTScore, cosine vs. reference | Paraphrase-tolerant comparison |
| **Classification** | Exact match, F1 on extracted entities | Structured outputs |
| **RAG-specific** | Context precision/recall, faithfulness | Retrieval + grounding |
| **LLM-as-judge** | G-Eval, Prometheus, custom rubric prompts | Subjective dimensions at scale |
| **Operational** | Latency p95, tokens/request, cost/query | Production SLOs |

### RAG evaluation metrics (RAGAS-style)

| Metric | Measures |
|--------|----------|
| **Context Precision** | Retrieved chunks relevant to question? |
| **Context Recall** | All needed info retrieved? |
| **Faithfulness** | Answer claims supported by context? |
| **Answer Relevancy** | Answer addresses the question? |

```
Faithfulness check (NLI approach):
  Claim: "Refund window is 30 days"
  Context chunk: "...returns accepted within 14 days..."
  → Entailment model: NOT SUPPORTED → faithfulness = 0
```

### LLM-as-judge

A capable LLM scores another model's output against a rubric:

```
You are an evaluator. Score faithfulness 1-5.
Question: {q}
Context: {context}
Answer: {answer}
Criteria: 5 = every claim supported; 1 = hallucinated.
Output JSON: { "score": N, "reason": "..." }
```

**Pros:** Scales to thousands of examples; correlates well with humans on many tasks.
**Cons:** Position bias, self-preference (same family models), leniency; must calibrate vs. humans.

### Retrieval metrics (classical)

| Metric | Formula intuition |
|--------|-------------------|
| **Recall@k** | Fraction of queries where correct doc in top k |
| **MRR** | Mean reciprocal rank of first correct result |
| **nDCG** | Graded relevance with position discount |
| **Hit Rate** | % queries with any relevant result in top k |

### Agent metrics

| Metric | Definition |
|--------|------------|
| **Task success rate** | % tasks completed correctly end-to-end |
| **Tool accuracy** | Correct tool selected with valid args |
| **Steps to completion** | Efficiency; fewer is usually better |
| **Recovery rate** | % of tool errors handled gracefully |

### CI integration pattern

```yaml
# Pseudocode eval gate
on: pull_request
jobs:
  eval:
    run: python run_eval.py --dataset v2.3 --thresholds faithfulness:0.93
    fail_if: any_metric_below_threshold
```

### Tools and frameworks

- **RAGAS** — RAG-focused metrics pipeline
- **DeepEval** — pytest-style LLM test cases
- **LangSmith / Langfuse** — Tracing + eval datasets
- **Braintrust / Promptfoo** — Prompt comparison and regression
- **TruLens** — Feedback functions for RAG and agents

## Real-Life Example

A customer support RAG bot runs automated eval on every deploy:

**Dataset:** 220 labeled tickets — question, gold answer, relevant doc IDs, should_abstain flag

**Automated suite:**
| Metric | Tool | Threshold |
|--------|------|-----------|
| Context Recall@5 | Custom | ≥ 0.85 |
| Faithfulness | RAGAS | ≥ 0.92 |
| Answer Relevancy | RAGAS | ≥ 0.88 |
| Abstention recall | Custom classifier | ≥ 0.90 |
| Latency p95 | Instrumentation | ≤ 3.5s |

**PR that failed CI:** Switched chunk size 500 → 1200. Context recall held at 0.87, but faithfulness dropped to 0.84 — larger chunks added contradictory policy text. Merge blocked.

**Monthly:** 50 new production failures added to dataset; human spot-check 10% of automated faithfulness labels (96% agreement).

## Key Takeaways

- **Automate what humans defined** — metrics encode rubric criteria at scale.
- For RAG, measure **retrieval and generation separately** before end-to-end scores.
- **LLM-as-judge** is powerful but must be calibrated against human labels.
- Classical **Recall@k / MRR** still matter for retrieval — don't skip them for fancy end-to-end scores.
- Set **explicit thresholds** in CI; fuzzy "watch metrics" doesn't block bad deploys.
- Track **operational metrics** (latency, cost) alongside quality — they're part of the tradeoff.
- Version datasets and log scores per commit for trend analysis.

## Common Mistakes

1. **BLEU/ROUGE for open-ended QA** — Penalizes valid paraphrases; use faithfulness or embedding similarity.
2. **Trusting LLM-as-judge uncritically** — Judge model may favor verbose or its own family's style.
3. **End-to-end score only** — 90% answer relevancy with 40% recall means lucky guesses.
4. **No statistical awareness** — 3-point drop on 50 examples may be noise; use confidence intervals.
5. **Metric gaming** — Optimizing faithfulness by making answers overly vague ("consult your policy").
6. **Ignoring abstention** — Models that always answer score well on relevancy but fail on unanswerable questions.
7. **Eval tools without production traces** — Offline metrics that don't correlate with user thumbs-down are vanity.

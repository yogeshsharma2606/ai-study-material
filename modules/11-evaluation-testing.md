# Module 11 — Evaluation & Testing

## TL;DR

You cannot ship LLM features on vibes alone. **Evaluation** combines **golden datasets** (input + expected output or rubric), **automated metrics** (exact match, BLEU, field F1), and **LLM-as-judge** for subjective quality. For factual apps, measure **hallucination** via **faithfulness** (answer supported by context?) and **groundedness** (claims tied to sources?). This module walks through catching a QA bot that **invents product specs** before users do — with regression suites that run on every prompt or model change.

## Concept

Traditional software tests assert deterministic outputs. LLMs are stochastic — same prompt may vary — so evaluation uses **distributions, thresholds, and rubrics** instead of single brittle strings.

Evaluation stack:

| Layer | Purpose | Example |
|-------|---------|---------|
| **Unit tests** | Prompt assembly, parsers, tool mocks | JSON schema validator |
| **Golden dataset** | Curated (input, expected) pairs | 200 support questions |
| **Model eval run** | Batch inference + scoring | Nightly `gemini-2.0-flash` vs `pro` |
| **Online monitoring** | Production drift, thumbs down | Faithfulness drop alert |
| **Human review** | Gold labels for hard cases | SME rates 50 samples/week |

Key metrics for RAG and QA:

- **Faithfulness** — Is every claim in the answer entailed by retrieved context?
- **Groundedness** — Are statements anchored to specific source spans?
- **Answer relevance** — Does the response address the question?
- **Context precision/recall** — Did retrieval fetch the right chunks?
- **Hallucination rate** — % answers with unsupported claims

**LLM-as-judge:** A separate model scores outputs against a rubric ("1–5 factual accuracy given these sources"). Correlates with humans but can be biased — calibrate against human labels.

### Golden dataset design

Each row should include:

```yaml
id: spec-042
input: "What is the battery life of Product X?"
context: |
  Product X spec sheet: 8 hours typical use, 6 hours video.
expected:
  must_contain: ["8 hours"]
  must_not_contain: ["24 hours", "wireless charging"]  # not in source
  reference_answer: "Up to 8 hours typical use."
rubric: "Fail if any spec not in context."
```

Categories to cover: easy lookup, multi-hop, unanswerable ("not in docs"), adversarial, typos, jailbreak attempts.

## How It Really Works (Internals)

### Eval pipeline

```mermaid
flowchart TD
    gold["Golden dataset"] --> run["Batch generate answers"]
    run --> auto["Automated metrics"]
    run --> judge["LLM-as-judge"]
    auto --> scores["Aggregate scores"]
    judge --> scores
    scores --> gate{"Pass threshold?"}
    gate -->|Yes| ship["Safe to deploy"]
    gate -->|No| debug["Diff failures, fix prompt/RAG/model"]
    debug --> gold
    prod["Production traffic sample"] --> monitor["Continuous eval"]
    monitor --> scores
```

### Faithfulness vs groundedness

| Metric | Question | Failure example |
|--------|----------|-----------------|
| **Faithfulness** | Given context C and answer A, is A entailed by C? | Context says 8h battery; answer says 12h |
| **Groundedness** | Can each claim be linked to a citation in C? | Correct but unsourced paraphrase in regulated domain |
| **Hallucination** | Answer adds facts ∉ C | Invents "IP68 waterproof" not in spec |

Automated faithfulness checks:

1. **Claim decomposition** — Split answer into atomic statements
2. **NLI entailment** — Each claim vs context (model or cross-encoder)
3. **Aggregate** — % supported claims; fail if any critical claim unsupported

LLM-as-judge prompt sketch:

```
Context: ...
Answer: ...
Score 1-5: Is every factual claim in the answer supported by the context?
List unsupported claims.
```

### Regression workflow

1. Baseline: run eval on `prompt-v3` + `gemini-2.0-flash` → faithfulness 94%
2. Change: new chunking strategy
3. Re-run: faithfulness 88% → block merge
4. Inspect failures: spec questions about "Model Z" lost retrieval
5. Fix retriever k=5→8, re-run → 95% → ship

Store **eval artifacts**: config hash, model version, prompt hash, scores JSON for audit.

## Why / When / Trade-offs

**Invest in eval when:**

- Wrong answers have legal, financial, or safety impact
- You iterate prompts, RAG, or models frequently
- Stakeholders ask "how do you know it works?"

**Lightweight eval is enough when:**

- Internal prototype with human-in-the-loop on every output
- Pure creative use cases with low factual risk

**Trade-offs:**

| Approach | Pros | Cons |
|----------|------|------|
| Exact match | Cheap, strict | Too brittle for paraphrases |
| Embedding similarity | Handles wording drift | Misses factual errors |
| LLM-as-judge | Scales subjective quality | Judge bias, cost |
| Human labels | Ground truth | Slow, expensive |
| Synthetic data generation | Bootstraps dataset | May not match real user distribution |

**LLM-as-judge pitfalls:** Position bias (prefers first answer), leniency toward same model family, overconfidence on fluent hallucinations. Mitigate with swapped order, multiple judges, human calibration set.

## Real-Life Scenario

**QA catching fake specs** — A product chatbot answers from internal spec PDFs. PM asks: *"Does it hallucinate?"*

Team builds 150-row golden set from real spec sheets:

- 100 answerable specification questions
- 30 unanswerable (feature not documented — expect "I don't know")
- 20 trap questions (similar product wrong model)

Initial eval reveals:

| Issue | Rate | Example |
|-------|------|---------|
| Invented specs | 12% | "Supports Wi-Fi 7" (not in doc) |
| Wrong model confusion | 8% | Mixes Product X and Y |
| Correct abstention | 70% | Should be 95% on unanswerable |

Fixes applied:

1. System prompt: only state facts from context; cite section
2. RAG: metadata filter on `product_id`
3. Post-check: LLM-as-judge faithfulness < 4/5 → "I couldn't verify that"

After fix: invented specs **1.3%**, unanswerable abstention **93%**. CI runs eval on every PR touching `prompts/` or `retriever/`. Regression on `spec-042` caught a later model upgrade that drifted — blocked until prompt adjusted.

## Gotchas

- **Evaluating on training prompts** — Overfitting to your own phrasing. Hold out 20% blind set; add user logs (redacted).
- **Single numeric score worship** — 94% faithfulness hides catastrophic failures on refunds/legal. Track per-category metrics.
- **Stale golden data** — Docs updated, labels old. Version datasets with doc hash.
- **Flaky tests** — Temperature > 0 causes variance. Eval at temperature 0; run multiple seeds for stability studies.
- **Judge = same model** — Circular grading. Use different model or human spot checks.
- **Ignoring retrieval** — Bad answers may be retrieval failure, not generation. Log and score context recall separately.
- **No unanswerable cases** — Models rewarded for guessing. Always test abstention.
- **Production drift** — Users ask questions unlike golden set. Sample live traffic weekly into human review.

## Interview Q&A

**Q: What is faithfulness and how do you measure it?**
A: Faithfulness means the answer's claims are supported by the provided context. Measure by decomposing the answer into claims and checking entailment against context via NLI models, LLM-as-judge, or human annotators — report % supported claims.

**Q: When would you use LLM-as-judge vs human evaluation?**
A: LLM-as-judge for scalable regression and triage; humans for calibrating judges, labeling gold data, and auditing high-risk cases. Never rely solely on judge without human correlation statistics.

**Q: How do you build a golden dataset from scratch?**
A: Sample real user queries, SME-written Q&A from source docs, unanswerable and adversarial cases, label expected content or rubric, version with document snapshot, split train/holdout.

**Q: A model upgrade improves fluency but eval scores drop. What do you do?**
A: Inspect failure diffs — often fluency masks retrieval or faithfulness regressions. Block deploy until scores recover or product accepts trade-off with documented risk.

**Q: How do you test for hallucination in RAG?**
A: Context-only faithfulness metrics, must-not-contain checks for facts absent from context, unanswerable questions (should abstain), and citation verification if citations required.

## Try It

**Lab:** [09-evaluation](../labs/09-evaluation/README.md)

```bash
go run ./labs/09-evaluation
```

```go
type GoldenCase struct {
    ID           string
    Question     string
    Context      string
    MustContain  []string
    MustNotContain []string
}

func scoreFaithfulness(answer, context string, client *gemini.Client) (int, error) {
    prompt := fmt.Sprintf(`Context:
%s

Answer:
%s

Rate faithfulness 1-5 (5 = every claim supported by context only).
Reply JSON: {"score": N, "unsupported_claims": []}`, context, answer)
    resp, err := client.GenerateText(ctx, prompt, &genai.GenerateContentConfig{
        ResponseMIMEType: "application/json",
    })
    if err != nil {
        return 0, err
    }
    var result struct {
        Score int `json:"score"`
    }
    json.Unmarshal([]byte(resp), &result)
    return result.Score, nil
}

func runEval(cases []GoldenCase, client *gemini.Client) EvalReport {
    var passed, failed int
    for _, c := range cases {
        answer := generateRAGAnswer(c.Question, c.Context, client)
        if violatesMustNot(answer, c.MustNotContain) {
            failed++
            continue
        }
        score, _ := scoreFaithfulness(answer, c.Context, client)
        if score >= 4 && containsAll(answer, c.MustContain) {
            passed++
        } else {
            failed++
        }
    }
    return EvalReport{Passed: passed, Failed: failed, Total: len(cases)}
}
```

**Exercise ideas:**

- Add 10 unanswerable cases; metric = correct abstention rate
- Compare faithfulness before/after adding "only use context" system prompt
- Export CSV report for CI artifact upload

## Further Reading

- [RAGAS metrics (faithfulness, answer relevance)](https://docs.ragas.io/)
- [OpenAI evals guide](https://platform.openai.com/docs/guides/evals)
- [HELM benchmark](https://crfm.stanford.edu/helm/)
- [TruLens for LLM app evaluation](https://www.trulens.org/)
- [Humanloop / prompt evaluation workflows](https://humanloop.com/)
- [FActScore — fine-grained hallucination evaluation](https://arxiv.org/abs/2305.14251)


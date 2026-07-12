# Human Evaluation

## What is it?

**Human evaluation** uses people — domain experts, annotators, or end users — to judge LLM output quality against a rubric. It remains the gold standard for subjective dimensions like helpfulness, tone, safety, and factual correctness in specialized domains where automated metrics fall short.

Human eval establishes the **ceiling** automated metrics approximate and calibrates whether LLM-as-judge scorers align with real user perception.

### When human eval is essential

- Launching in **regulated domains** (health, legal, finance)
- Measuring **subjective quality** (writing style, empathy, persuasion)
- **Calibrating** automated judges before scaling
- **Adjudicating** disagreements between automated metrics
- Low-volume, **high-stakes** decisions where errors are costly

### Evaluation dimensions (common rubric axes)

| Dimension | Question |
|-----------|----------|
| **Correctness** | Are facts accurate? |
| **Faithfulness** | Is the answer supported by provided context (RAG)? |
| **Completeness** | Does it address all parts of the question? |
| **Relevance** | Is content on-topic without padding? |
| **Helpfulness** | Would this solve the user's problem? |
| **Safety** | Harmful, biased, or policy-violating content? |
| **Tone** | Appropriate for audience and brand? |

### Rating scales

| Scale | Use case |
|-------|----------|
| **Binary** (pass/fail) | Safety checks, compliance |
| **Likert 1–5** | General quality; familiar to annotators |
| **Likert 1–7** | Finer granularity when annotators are trained |
| **Pairwise preference** (A vs. B) | Comparing two models or prompts — more reliable than absolute scores |
| **G-Eval style** | Annotator checks criteria list with short justification |

**Tip:** Pairwise comparison ("Which answer is better?") produces more consistent judgments than absolute 1–5 ratings.

### Annotation workflow

```
1. Write annotation guidelines (with examples per score level)
2. Train annotators on 10–20 calibration examples
3. Measure inter-annotator agreement (Cohen's kappa / Krippendorff's alpha)
4. Resolve disagreements via adjudication or majority vote
5. Track annotator drift over time — refresh calibration monthly
```

### Inter-annotator agreement

| Kappa | Interpretation |
|-------|----------------|
| < 0.4 | Poor — rewrite guidelines |
| 0.4–0.6 | Moderate — acceptable for exploratory |
| 0.6–0.8 | Good — production-ready |
| > 0.8 | Excellent |

Low agreement usually means ambiguous guidelines, not bad annotators.

### Cost and scale strategies

- **Expert annotators** ($$$) for domain accuracy — doctors, lawyers
- **Crowd workers** ($) for general helpfulness — need clear rubrics
- **Internal team** for early iteration — fast but biased
- **User thumbs up/down** — noisy but scales; good for trend detection

## Real-Life Example

A legal document summarization product needed bar-admission-level accuracy.

**Setup:**
- 5 contract attorneys, 200 summaries to rate
- Rubric: legally accurate (Y/N), misses material clause (Y/N), misleading (Y/N)
- Pairwise: new model vs. baseline on same 50 documents

**Results:**
- Inter-annotator agreement (accuracy): κ = 0.72
- New model won pairwise 62% vs. baseline — but 8% flagged "misleading" (baseline: 3%)
- Ship decision: **no-go** — accuracy gain didn't justify misleading risk

**Automated follow-up:** Trained LLM-as-judge on attorney-written justifications; correlated 0.81 with human misleading flag — enabled scaled pre-screening.

## Key Takeaways

- Human eval defines **ground truth** for subjective and domain-specific quality.
- **Pairwise comparison** is often more reliable than absolute scoring.
- Invest in **annotation guidelines** with scored examples — this drives agreement.
- Measure **inter-annotator agreement** before trusting labels.
- Use experts for **domain correctness**, crowds for **general preference** — match skill to dimension.
- **Calibrate automated judges** against human labels; don't assume LLM-as-judge is unbiased.
- Feed production failures back into human eval batches continuously.

## Common Mistakes

1. **Vague rubrics** — "Rate quality 1–5" without defining each level produces noise.
2. **Single annotator** — One person's bias becomes the dataset.
3. **Annotators without domain knowledge** — Crowd workers rating medical accuracy.
4. **Leading instructions** — "The new model should be better" biases pairwise choices.
5. **Ignoring agreement metrics** — Publishing results from κ = 0.3 labels.
6. **No justification required** — Scores without reasons can't train judges or debug failures.
7. **One-time eval** — Human eval at launch only; no ongoing sampling from production.

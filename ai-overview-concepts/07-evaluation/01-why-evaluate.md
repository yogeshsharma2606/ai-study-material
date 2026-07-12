# Why Evaluate?

## What is it?

**LLM evaluation** is the systematic measurement of how well your AI application performs against defined criteria — accuracy, relevance, safety, latency, cost — using labeled datasets, human judgment, automated scorers, and adversarial testing.

Unlike traditional software where `output == expected` is binary, LLM outputs are probabilistic and often "good enough" rather than exact. Evaluation establishes what "good enough" means for your product and detects when changes make it worse.

### What to evaluate (by application type)

| Application | Primary metrics |
|-------------|-----------------|
| **RAG Q&A** | Retrieval recall, answer faithfulness, citation accuracy |
| **Chatbot** | Helpfulness, tone, escalation rate |
| **Agent** | Task completion rate, tool call accuracy, steps to goal |
| **Code gen** | Pass@k tests, compilation rate |
| **Classification** | Accuracy, F1, calibration |

### Why evals matter

1. **Regression detection** — Prompt change improved creativity but broke compliance; CI eval catches it.
2. **Model migration** — Switching GPT-4 → GPT-4o-mini saves money; eval proves quality holds.
3. **Stakeholder trust** — "Our faithfulness score is 94% on 500 labeled queries" beats "it seems fine."
4. **Iteration speed** — Without evals, every change requires manual spot-checking; with evals, run 200 cases in minutes.
5. **Incident response** — When users report bad answers, replay against eval set to reproduce and fix.

### Eval maturity levels

| Level | Practice |
|-------|----------|
| **0 — Vibes** | Manual testing, "looks good" |
| **1 — Spot checks** | 20–50 example queries in a spreadsheet |
| **2 — Dataset + metrics** | Labeled set, automated scores, pre-deploy runs |
| **3 — CI/CD integration** | Eval gate on every PR; block merge on regression |
| **4 — Production monitoring** | Online metrics, user feedback loops, continuous refresh |

### Building your first eval set

1. Collect **real user queries** (anonymized) — not just synthetic examples
2. Label **expected behavior**: ideal answer, required citations, or "should refuse"
3. Include **edge cases**: empty retrieval, ambiguous questions, adversarial inputs
4. Start with **50–100 examples**; grow weekly from production failures
5. Version the dataset alongside code and prompts

## Real-Life Example

A health insurance chatbot launched without formal evals. Week 2: complaint that bot stated wrong copay for MRI.

**Post-incident eval build:**
- Exported 300 anonymized chat logs
- Clinicians labeled: correct / incorrect / harmful / should abstain
- Found 23% incorrect on plan-specific benefit questions
- Root cause: retrieval missed rider documents; generation didn't abstain

**Eval pipeline:**
- 150-case golden set run on every prompt/model change
- Gates: faithfulness ≥ 95%, abstention recall on unanswerable ≥ 90%
- Blocked a "cost optimization" PR that swapped models — automated faithfulness dropped to 88%

**6-month outcome:** Incorrect answer rate in production feedback dropped from 23% to 4%. Eval CI prevented 3 regressions.

## Key Takeaways

- Evals are **product infrastructure**, not a one-time benchmark exercise.
- Start with **real user queries** and failures, not textbook examples.
- Define **thresholds** per metric that map to ship/no-ship decisions.
- Evaluate **retrieval and generation separately** in RAG — fixing the wrong layer wastes time.
- **Version** datasets, prompts, and models together for reproducible comparisons.
- Aim for **CI integration** once you have 50+ labeled cases and stable metrics.
- Production feedback should **feed back** into the eval set continuously.

## Common Mistakes

1. **Evaluating only happy paths** — Missing "I don't know" and error cases inflates scores.
2. **One metric to rule them all** — Helpfulness without faithfulness rewards confident hallucinations.
3. **Stale eval sets** — Product changes; 6-month-old queries don't reflect current usage.
4. **Synthetic-only data** — LLM-generated Q&A pairs miss real user phrasing and edge cases.
5. **No baseline** — Can't tell if 85% is good without knowing previous score or human ceiling.
6. **Evaluating after launch** — Building evals from incidents is expensive; start before ship.
7. **Ignoring cost/latency** — Best quality model may be 10× cost; eval tradeoffs explicitly.

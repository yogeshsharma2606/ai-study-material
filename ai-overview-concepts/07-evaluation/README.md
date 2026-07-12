# Chapter 07: Evaluation

You cannot improve what you do not measure. LLM applications are non-deterministic, subjective, and fast-changing — evaluation is how you ship confidently, catch regressions, and justify iteration.

## Topics

| # | Topic | File |
|---|-------|------|
| 1 | Why Evaluate? | [01-why-evaluate.md](./01-why-evaluate.md) |
| 2 | Human Evaluation | [02-human-evaluation.md](./02-human-evaluation.md) |
| 3 | Automated Metrics | [03-automated-metrics.md](./03-automated-metrics.md) |
| 4 | Red Teaming | [04-red-teaming.md](./04-red-teaming.md) |

## How to Read This Chapter

1. **Why Evaluate** frames the business and engineering case for evals.
2. **Human Evaluation** covers gold-standard judgment and rubric design.
3. **Automated Metrics** scales measurement with LLM-as-judge and classical scores.
4. **Red Teaming** proactively finds safety and reliability failures.

## Eval Stack Overview

```
                    ┌─────────────────┐
                    │   Red Teaming   │  ← adversarial, pre-release
                    └────────┬────────┘
                             │
┌──────────────┐    ┌────────▼────────┐    ┌──────────────┐
│ Human Eval   │◀──▶│  Eval Dataset   │───▶│  Automated   │
│ (gold label) │    │  + CI pipeline  │    │  Metrics     │
└──────────────┘    └─────────────────┘    └──────────────┘
```

## Prerequisites

- RAG and agent concepts (Chapters 05–06)
- Basic statistics (precision, recall, agreement)

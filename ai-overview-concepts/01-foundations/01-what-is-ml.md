# What is Machine Learning?

## What is it?

Machine learning (ML) is a approach where systems **learn patterns from data** instead of executing only hand-written rules. You provide examples (and often labels); the algorithm adjusts internal parameters so that performance on a task improves.

The classic framing:

- **Traditional programming:** data + rules → answers
- **Machine learning:** data + answers → rules (the learned model)

A model is a function with millions or billions of **parameters** (weights). Training finds parameter values that minimize error on training objectives. At **inference** time, new inputs flow through that function to produce outputs.

LLMs are ML models specialized for sequences of tokens, trained to predict "what comes next" at massive scale—then fine-tuned to follow instructions.

## Real-Life Example

A bank wants to predict loan default risk.

- **Rule-based approach:** Engineers write hundreds of if-statements on income, debt ratio, employment length. Rules drift as the economy changes; maintenance is slow.
- **ML approach:** Historians of past loans (features + did they default?) train a gradient-boosted tree or neural model. The model discovers non-linear interactions (e.g., high income with volatile employment) that rules missed.

The ML team still sets **features**, **labels**, **evaluation metrics**, and **fairness constraints**—humans design the problem; the machine fits the decision boundary.

## Key Takeaways

- ML extracts patterns from data; quality and representativeness of data dominate outcomes
- Models generalize from seen examples to unseen inputs—generalization failure is the core risk
- LLMs are ML models; API users interact at inference time with frozen weights
- Problem formulation (what to predict, how to measure success) is as important as model choice

## Common Mistakes

- **"The model will figure it out"** — Garbage in, garbage out; no algorithm fixes biased or incomplete data
- **Training on production logs without consent or PII scrubbing** — Legal and ethical violations
- **Confusing correlation with causation** — Models exploit shortcuts (e.g., hospital site ID predicting diagnosis from dataset artifacts)
- **Expecting interpretability by default** — Large neural nets are opaque; plan separate explainability or monitoring tools

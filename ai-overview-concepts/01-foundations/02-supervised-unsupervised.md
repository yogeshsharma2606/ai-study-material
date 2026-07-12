# Supervised vs Unsupervised Learning

## What is it?

**Supervised learning** uses labeled examples: each input is paired with the correct output. The model learns a mapping from inputs to labels.

- Classification: spam vs not spam, image → cat/dog
- Regression: house features → price

**Unsupervised learning** finds structure in data **without** labels.

- Clustering: group customers by behavior
- Dimensionality reduction: compress features for visualization
- Anomaly detection: flag unusual transactions

**Self-supervised learning** (critical for LLMs) is a hybrid: labels are **generated from the data itself**. Next-token prediction uses the next word as the label for all prior words—no human labeler per sentence. At scale, this creates the pre-training signal for GPT-style models.

**Reinforcement learning from human feedback (RLHF)** adds another stage: humans rank model outputs; a reward model guides further tuning so responses align with preferences.

## Real-Life Example

A retail company analyzes product reviews:

| Task | Paradigm | Data |
|------|----------|------|
| Star rating from review text | Supervised | Reviews + star labels |
| Discover review themes without taxonomy | Unsupervised | Cluster embeddings of reviews |
| Chat assistant for shoppers | Pre-trained LLM + fine-tune / RAG | Billions of tokens self-supervised; company docs for grounding |

They do not retrain a LLM from scratch on reviews alone; they use a pre-trained model and optionally fine-tune or retrieve context—standing on self-supervised pre-training.

## Key Takeaways

- Supervised = labeled pairs; unsupervised = structure discovery
- LLM pre-training is predominantly self-supervised next-token prediction
- Instruction tuning and RLHF are later alignment stages, not replacements for pre-training
- Choose paradigm based on label availability and task definition

## Common Mistakes

- **Labeling inconsistently** — Noisy labels cap supervised model performance
- **Using unsupervised clusters as ground truth** — Clusters need human interpretation and validation
- **Assuming fine-tuning fixes bad base knowledge** — Fine-tuning adjusts behavior; it does not reliably inject large new fact corpora (use RAG or continued pre-training for that)
- **Ignoring class imbalance** — Fraud detection with 0.1% positives requires special sampling and metrics, not vanilla accuracy

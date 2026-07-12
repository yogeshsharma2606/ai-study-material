# Training vs Inference

## What is it?

**Training** is the expensive phase where model weights are updated using large datasets and powerful hardware (often GPU/TPU clusters over weeks). Objectives include next-token cross-entropy, supervised fine-tuning on instruction datasets, and reinforcement learning from human feedback.

**Inference** is the deployment phase: frozen weights, forward pass only, producing outputs for user requests. Latency, cost per token, and throughput matter here.

| Aspect | Training | Inference |
|--------|----------|-----------|
| Weights | Updated continuously | Fixed |
| Compute | Massive, offline | Per-request, online |
| Batch size | Large for efficiency | Often 1 or small for serving |
| Who runs it | Model labs, fine-tune teams | You, via API or self-hosted |
| Controls | Learning rate, data mix, epochs | Temperature, max tokens, prompts |

API consumers live entirely in **inference**. You shape behavior through prompts, system instructions, retrieval context, and `generationConfig`—not by backpropagating on your laptop.

Fine-tuning (optional) is a middle ground: a smaller training pass on your data, then inference with the adapted weights.

## Real-Life Example

A startup uses Gemini 2.0 Flash via API:

- **They do not train** a foundation model
- **They do inference** thousands of times per day for summarization
- **They might fine-tune** (or use prompt caching / RAG) if the base model consistently misses domain jargon

Their bill is inference-priced (tokens in + tokens out). A competitor self-hosting an open-weight model pays GPU capital expense and MLOps overhead but avoids per-token API fees at sufficient scale.

## Key Takeaways

- Training builds the model; inference applies it—know which side of the wall you are on
- Latency budgets apply to inference; training jobs are batch-oriented
- Alignment (instruction following, safety) happens mostly before you receive the API model
- Fine-tuning is training-lite; still requires evaluation pipelines and version control

## Common Mistakes

- **Trying to "teach" the model mid-conversation via inference** — Without fine-tuning or external memory, long-term learning does not persist across sessions
- **Confusing context with training** — Stuffing docs into the prompt is not training; it is conditional inference
- **Underestimating inference cost at scale** — Token volume dominates; optimize prompts and cache stable prefixes
- **Fine-tuning when prompting or RAG would suffice** — Fine-tuning adds ops burden; start simpler

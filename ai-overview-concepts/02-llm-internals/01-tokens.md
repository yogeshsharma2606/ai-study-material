# Tokens

## What is it?

LLMs do not read characters or words directly. Text is split into **tokens**—subword units from a fixed vocabulary (often 32k–256k tokens depending on model). Common words may be one token; rare words split into several pieces.

Example tokenizations (conceptual):

- `"hello"` → 1 token
- `"Kubernetes"` → might be 2–3 tokens (`Kube`, `ernetes` or similar)
- `"😀"` → often multiple bytes/tokens depending on tokenizer

Each token maps to an **embedding vector**. The model processes sequences of these vectors, predicts a probability distribution over the **next token**, samples or argmax-selects one, appends it, and repeats (**autoregressive generation**).

Why tokens matter practically:

- **Billing** — APIs charge per input and output token
- **Context limits** — Windows are measured in tokens, not words (~1 token ≈ ¾ English word on average, but varies)
- **Prompt engineering** — Formatting, JSON keys, and whitespace affect token count and sometimes model behavior

## Real-Life Example

You deploy a summarizer with a 128k context window. A user uploads a 90-page PDF (~45,000 words). You assume it fits. After conversion and system prompt overhead, the document tokenizes to 140,000 tokens—it **does not fit**. The API truncates or errors depending on configuration.

Fix: chunk the document, summarize each chunk, merge summaries (map-reduce pattern), or use a long-context model and still monitor headroom for output tokens.

## Key Takeaways

- Tokens are the atomic unit of LLM input/output and pricing
- Subword tokenization handles rare words but makes token counting non-obvious
- Generation is one token at a time; long outputs accumulate latency linearly
- Use the provider's tokenizer tools (or API metadata) to estimate costs before production

## Common Mistakes

- **Estimating by word count alone** — Code and non-English text tokenize differently
- **Ignoring output token budget** — Input + output must fit context; reserve space for the answer
- **Padding prompts with redundant prose** — Wastes tokens and money without improving quality
- **Assuming special characters are free** — Markdown tables and JSON can be surprisingly token-heavy

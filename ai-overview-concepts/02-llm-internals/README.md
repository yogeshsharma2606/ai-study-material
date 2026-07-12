# Chapter 02: LLM Internals

How large language models work under the hood—tokens, attention, sampling, limits, failures, and model families. Essential for debugging production behavior.

## Reading Order

1. [01-tokens.md](01-tokens.md) — How text becomes numbers and why token counts matter for cost and limits
2. [02-attention.md](02-attention.md) — The mechanism that lets models relate words across long spans
3. [03-temperature-and-sampling.md](03-temperature-and-sampling.md) — **Priority:** Deep dive on randomness, creativity, and reproducibility
4. [04-context-window.md](04-context-window.md) — **Priority:** Deep dive on memory limits, truncation, and long-context strategies
5. [05-hallucinations.md](05-hallucinations.md) — **Priority:** Deep dive on why models fabricate and how to mitigate
6. [06-model-families.md](06-model-families.md) — Gemini, GPT, Claude, open weights—capabilities and tradeoffs

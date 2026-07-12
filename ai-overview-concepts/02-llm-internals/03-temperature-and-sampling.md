# Temperature and Sampling

## What is it?

At each generation step, an LLM outputs a **logit vector**—raw scores for every token in the vocabulary. **Softmax** converts logits to a probability distribution. **Sampling** chooses the next token from that distribution. **Temperature** and related parameters reshape how peaked or flat that distribution is.

### The math (intuitively)

For logits \(z_i\) and temperature \(T\):

\[
P(\text{token}_i) = \frac{e^{z_i / T}}{\sum_j e^{z_j / T}}
\]

- **T → 0** (approaching zero): distribution becomes extremely peaked; highest-probability token almost always wins → **deterministic**, repetitive, "safe" completions
- **T = 1**: default calibration from training (model-dependent)
- **T > 1**: distribution flattens; lower-probability tokens gain chance → **more diverse**, creative, risky outputs

Temperature does not add "intelligence." It trades **consistency** for **variety**.

### Beyond temperature: the sampling stack

Production APIs expose a **stack** of controls. Understanding how they interact prevents misconfiguration.

| Parameter | Effect |
|-----------|--------|
| **temperature** | Global sharpness of the distribution |
| **top-k** | Consider only the k highest-probability tokens before sampling |
| **top-p** (nucleus) | Consider smallest set of tokens whose cumulative probability ≥ p |
| **seed** | Fix RNG where supported for approximate reproducibility |
| **candidateCount** | Multiple completions per request (Gemini) |

Typical combinations:

- **Extraction / JSON / code:** `temperature: 0` or very low, tight `top_p`, sometimes greedy (argmax)
- **Brainstorming / marketing:** moderate temperature (0.7–1.0), top_p 0.9–0.95
- **High-stakes factual Q&A:** low temperature **plus** grounding and verification—not low temperature alone

**Greedy decoding** (always pick argmax) minimizes local surprise but can cause **repetition loops** ("the the the"). Top-p/top-k reduce pathological low-probability token picks while preserving some diversity.

### Gemini `generationConfig` mapping

In the Gemini API, sampling lives in `generationConfig`:

```json
{
  "temperature": 0.2,
  "topP": 0.95,
  "topK": 40,
  "maxOutputTokens": 1024,
  "candidateCount": 1
}
```

- Not every model honors every field identically; check current model docs
- `maxOutputTokens` caps length—it does not control randomness but interacts with sampling (longer runs accumulate stochastic choices)

### Reproducibility reality

Even with `temperature: 0`, **exact reproducibility** across requests is not guaranteed: floating-point non-determinism on GPUs, batching, and backend updates can shift outputs slightly. For audit trails, log full prompts, configs, and model version; do not rely on bitwise-identical text.

## Real-Life Example

A team builds two endpoints from the same base prompt:

**Endpoint A — Support macro generator** (`temperature: 0.1`, `topP: 0.8`)

- Input: ticket category + policy snippet
- Expected: stable, policy-aligned paragraphs
- Result: agents trust drafts with minimal edits

**Endpoint B — Campaign headline ideas** (`temperature: 0.9`, `topP: 0.95`)

- Input: product brief
- Expected: varied phrasing for human selection
- Result: 10 distinct headlines; 2 are unusable, 3 are excellent—acceptable tradeoff

They mistakenly set Endpoint A to `temperature: 1.2` during testing "for creativity." Macros drift in tone and occasionally invent refund policies. Root cause: **wrong sampling profile for the task**, not model "hallucination" alone—though high temperature increases fabrication rates.

**Debugging playbook:**

1. Reproduce with `temperature: 0` — if output stabilizes, sampling was a major factor
2. Lower `top_p` before cranking temperature to zero—sometimes preserves slight variety without chaos
3. Separate **creative** and **factual** routes in your API gateway with different default configs

## Key Takeaways

- LLMs are probabilistic; temperature reshapes the next-token distribution
- Low temperature for structure, facts, and parsers; higher for ideation—with human filtering
- top-k and top-p prune the tail of absurd tokens; use them together thoughtfully
- Sampling choices compound over many tokens; long outputs drift more at high temperature
- Log `generationConfig` per request when diagnosing production inconsistencies

## Common Mistakes

- **Using high temperature for JSON or tool calls** — Schema violations and parse errors spike; use low temperature and response schema / constrained decoding when available
- **Setting temperature to 0 and expecting perfect facts** — Argmax reduces wording variance, not factual accuracy; hallucinations still occur
- **Changing multiple sampling params at once** — Impossible to attribute effects; tune one dimension at a time
- **Ignoring task-specific defaults** — Chat UIs often use ~0.7; your batch pipeline should not inherit chat defaults blindly
- **Assuming seed alone guarantees compliance audits** — Version model IDs and log prompts; seeds are best-effort
- **Confusing `candidateCount > 1` with ensemble quality** — Multiple samples help selection workflows; they multiply cost

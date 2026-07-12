# Chain-of-Thought (CoT)

## What is it?

**Chain-of-thought prompting** asks the model to produce **intermediate reasoning steps** before the final answer. Instead of jumping to a conclusion, the model externalizes its work: parse the problem → plan → compute → verify → answer.

Why it helps:

- Multi-step math, logic, and planning benefit from **decomposition**
- Errors become visible in the trace for logging and correction
- Final answers can be conditioned on explicit intermediate results

Two families:

**1. Zero-shot CoT** — Append a trigger phrase:

> "Let's think step by step."

Surprisingly effective on reasoning benchmarks; minimal prompt engineering cost.

**2. Few-shot CoT** — Provide exemplars where the assistant shows reasoning then conclusion:

```
Q: Roger has 5 tennis balls. He buys 2 cans of 3 balls each. How many now?
A: Roger started with 5. He bought 2×3=6. Total 5+6=11. The answer is 11.

Q: [new question]
A:
```

**3. Structured CoT (production-grade)** — Enforce sections or JSON:

```json
{
  "steps": ["...", "..."],
  "answer": "...",
  "confidence": "high|medium|low"
}
```

### When CoT helps vs hurts

| Helps | Hurts or unnecessary |
|-------|----------------------|
| Multi-hop reasoning | Simple classification |
| Ambiguous word problems | Lookup from provided quote |
| Planning (itineraries, migrations) | Strict template extraction |
| Debugging code paths | Latency-sensitive micro-tasks |

CoT increases **output tokens** → latency and cost. Use selectively per route.

### CoT and hallucination

Reasoning text can be **confabulated**: the model writes plausible steps that do not logically entail the conclusion. Mitigations:

- Require **verification step**: "Check: does the final number match step 3?"
- Use **tool execution** for arithmetic (Python sandbox) instead of mental math
- **Self-consistency**: sample multiple CoT paths; majority vote on final answer (3–5× cost)
- Hide raw CoT from end users if it leaks sensitive inference; show summary only

### Exemplar: zero-shot CoT (math word problem)

**Prompt:**

```
A café sells coffee for $4 and pastry for $3. Maria buys 2 coffees and 3 pastries.
She pays with a $20 bill. How much change does she receive?
Think step by step, then give the final answer on the last line as: ANSWER: $X
```

**Model trace (ideal):**

```
Coffee cost: 2 × $4 = $8
Pastry cost: 3 × $3 = $9
Subtotal: $8 + $9 = $17
Change from $20: $20 - $17 = $3
ANSWER: $3
```

Without CoT, models sometimes answer `$4` by mis-adding once.

### Exemplar: few-shot CoT (policy decision)

**System:** You are a returns agent. Follow policy strictly.

**Examples:**

```
Case: Item returned 45 days after purchase. Policy allows 30 days.
Reasoning:
1. Identify purchase date vs return date → 45 days elapsed
2. Policy section 2.1 → refunds within 30 days only
3. Exception list → electronics have no extension
Conclusion: DENY refund; offer store credit per section 2.4

Case: Item returned 12 days, packaging opened, electronics.
Reasoning:
1. 12 days < 30 → within window
2. Opened packaging → fee of 15% per section 3.2
3. Original price $200 → fee $30
Conclusion: APPROVE partial refund $170
```

**New case:** (user supplies facts)

The exemplars teach **policy-shaped reasoning**, not just labels.

### Exemplar: structured CoT for code migration

```text
Task: Migrate this Bash deploy script snippet to GitHub Actions.

Output format:
## Analysis
- List assumptions about current behavior

## Plan
- Numbered migration steps

## Patch
```yaml
# workflow here
```

## Risks
- What might break

Script:
[paste]
```

Structured headings prevent the model from dumping YAML without analyzing dependencies.

### CoT in agent loops

Agents chain CoT with tools:

1. **Thought:** "I need current error rate from Prometheus"
2. **Action:** `query_prometheus(...)`
3. **Observation:** result
4. **Thought:** synthesize
5. **Answer**

This is ReAct-style prompting—CoT extended with executable actions. Gemini function calling formalizes action steps.

### Evaluation tips

- Compare **accuracy with vs without CoT** on a labeled set
- Measure token cost per successful task, not accuracy alone
- Log reasoning traces internally; sample for human review
- Red-team: does CoT leak hidden system instructions to users?

## Real-Life Example

Insurance claim triage:

- **Before CoT:** 72% correct severity class; errors on multi-injury descriptions
- **After structured CoT** with sections Identify injuries → Map to severity table → Assign class: 89% correct
- Latency +40%; acceptable for async queue
- They add rule: if `confidence: low`, route to human—false autonomy reduced

Parallel experiment: self-consistency (5 samples, majority vote) hits 93% but 5× cost—reserved for claims above $50k.

## Key Takeaways

- CoT elicits intermediate steps; best for multi-step logic and planning
- Zero-shot triggers are cheap; few-shot exemplars teach domain-specific reasoning shape
- Structured output sections make traces parseable and auditable
- Reasoning text can lie; verify with tools, checks, or human review
- Balance accuracy gains against token cost and latency

## Common Mistakes

- **Showing raw CoT to customers** — May expose internal policy or ugly corrections; summarize instead
- **CoT for everything** — Wastes tokens on trivial extractions
- **No final-answer delimiter** — Hard to parse; use `ANSWER:` or JSON field
- **Trusting arithmetic in CoT** — Always use calculator tools for money and safety-critical numbers
- **Examples with flawed reasoning** — Model mimics bad logic confidently
- **Leaking CoT into JSON fields** — Separate `reasoning` from machine-consumed `decision` if downstream parses JSON
- **Self-consistency without budget cap** — Cost explodes in production traffic

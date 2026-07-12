# Few-Shot Prompting

## What is it?

**Few-shot prompting** includes a small number of **input → output examples** in the prompt so the model infers the task pattern without weight updates. Zero-shot = no examples; one-shot = one example; few-shot = typically 2–5 diverse examples.

Effective examples are:

- **Representative** of real inputs (edge cases included)
- **Consistent** in format (same keys, same tone)
- **Correct** — wrong labels teach wrong behavior
- **Diverse** — cover variations without redundancy

```
Example 1
Input: "Refund my order #123"
Output: {"intent": "refund", "order_id": "123"}

Example 2
Input: "Where is my package?"
Output: {"intent": "shipping_status", "order_id": null}

Now classify:
Input: "Cancel subscription immediately"
Output:
```

## Real-Life Example

Extracting meeting action items:

- 4 few-shot examples: different owners, dates, ambiguous vs explicit deadlines
- After adding an example where "ASAP" maps to `deadline: null` with note, false urgent dates drop 60%
- Too many examples (12+) crowded out RAG context; optimal was 3–5 for their 8k window

## Key Takeaways

- Examples steer format and heuristics faster than prose instructions alone
- Quality beats quantity; one wrong example damages reliability
- Balance few-shot token cost against retrieved context needs

## Common Mistakes

- **Near-duplicate examples** — Waste tokens without teaching new patterns
- **Examples that contradict system rules** — Model averages conflicting signals
- **Label inconsistency** — "refund" vs "REFUND" vs "Billing-Refund" across shots
- **Few-shot for knowledge** — Examples teach format, not facts; use RAG for domain data

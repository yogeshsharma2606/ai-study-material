# Prompt Anatomy

## What is it?

A production prompt is usually assembled from **layers**, not a single string:

1. **System instruction** — Role, policies, tone, safety rules, output contract. Highest authority in well-designed apps.
2. **Context / grounding** — Retrieved documents, tool results, user profile facts (with provenance).
3. **User message** — The immediate task or question.
4. **Format spec** — JSON schema, markdown sections, word limits, citation format.
5. **Examples** (optional) — Few-shot demonstrations of input → output.

Order and delimiters matter. Use clear markers:

```
### POLICY
...

### CONTEXT
...

### TASK
...
```

Models attend strongly to beginnings and ends; put **non-negotiable rules** in system instruction and **repeat critical constraints** near the final user question.

## Real-Life Example

Ticket triage prompt:

- **System:** Classify into {billing, technical, account}; never invent ticket IDs; output JSON only
- **Context:** Last 3 messages in thread (verbatim)
- **User:** Latest customer message
- **Format:** `{ "category": "...", "confidence": 0.0-1.0, "summary": "..." }`

Separating policy from context prevents customer text from overriding category definitions when phrased aggressively.

## Key Takeaways

- Decompose prompts into system, context, task, and format
- System instruction carries durable rules; user message carries volatile input
- Delimiters reduce bleed between sections
- Repeat mission-critical constraints at the end for long contexts

## Common Mistakes

- **Dumping everything in one paragraph** — Model conflates instructions with data
- **Burying output format** — Put schema early or in system role
- **Contradictory instructions** — "Be brief" and "explain in extreme detail" in same prompt
- **Stale system prompt** — Product policy changes but prompt file not versioned

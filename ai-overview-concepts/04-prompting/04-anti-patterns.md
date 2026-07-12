# Anti-Patterns

## What is it?

**Prompt anti-patterns** are recurring structures that predictably degrade model output, security, or maintainability. Recognizing them speeds debugging.

Common anti-patterns:

| Anti-pattern | Symptom |
|--------------|---------|
| **Kitchen sink prompt** | 4 pages of mixed rules, lore, and examples; model ignores middle |
| **Vague success criteria** | "Make it good" → inconsistent quality |
| **Prompt lottery** | Random tweaks without eval when quality drops |
| **Format afterthought** | Model returns prose when you needed JSON |
| **Hostile user equals system** | User text placed above system rules without delimiters |
| **Permanent few-shot stale data** | Examples reference old API version |
| **Negative-only instructions** | Long list of "don't do X" without positive procedure |
| **Assumed world knowledge** | Internal acronyms never defined |

Refactor toward: modular templates, version control, eval harness, positive procedures ("do X then Y").

## Real-Life Example

Team debugs "model won't return JSON":

- Anti-pattern found: prompt says "respond in JSON" at top, but ends with "explain your reasoning in friendly paragraphs"
- Model optimizes for the last instruction
- Fix: system role enforces JSON-only; reasoning moved to separate internal call or `reasoning` field in schema

## Key Takeaways

- Smell: growing prompt size without metric improvement
- Positive steps outperform long don't lists
- Last instructions weigh heavily—put format requirements near the end or in system role
- Version and test prompts like code

## Common Mistakes

- **Copy-pasting Stack Overflow prompts** — Domain mismatch
- **No eval set** — Cannot tell if change helped
- **Multiple owners editing one string** — Use template files and review
- **Encoding business rules only in prose** — Critical rules belong in code or database validators too

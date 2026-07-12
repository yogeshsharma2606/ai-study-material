# AI vs Automation

## What is it?

**Automation** executes predefined steps reliably: if the invoice total exceeds $10,000, route to manager approval. The logic is explicit, testable, and deterministic.

**AI (especially GenAI)** handles **ambiguous, variable inputs** where writing every rule is impractical: summarize this PDF, classify sentiment in free-form reviews, generate SQL from a natural language question.

| Dimension | Traditional automation | AI / GenAI |
|-----------|------------------------|------------|
| Input | Structured, predictable | Unstructured, noisy |
| Logic | Human-defined rules | Learned from data |
| Output | Fixed formats | Variable natural language or content |
| Failure mode | Wrong branch taken | Plausible but wrong content |
| Auditability | High (trace the rule) | Lower (probabilistic) |

The best systems **combine both**: automation for workflows, compliance, and integrations; AI for interpretation and generation at decision points.

## Real-Life Example

**Expense report processing:**

- **Automation:** OCR extracts amounts; workflow sends reports over $500 to finance; ERP integration posts approved entries.
- **AI:** Reads receipt descriptions ("team dinner at conference") and suggests expense category when OCR is messy; flags policy violations described in prose ("alcohol not covered").

If you used only automation, every new vendor name or ambiguous memo breaks the pipeline. If you used only AI, you would lack guaranteed audit trails and deterministic approvals. Hybrid design: AI proposes, automation enforces thresholds and records decisions.

## Key Takeaways

- Use automation when rules are stable and mistakes are costly in predictable ways
- Use AI when language, vision, or variability dominate and rules would explode in complexity
- Prefer **AI-in-the-loop** over **AI-as-the-loop** for regulated or customer-facing flows
- Measure both: automation KPIs (latency, error rate) and AI KPIs (hallucination rate, human edit distance)

## Common Mistakes

- **Using LLMs for pure math or authoritative ledger logic** — Use calculators, databases, and code execution instead
- **Automating with AI what should be a simple regex** — Email validation does not need a transformer
- **No fallback path** — When confidence is low or the model refuses, route to human or deterministic handler
- **Assuming AI replaces RPA** — Robotic process automation still wins for repetitive UI clicks with stable layouts

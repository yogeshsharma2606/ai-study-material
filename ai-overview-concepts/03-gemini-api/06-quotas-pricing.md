# Quotas and Pricing

## What is it?

Gemini API usage is metered primarily by **tokens** (input and output may have different rates). **Quotas** cap requests per minute (RPM), tokens per minute (TPM), and daily volume per project or API key tier.

Pricing dimensions:

- Model tier (Flash vs Pro)
- Input vs output tokens
- Multimodal inputs (images may count as token equivalents)
- Optional features (context caching, batch API discounts)

Free tiers exist for experimentation with lower limits; production requires billing account and quota increases for scale.

Operational practices:

1. **countTokens** before batch jobs to estimate spend
2. **Cache** stable long prefixes (system + docs) when supported
3. **Batch API** for offline workloads tolerant of delay
4. **Alerting** at 50/80/100% of budget
5. **Per-tenant rate limits** in your gateway to protect shared quota

Google Cloud console exposes quota metrics; AI Studio shows usage for API key workflows.

## Real-Life Example

SaaS with 500 customers on shared infrastructure:

- Each customer tier: 100 RPM cap at application layer
- Nightly batch summarization uses Batch API at 50% cost reduction
- Prompt compression removes redundant policy text—saves 2M tokens/day
- Dashboard: cost per customer = allocated tokens × price / successful tasks

Finance approves margin because unit economics are tracked, not guessed.

## Key Takeaways

- Tokens drive cost; optimize prompts and model tier before negotiating quota
- Layer your own rate limits atop provider quotas for fairness
- Monitor usage_metadata on every response for attribution

## Common Mistakes

- **No retry backoff on 429** — Thundering herd worsens rate limits; exponential backoff + jitter
- **Retrying huge prompts blindly** — Doubles cost; fix root cause first
- **Ignoring output token charges** — Verbose system prompts that elicit long answers add up
- **Production on free tier** — Sudden hard stops at traffic spikes

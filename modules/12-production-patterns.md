# Module 12 — Production Patterns

## TL;DR

Shipping LLM apps to **10k users** requires the same discipline as any high-traffic API — plus LLM-specific concerns. Implement **retries with exponential backoff** for 429/5xx, **rate limiting** per user and globally, **observability** (traces, token usage, latency), **guardrails** (input/output filters, PII redaction), **caching** (embeddings, completions), and **fallbacks** (cheaper model, cached answer, graceful degradation). The lab ties vector DB patterns to production retrieval at scale; this module covers everything that keeps the service up when models, quotas, and prompts all move at once.

## Concept

A demo calls `Generate` in a `main` function. Production wraps that in **reliability layers**:

```
Request → Auth → Rate limit → Guardrails in → Cache lookup → LLM → Guardrails out → Log/trace → Response
                ↓ miss                              ↓ fail
              Queue                             Fallback path
```

### Core patterns

| Pattern | Problem solved |
|---------|----------------|
| **Retries + backoff** | Transient 429, 503, network blips |
| **Rate limits** | Quota exhaustion, cost runaway, abuse |
| **Timeouts** | Hung upstream model or tool |
| **Circuit breaker** | Cascade failure when provider degraded |
| **Idempotency keys** | Duplicate charges on retry |
| **Observability** | Debug "why did it hallucinate Tuesday?" |
| **Guardrails** | Injection, toxic output, PII leak |
| **Caching** | Latency and cost at 10k users |
| **Fallbacks** | Partial outage still serves degraded UX |

### LLM-specific observability

Log per request (PII-redacted):

- `trace_id`, `user_id`, `session_id`
- Model name, prompt version hash
- Input/output **token counts** and estimated cost
- Latency breakdown: retrieval, generate, tools
- Retrieval doc IDs, tool calls and results
- Guardrail trigger reason if blocked

Tools: OpenTelemetry, Langfuse, LangSmith, Datadog LLM Observability, custom Prometheus metrics (`llm_tokens_total`, `llm_latency_seconds`).

### Guardrails

**Input:** max length, prompt injection detection, block secrets patterns, allowlist intents.

**Output:** JSON schema validation, toxicity classifier, factuality check for RAG, refuse medical/legal templates.

**Human escalation:** confidence below threshold → queue for review.

Guardrails are not optional at 10k users — adversarial and accidental misuse scale with traffic.

## How It Really Works (Internals)

### Request path at scale

```mermaid
flowchart TD
    client["10k users"] --> lb["Load balancer"]
    lb --> api["API gateway"]
    api --> rl["Rate limiter (token bucket)"]
    rl --> auth["AuthN / AuthZ"]
    auth --> gin["Input guardrails"]
    gin --> cache{"Semantic cache hit?"}
    cache -->|Hit| out["Response"]
    cache -->|Miss| rag["Vector DB retrieval"]
    rag --> llm["LLM generate"]
    llm --> retry{"Error?"}
    retry -->|429/503| backoff["Exponential backoff"]
    backoff --> llm
    retry -->|OK| gout["Output guardrails"]
    retry -->|Hard fail| fb["Fallback model / static response"]
    gout --> log["Trace + metrics"]
    fb --> log
    log --> out
```

### Retries and rate limits

**Retry policy** (already in `internal/gemini/client.go`):

- Retry only **idempotent read-like** generates (or use idempotency keys for writes)
- Backoff: 1s, 2s, 4s with jitter
- Cap attempts (3–5)
- Do not retry 400-class client errors

**Rate limiting layers:**

| Layer | Limit | Purpose |
|-------|-------|---------|
| Per user | 20 req/min | Fairness, abuse |
| Per API key | Provider quota | Avoid 429 storm |
| Global | Cost budget | Finance cap |
| Concurrent | 100 in-flight | Protect memory |

Use token bucket or leaky bucket; return `429` with `Retry-After`.

### Caching strategies

| Cache | Key | TTL |
|-------|-----|-----|
| **Exact prompt** | hash(prompt + model) | Short (minutes) |
| **Embedding** | hash(text) | Long (days) |
| **Semantic** | embedding similarity > 0.95 | Medium |
| **RAG retrieval** | hash(query + index version) | Until reindex |

At 10k users, **embedding cache** alone can cut cost 40% for repeated FAQ queries.

**Invalidation:** Bump `prompt_version` or `index_version` in cache key on deploy.

### Fallback hierarchy

1. Primary model (`gemini-2.0-flash`)
2. Secondary model (smaller/cheaper or different provider)
3. Cached top FAQ answer
4. Static: "We're experiencing high load; try again shortly"
5. Human handoff queue for paid tier

Never infinite retry into bankruptcy — **cost circuit breaker** when hourly spend exceeds budget.

### Vector DB at production scale

Lab [10-vector-db](../labs/10-vector-db/README.md) covers Qdrant patterns that matter at 10k users:

- Collection per tenant or metadata filter for isolation
- HNSW params: trade recall vs latency
- Batch upsert on index rebuild
- Health checks and replication for HA
- Query timeout + fallback to keyword search

## Why / When / Trade-offs

**Apply full production patterns when:**

- External users depend on uptime
- API bills scale with traffic
- Compliance requires audit logs and data handling

**Defer complexity when:**

- Internal prototype with < 10 users
- Human reviews every output

**Trade-offs:**

| Decision | Upside | Downside |
|----------|--------|----------|
| Aggressive caching | Fast, cheap | Stale answers after doc update |
| Strict guardrails | Safety | False positives frustrate users |
| Multi-provider fallback | Resilience | Inconsistent answer style |
| Sync generate | Simple | Blocks under load → use queue + SSE |
| Log full prompts | Debuggable | PII risk → redact and sample |

**10k users math:** 10k DAU × 5 questions = 50k requests/day. At 2k input + 500 output tokens × $0.10/1M (illustrative) ≈ manageable but **retries, cache misses, and eval traffic multiply cost** — model observability is a finance requirement.

## Real-Life Scenario

**10k-user product Q&A** — Launch week traffic spikes; on-call sees 429s, p95 latency 12s, support reports "wrong answers after doc update."

**Incidents and fixes:**

1. **429 storm** — No client backoff; retry loops amplify traffic. → Exponential backoff, request queue, per-user rate limit 30/min.

2. **Cost spike** — Identical FAQ embedding recomputed every request. → Redis embedding cache; 60% cost drop.

3. **Stale cache** — Marketing updated pricing PDF; cache served old answer 4 hours. → Cache key includes `content_version`; purge on webhook from CMS.

4. **Silent tool failures** — Weather tool timeout; model guessed. → Tool timeout 3s, structured error to model, alert on tool error rate > 5%.

5. **No traces** — Cannot reproduce bad answer. → OpenTelemetry span per request with `retrieval_ids`, `prompt_version`, token usage.

6. **PII in logs** — Email addresses in prompts logged to Splunk. → Input redaction regex + log sampling.

SLO after hardening: **99.5% availability**, p95 < 3s, faithfulness eval ≥ 93% on nightly run.

## Gotchas

- **Retry without jitter** — Thundering herd synchronizes on provider.
- **Non-idempotent retries** — Double ticket creation. Use idempotency keys.
- **Unbounded context** — Large RAG + history → slow + expensive + failures. Token budget enforcement.
- **Guardrail bypass via encoding** — Base64, multilingual injection. Layer defenses; don't trust one regex.
- **Cache poisoning** — Attacker seeds bad semantic cache entry. Authenticate cache scope per tenant.
- **Missing health checks** — Vector DB half-degraded → empty retrieval → confident hallucination. Monitor retrieval count.
- **Fallback worse than error** — Wrong cheap model on medical app. Domain-specific fallback policy.
- **Observability sampling 100% at 10k users** — Prohibitively expensive. Sample 1–10% with full capture on errors.

## Interview Q&A

**Q: How do you handle 429 rate limits from the LLM provider?**
A: Exponential backoff with jitter, cap retries, client-side rate limiting to stay under quota, queue excess traffic, and scale across keys or models only within provider terms. Monitor 429 rate as leading indicator.

**Q: What do you log for LLM requests in production?**
A: Trace ID, model, prompt/version hash, latency breakdown, token counts, retrieval IDs, tool calls, guardrail actions, error class — not raw PII unless strictly necessary and compliant.

**Q: How does caching work for non-deterministic LLMs?**
A: Cache embeddings and retrieval results deterministically; cache completions for exact or semantically similar prompts with TTL and version keys; use temperature 0 for cacheable paths; invalidate on content or prompt change.

**Q: Design guardrails for a customer-facing support bot.**
A: Input length limits, injection detection, PII handling policy, output toxicity filter, RAG faithfulness check or abstention, block unauthorized actions, escalation path for low confidence.

**Q: How do you serve 10k concurrent users?**
A: Stateless API behind LB, async queue for long jobs, rate limits, connection pooling to vector DB, embedding cache, horizontal pod autoscaling on CPU/latency, circuit breakers to provider, multi-region if SLA requires.

## Try It

**Lab:** [10-vector-db](../labs/10-vector-db/README.md)

```bash
docker compose up -d   # Qdrant
go run ./labs/10-vector-db
```

Production-style client wrapper with retries (from shared `internal/gemini`):

```go
func (c *Client) Generate(ctx context.Context, contents []*genai.Content, cfg *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
    var lastErr error
    for attempt := 0; attempt < maxRetries; attempt++ {
        resp, err := c.API.Models.GenerateContent(ctx, c.Model, contents, cfg)
        if err == nil {
            return resp, nil
        }
        lastErr = err
        if !isRetryable(err) || attempt == maxRetries-1 {
            break
        }
        time.Sleep(time.Duration(1<<attempt) * time.Second) // 1s, 2s, 4s
    }
    return nil, fmt.Errorf("generate failed after %d attempts: %w", maxRetries, lastErr)
}

func isRetryable(err error) bool {
    msg := strings.ToLower(err.Error())
    return strings.Contains(msg, "429") || strings.Contains(msg, "503") ||
        strings.Contains(msg, "resource exhausted")
}
```

Rate limit + cache sketch:

```go
func handleQuery(ctx context.Context, userID, query string) (string, error) {
    if !limiter.Allow(userID) {
        return "", ErrRateLimited
    }
    if ans, ok := cache.Get(queryKey(query)); ok {
        metrics.CacheHits.Inc()
        return ans, nil
    }
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    answer, err := ragPipeline(ctx, query)
    if err != nil {
        return fallbackStaticFAQ(query), nil // degraded mode
    }
    cache.Set(queryKey(query), answer, 15*time.Minute)
    return answer, nil
}
```

**Exercise ideas:**

- Add OpenTelemetry span around generate + embed calls
- Implement circuit breaker: 5 failures in 1 min → open 30s
- Wire Prometheus counters for tokens and cache hit rate

## Further Reading

- [Google Gemini production best practices](https://ai.google.dev/gemini-api/docs/best-practices)
- [OpenAI rate limits and production](https://platform.openai.com/docs/guides/rate-limits)
- [OpenTelemetry semantic conventions for GenAI](https://opentelemetry.io/docs/specs/semconv/gen-ai/)
- [AWS / Azure LLM architecture patterns](https://docs.aws.amazon.com/prescriptive-guidance/latest/gen-ai-lifecycle/)
- [Qdrant production checklist](https://qdrant.tech/documentation/guides/configuration/)
- [Circuit breaker pattern (Martin Fowler)](https://martinfowler.com/bliki/CircuitBreaker.html)
- [OWASP LLM Top 10](https://owasp.org/www-project-top-10-for-large-language-model-applications/)


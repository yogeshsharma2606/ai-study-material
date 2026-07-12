# Module 3 — Gemini API Fundamentals

## 1. TL;DR

The Gemini API lets you call Google's generative models over HTTPS. You authenticate with an **API key** from Google AI Studio. The default workhorse model in this repo is **`gemini-2.0-flash`** — fast, capable, cost-effective for most labs.

Core call: **`GenerateContent`** — send a slice of `Content` (role + parts), get text back. Use **`GenerateContentStream`** for token-by-token output. Tune behavior with **`GenerateContentConfig`**: `Temperature`, `TopP`, `TopK`, `MaxOutputTokens`, stop sequences.

Never commit API keys. Load from environment (`GEMINI_API_KEY`). The shared `internal/gemini` client handles retries on 429/5xx.

---

## 2. Concept

### API keys

| Rule | Detail |
|------|--------|
| **Get key** | [Google AI Studio](https://aistudio.google.com/apikey) |
| **Store** | `.env` file, secret manager in production |
| **Never** | Commit to git, embed in frontend JS, log in plaintext |
| **Rotate** | If leaked, revoke immediately in AI Studio |

This repo loads keys via `godotenv` in `internal/gemini/client.go`. Copy `.env.example` → `.env`.

### Models

| Model | Best for |
|-------|----------|
| `gemini-2.0-flash` | General text, fast iteration, labs default |
| `gemini-2.0-flash-lite` | High volume, simpler tasks |
| `text-embedding-004` | Embedding vectors for search/RAG |

Check the [models page](https://ai.google.dev/gemini-api/docs/models/gemini) for current context limits and pricing.

### GenerateContent

The fundamental request shape in the Go SDK (`google.golang.org/genai`):

```go
contents := []*genai.Content{
    genai.NewContentFromText("Your prompt here", genai.RoleUser),
}
resp, err := client.Models.GenerateContent(ctx, "gemini-2.0-flash", contents, config)
text := resp.Text()
```

`Content` has a **role** (`user`, `model`) and **parts** (text, images, etc.). Multi-turn chat = append user and model contents to the slice.

### Streaming

Streaming returns tokens as they are generated — better perceived latency for long answers.

```go
stream := client.Models.GenerateContentStream(ctx, model, contents, config)
for resp, err := range stream {
    fmt.Print(resp.Text())
}
```

Use streaming for chat UIs; use non-streaming for batch jobs where you need the full response before parsing.

### GenerationConfig parameters

| Parameter | Range | Effect |
|-----------|-------|--------|
| **Temperature** | 0.0–2.0 | Randomness. 0 = greedy/deterministic. 1+ = creative |
| **TopP** | 0.0–1.0 | Nucleus sampling — sample from smallest set of tokens whose cumulative probability ≥ P |
| **TopK** | 1–40+ | Only consider top K tokens each step |
| **MaxOutputTokens** | model limit | Cap response length |
| **StopSequences** | strings | Halt generation when sequence appears |

**Practical defaults:**
- Extraction / RAG answers: `temperature=0.1`, `top_p=0.95`
- Creative copy: `temperature=0.8–1.0`
- Don't tune all three wildly at once — start with temperature

---

## 3. How It Really Works

```mermaid
flowchart LR
    subgraph Your App
        ENV[".env / GEMINI_API_KEY"]
        WRAP["internal/gemini.Client"]
    end

    subgraph SDK["google.golang.org/genai"]
        GC[GenerateContent]
        GS[GenerateContentStream]
        EC[EmbedContent]
    end

    subgraph Google
        API[Gemini API HTTPS]
        MODEL[(gemini-2.0-flash)]
    end

    ENV --> WRAP
    WRAP --> GC
    WRAP --> GS
  WRAP --> EC
    GC --> API
    GS --> API
    EC --> API
    API --> MODEL
    MODEL --> API
    API --> WRAP
```

**Retry logic:** The shared client retries up to 3 times on 429 (rate limit) and 5xx errors with exponential backoff. Transient failures are common at scale — always handle errors in application code too.

**Backend:** `genai.BackendGeminiAPI` targets the Google AI (API key) backend. Vertex AI uses different auth (GCP service account).

---

## 4. Why / When / Trade-offs

### Why Gemini API vs self-hosting

| Gemini API | Self-hosted open model |
|------------|----------------------|
| No GPU ops | You manage infra |
| Latest models day one | Model choice/fixation |
| Per-token billing | Fixed GPU cost |
| Data handling terms apply | Full data control |

### When to stream

- Interactive chat, CLI demos, any UI where users wait on output
- Skip streaming for structured JSON you parse programmatically (simpler error handling)

### When to adjust temperature

| Task | Temperature |
|------|-------------|
| A/B ad copy variants | 0.9–1.2 |
| Legal summary from doc | 0.0–0.2 |
| Code generation | 0.2–0.4 |
| Brainstorming | 0.8–1.0 |

### Trade-offs

| Higher temperature | Lower temperature |
|-------------------|-------------------|
| More diverse outputs | Repeatable outputs |
| Brand voice variety | Factual consistency |
| Risk of format drift | Risk of bland copy |

---

## 5. Real-Life Scenario

**Company:** BloomSkincare D2C brand launching a vitamin C serum.

**Goal:** Generate 20 ad copy variants for Meta A/B testing — headline (≤40 chars) + primary text (≤125 chars).

**Approach:**

1. **Base prompt** with brand voice constraints:
   ```
   Brand: BloomSkincare. Tone: science-backed, warm, never medical claims.
   Product: Vitamin C serum, 15% L-ascorbic acid, $32.
   Output JSON: {"headline":"...","primary_text":"..."}
   ```

2. **Run batch at temperature 0.0** — get one safe baseline

3. **Run 19 more at temperature 1.0, top_p 0.95** — diverse variants

4. **Programmatic validation** (not LLM):
   - Reject if headline > 40 chars
   - Reject if contains "cure", "FDA approved", "miracle"
   - Reject duplicate headlines (cosine similarity > 0.9)

5. **Human marketing review** — pick 5 for live test

**Results:** Variant 7 (high-temp) won: "Glow is a science" / "15% vitamin C your dermatologist would actually recommend." Variant 2 (temp 0.0) was accurate but dull: "Vitamin C Serum for Daily Use."

**Lesson:** Same API, same model — `GenerationConfig` is your creative dial. Validation stays in code.

---

## 6. Gotchas & Failure Modes

| Gotcha | Symptom | Fix |
|--------|---------|-----|
| Missing API key | `GEMINI_API_KEY is not set` | Copy `.env.example`, add key |
| Rate limits (429) | Burst failures | Backoff, request quota increase, cache |
| No MaxOutputTokens | Truncated JSON mid-object | Set max tokens generously; validate parse |
| Temperature 0 ≠ identical | Still slight variance | Accept or use seed if supported |
| Streaming + JSON | Partial invalid JSON | Buffer full response before parse |
| Wrong model string | 404 model not found | Copy exact ID from docs |
| Logging prompts with PII | Compliance breach | Redact before logs |

**Failure mode — key in frontend:** Developer puts API key in React app. Key scraped within hours. **Fix:** Backend proxy only.

**Failure mode — infinite retry storm:** App retries 429 without backoff, makes quota worse. **Fix:** Exponential backoff + circuit breaker.

---

## 7. Interview Q&A

**Q: How do you authenticate to the Gemini API?**

A: API key in the `x-goog-api-key` header (SDK handles this). Key from Google AI Studio, stored server-side in environment or secret manager. Never expose client-side.

*Follow-up: How is Vertex AI different?*
Vertex uses GCP IAM/service accounts, VPC options, enterprise SLAs. Same models, different auth and billing path.

---

**Q: Explain temperature, top_p, and top_k.**

A: Temperature scales randomness of token selection. Top_p (nucleus) samples from the smallest high-probability subset. Top_k limits candidates to K tokens. Usually tune temperature first.

*Follow-up: For a JSON extraction task?*
temperature=0, explicit schema in prompt, validate with `json.Unmarshal`, retry on failure.

---

**Q: When would you use streaming?**

A: User-facing generation where perceived latency matters — chat, copilots, CLI. Skip for batch ETL where I need complete output before processing.

---

**Q: How do you handle API failures in production?**

A: Retry transient errors with exponential backoff, cap retries, circuit breaker, fallback message, alert on error rate. Log request ID, not full prompt if sensitive.

---

## 8. Try It

**Lab:** [01-text-generation](../labs/01-text-generation/)

```bash
cd labs/01-text-generation
go run .
```

Minimal snippet — temperature A/B:

```go
client, _ := gemini.New(ctx)
prompt := "Write a 2-sentence tagline for a reusable water bottle for hikers."

for _, temp := range []float32{0.0, 0.7, 1.2} {
    cfg := &genai.GenerateContentConfig{Temperature: genai.Ptr(temp)}
    text, _ := client.GenerateText(ctx, prompt, cfg)
    fmt.Printf("temp=%.1f → %s\n\n", temp, text)
}
```

The lab also demonstrates `GenerateContentStream` — run it and watch tokens arrive incrementally.

---

## 9. Further Reading

- [Gemini API docs](https://ai.google.dev/gemini-api/docs)
- [API keys](https://ai.google.dev/gemini-api/docs/api-key)
- [Text generation](https://ai.google.dev/gemini-api/docs/text-generation)
- [Models](https://ai.google.dev/gemini-api/docs/models/gemini)
- [Safety settings](https://ai.google.dev/gemini-api/docs/safety-settings)

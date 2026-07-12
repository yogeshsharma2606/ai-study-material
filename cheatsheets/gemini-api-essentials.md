# Gemini API Essentials (Go)

Quick reference for the patterns used throughout this repo. All snippets assume the shared client in `internal/gemini`.

---

## Authentication

```bash
# .env (repo root)
GEMINI_API_KEY=your-key-here
```

```go
client, err := gemini.New(ctx) // loads .env, validates key, returns *gemini.Client
```

The client wraps `google.golang.org/genai` with defaults: `gemini-2.0-flash` for generation, `text-embedding-004` for embeddings, and 3-attempt exponential backoff on 429/5xx.

---

## Models (study guide defaults)

| Model | Use case | Notes |
|-------|----------|-------|
| `gemini-2.0-flash` | General text generation, RAG answers, tools | Fast, cost-effective default |
| `text-embedding-004` | Semantic search, RAG indexing | 768-dim vectors; use same model for index + query |
| `gemini-2.0-flash-lite` | High-volume, simple tasks | Lower cost; check current quota |

Always pin model names in production — do not rely on SDK defaults across deploys.

---

## GenerateContent — minimal

```go
text, err := client.GenerateText(ctx, "Summarize Go interfaces in 2 sentences.", nil)
```

## GenerateContent — with config

```go
cfg := &genai.GenerateContentConfig{
    Temperature:     genai.Ptr(float32(0.2)),  // low = factual
    MaxOutputTokens: genai.Ptr(int32(512)),
    TopP:            genai.Ptr(float32(0.95)),
    TopK:            genai.Ptr(float32(40)),
    StopSequences:   []string{"---"},
}
text, err := client.GenerateText(ctx, prompt, cfg)
```

## Multi-turn (roles)

```go
contents := []*genai.Content{
    genai.NewContentFromText("You are a concise SRE assistant.", genai.RoleUser),
    genai.NewContentFromText("Understood.", genai.RoleModel),
    genai.NewContentFromText("How do I check pod logs?", genai.RoleUser),
}
resp, err := client.Generate(ctx, contents, nil)
```

## Streaming

```go
stream := client.API.Models.GenerateContentStream(ctx, client.Model, contents, cfg)
for resp, err := range stream {
    if err != nil { log.Fatal(err) }
    fmt.Print(resp.Text())
}
```

---

## GenerationConfig field guide

| Field | Effect | Typical values |
|-------|--------|----------------|
| `Temperature` | Randomness of token sampling | `0.0` extraction/JSON · `0.2–0.5` RAG · `0.7` chat · `1.0+` creative |
| `MaxOutputTokens` | Cap on response length | Set explicitly to control cost and runaway CoT |
| `TopP` | Nucleus sampling — limit cumulative probability mass | `0.9–0.95`; lower = more focused |
| `TopK` | Limit candidate tokens per step | `40` default range; rarely tune alone |
| `StopSequences` | Halt generation at delimiter | Useful for `"Answer:"` parsing |
| `ResponseMIMEType` | Force JSON output | `"application/json"` + schema (Lab 08) |
| `ResponseSchema` | Structured output shape | `genai.Schema` with `Type`, `Properties`, `Required` |

**Rule of thumb:** tune `Temperature` first; add `MaxOutputTokens` for cost control; use schema for machine-readable output.

---

## EmbedContent

### Single text

```go
vec, err := client.Embed(ctx, "How do I reset MFA?")
// []float32 length 768 for text-embedding-004
```

### Batch (preferred for indexing)

```go
texts := []string{"chunk one", "chunk two", "chunk three"}
vectors, err := client.EmbedBatch(ctx, texts)
```

### Cosine similarity (in-repo helper)

```go
score := gemini.CosineSimilarity(queryVec, docVec) // 1.0 = identical direction
```

Embed query and documents with the **same model**. Normalize vectors if your vector DB expects it (Qdrant cosine metric handles unnormalized for most cases).

---

## Function calling (outline)

```go
decl := &genai.FunctionDeclaration{
    Name:        "get_weather",
    Description: "Get current weather for a city",
    Parameters: &genai.Schema{
        Type: genai.TypeObject,
        Properties: map[string]*genai.Schema{
            "city": {Type: genai.TypeString},
        },
        Required: []string{"city"},
    },
}
cfg := &genai.GenerateContentConfig{
    Tools: []*genai.Tool{{FunctionDeclarations: []*genai.FunctionDeclaration{decl}}},
}
resp, err := client.Generate(ctx, contents, cfg)
// Inspect resp.Candidates[0].Content.Parts for FunctionCall
```

Execute the function in your Go code, append the result as a `FunctionResponse` part, and call `Generate` again.

---

## Error handling patterns

| Error | Meaning | Action |
|-------|---------|--------|
| `429` / `RESOURCE_EXHAUSTED` | Rate limit or quota | Backoff (client retries 3×); reduce batch size |
| `400` / invalid argument | Bad schema, too many tokens | Count tokens; shrink prompt |
| `403` | Bad or restricted API key | Verify key in AI Studio |
| `500` / `503` | Transient server error | Retry with backoff |

```go
if err != nil {
    log.Printf("gemini error: %v", err)
    // surface user-friendly message; never leak API key
}
```

---

## Context and token budgeting

Before sending large prompts:

1. Estimate tokens (~4 chars/token for English prose).
2. Reserve headroom for output (`MaxOutputTokens`).
3. Chunk documents (Lab 04) instead of stuffing full PDFs.
4. Truncate conversation history oldest-first (Lab 07).

---

## Repo layout

```
internal/gemini/client.go   # Shared client, Generate, Embed, CosineSimilarity
internal/chunk/chunk.go     # Paragraph / fixed-size chunking
internal/vector/memory.go   # In-memory vector store (Lab 05)
labs/10-vector-db/main.go   # Qdrant gRPC client (Lab 10)
labs/NN-*/main.go           # Runnable examples
```

Run any lab: `go run ./labs/03-embeddings` from repo root (with `.env` present).

---

## Further reading

- [Module 3 — Gemini API Fundamentals](../modules/03-gemini-api-fundamentals.md)
- [Generate Content API](https://ai.google.dev/gemini-api/docs/text-generation)
- [Embeddings API](https://ai.google.dev/gemini-api/docs/embeddings)
- [Go SDK reference](https://pkg.go.dev/google.golang.org/genai)

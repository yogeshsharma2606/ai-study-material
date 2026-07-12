# Lab 01 — Text Generation & Temperature

Compare deterministic vs creative output and try streaming.

## Objectives

- Call `GenerateContent` with different `temperature` values
- Observe how sampling affects ad copy
- Stream tokens with `GenerateContentStream`

## Steps

```bash
go run ./labs/01-text-generation
```

## Expected Output

Three tagline variants (low/medium/high temperature) plus a streamed bullet summary.

## Related Module

[Module 3 — Gemini API Fundamentals](../../modules/03-gemini-api-fundamentals.md) · [temperature handbook](../../ai-overview-concepts/02-llm-internals/03-temperature-and-sampling.md)

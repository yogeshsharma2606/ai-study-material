# Lab 05 — RAG with Citations & Anti-Hallucination

Build an in-memory RAG pipeline and compare grounded vs ungrounded answers.

## Objectives

- Chunk, embed, and retrieve handbook sections
- Augment prompts with retrieved context
- Require citations and observe reduced hallucination

## Steps

```bash
go run ./labs/05-rag
```

## Expected Output

Unguarded answer (may guess) vs RAG answer citing `chunk-N` with "12 weeks".

## Related Module

[Module 7 — RAG](../../modules/07-rag.md)

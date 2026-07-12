# Lab 03 — Embeddings & Semantic Search

Embed support tickets and rank them by similarity to a user query.

## Objectives

- Call `EmbedContent` via the shared client
- Compute cosine similarity
- See semantic match ("MFA" ≈ "two-factor authentication")

## Steps

```bash
go run ./labs/03-embeddings
```

## Expected Output

Tickets ranked by similarity; T-102 should rank highest for the MFA query.

## Related Module

[Module 6 — Embeddings & Semantic Search](../../modules/06-embeddings-semantic-search.md)

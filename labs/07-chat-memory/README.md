# Lab 07 — Chat Memory & Sliding Context Window

Interactive support chat that summarizes old turns when context grows too large.

## Objectives

- Maintain multi-turn `history`
- Estimate token usage
- Compress history via summarization

## Steps

```bash
go run ./labs/07-chat-memory
```

Type a few messages, then `quit`.

## Expected Output

Compression message when history exceeds threshold; bot retains context.

## Related Module

[Module 9 — Conversations & Memory](../../modules/09-conversations-memory.md)

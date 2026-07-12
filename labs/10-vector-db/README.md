# Lab 10 — Vector Database (Qdrant)

Production-style RAG with persistent vector storage in Qdrant.

## Objectives

- Start Qdrant with Docker Compose
- Create a collection and upsert embedded chunks
- Semantic search with metadata payload
- Generate grounded answers with citations

## Prerequisites

```bash
docker compose up -d
```

## Steps

```bash
go run ./labs/10-vector-db
```

## Expected Output

Ingest log, retrieved chunks with scores, and a grounded answer citing MFA 14-day deadline.

## Cleanup

```bash
docker compose down
```

## Related Module

[Module 7 — RAG](../../modules/07-rag.md) · [Vector DB handbook](../../ai-overview-concepts/05-rag/02-vector-databases.md)

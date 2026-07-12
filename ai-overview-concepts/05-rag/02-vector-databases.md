# Vector Databases

## What is it?

A **vector database** stores high-dimensional embedding vectors and supports fast **approximate nearest neighbor (ANN)** search: given a query vector, return the k closest stored vectors in milliseconds, even across millions or billions of records.

Unlike a relational database that indexes exact values (B-tree on `user_id`), a vector DB indexes *distance in embedding space*. Most production systems use ANN algorithms that trade a small amount of recall for large speed gains.

### Core concepts

| Concept | Description |
|---------|-------------|
| **Collection / Index** | Named container for vectors + metadata (like a table) |
| **Vector** | The embedding float array |
| **Metadata / Payload** | Filters: `source`, `page`, `date`, `department` |
| **Top-k search** | Return k nearest neighbors to query vector |
| **Hybrid search** | Combine vector similarity with keyword (BM25) or metadata filters |
| **HNSW** | Hierarchical Navigable Small World — dominant ANN graph algorithm |
| **IVF** | Inverted file index — clusters vectors, searches relevant clusters only |

### What vector DBs add beyond "vectors in PostgreSQL"

Raw vector storage is not enough at scale. Vector databases provide:

- **ANN indexes** (HNSW, IVF-PQ) for sub-linear search time
- **Metadata filtering** — "similar chunks WHERE department=legal AND date > 2024"
- **Hybrid retrieval** — fuse dense vectors with sparse keyword scores
- **Sharding & replication** for horizontal scale
- **Upserts & deletes** without full reindex (implementation varies)

### Managed vs. self-hosted vs. extensions

| Approach | Examples | Best for |
|----------|----------|----------|
| Managed SaaS | Pinecone, Weaviate Cloud | Fast setup, ops-free scale |
| Self-hosted | Qdrant, Milvus, Chroma | Data residency, cost control |
| DB extension | pgvector, Elasticsearch kNN | Already on Postgres/ES |

---

## Qdrant vs. Pinecone vs. Chroma — Deep Comparison

### Overview

| | **Qdrant** | **Pinecone** | **Chroma** |
|---|---|---|---|
| **Type** | Open-source + Cloud | Managed SaaS only | Open-source + Cloud |
| **Language** | Rust | Proprietary (cloud) | Python |
| **Self-host** | Yes (Docker, K8s) | No | Yes |
| **License** | Apache 2.0 | Commercial | Apache 2.0 |

### Performance & Scale

| | **Qdrant** | **Pinecone** | **Chroma** |
|---|---|---|---|
| **ANN algorithm** | HNSW (configurable) | Proprietary pod-based | HNSW via hnswlib |
| **Billions of vectors** | Yes (distributed) | Yes (serverless) | Limited (single-node focus) |
| **Latency (p50)** | Low (Rust, local) | Low (managed, region-dependent) | Moderate (Python overhead) |
| **Throughput** | High with clustering | High (auto-scaling) | Moderate |

**Practical guidance:**
- **Pinecone** removes ops burden; good when you want to ship in a day and scale without tuning.
- **Qdrant** gives production performance with full control; popular for on-prem and EU data residency.
- **Chroma** is fine for prototypes and <1M vectors; struggle with multi-tenant production loads without careful architecture.

### Filtering & Hybrid Search

| | **Qdrant** | **Pinecone** | **Chroma** |
|---|---|---|---|
| **Metadata filters** | Rich (JSON, geo, datetime, nested) | Yes (metadata namespaces) | Basic (`where` clauses) |
| **Hybrid (dense + sparse)** | Native sparse vectors + fusion | Sparse-dense index (integrated) | Limited; often needs external BM25 |
| **Full-text search** | Via sparse vectors or payload | Integrated sparse | Minimal native support |

Qdrant's **payload filtering during HNSW traversal** (not post-filter) avoids the "filter then empty results" problem. Pinecone's integrated sparse-dense is strong for keyword + semantic without running two systems.

### Developer Experience

| | **Qdrant** | **Pinecone** | **Chroma** |
|---|---|---|---|
| **Local dev** | `docker run qdrant/qdrant` | Free starter index (cloud) | `pip install chromadb` — zero config |
| **Python SDK** | Mature | Mature | Excellent (native) |
| **LangChain/LlamaIndex** | First-class | First-class | First-class |
| **REST / gRPC** | Both | REST | REST + embedded |

**Chroma wins local prototyping** — embed in-process, no Docker. **Qdrant** is one `docker compose up` away from prod-like dev. **Pinecone** requires network even for dev (unless you mock).

### Operations & Cost

| | **Qdrant** | **Pinecone** | **Chroma** |
|---|---|---|---|
| **Pricing model** | Self-host free; Cloud usage-based | Per vector + queries (serverless) or pods | Self-host free; Cloud usage-based |
| **Ops burden** | You manage (or Qdrant Cloud) | None | You manage |
| **Backups / HA** | DIY or Cloud | Built-in | DIY |
| **Multi-tenancy** | Collections per tenant | Namespaces | Collections |

At **10M vectors × 1536 dims**:
- Pinecone serverless: predictable monthly bill, no DevOps
- Qdrant self-hosted on a 32 GB VM: cheaper at steady state, you own uptime
- Chroma on same VM: possible but you'll tune memory and persistence yourself

### When to choose which

```
Prototype / hackathon     → Chroma
Production, managed OK    → Pinecone
Production, self-hosted     → Qdrant
Already on PostgreSQL     → pgvector (not covered here, but valid)
```

### Code sketch — same operation, three SDKs

**Qdrant (Python):**
```python
from qdrant_client import QdrantClient
from qdrant_client.models import VectorParams, Distance, PointStruct

client = QdrantClient(url="http://localhost:6333")
client.create_collection("docs", vectors_config=VectorParams(size=1536, distance=Distance.COSINE))
client.upsert("docs", points=[PointStruct(id=1, vector=embedding, payload={"source": "policy.pdf"})])
hits = client.search("docs", query_vector=query_embedding, limit=5)
```

**Pinecone (Python):**
```python
from pinecone import Pinecone
pc = Pinecone(api_key="...")
index = pc.Index("docs")
index.upsert(vectors=[("1", embedding, {"source": "policy.pdf"})])
hits = index.query(vector=query_embedding, top_k=5, include_metadata=True)
```

**Chroma (Python):**
```python
import chromadb
client = chromadb.PersistentClient(path="./chroma_db")
collection = client.get_or_create_collection("docs")
collection.add(ids=["1"], embeddings=[embedding], metadatas=[{"source": "policy.pdf"}])
hits = collection.query(query_embeddings=[query_embedding], n_results=5)
```

## Real-Life Example

A fintech startup with 2M chunks of regulatory text evaluated all three:

| Criteria | Weight | Qdrant | Pinecone | Chroma |
|----------|--------|--------|----------|--------|
| SOC2 / data residency (EU) | High | ✅ Self-host Frankfurt | ⚠️ Region limited | ✅ Self-host |
| Time to first demo | High | Medium | Fast | Fastest |
| Hybrid keyword + vector | High | ✅ | ✅ | ❌ (added Elasticsearch) |
| Monthly cost at 2M vectors | Medium | ~$400 (self-host) | ~$700 | ~$350 (but + ES cost) |

**Decision:** Qdrant self-hosted on Kubernetes. They needed EU residency, hybrid search, and predictable cost. Chroma was dropped after hybrid search required a second system. Pinecone was strong but compliance required self-hosting.

**Migration lesson:** They started with Chroma in week 1, hit 500k vectors, and spent 3 days migrating to Qdrant. Moral: pick Chroma only if you accept a likely rewrite.

## Key Takeaways

- Vector DBs solve **fast similarity search at scale**, not just storage.
- **ANN indexes** (HNSW) are essential above ~100k vectors; brute force is fine below that.
- **Metadata filtering** must happen during search, not after — post-filtering kills recall.
- **Chroma** for prototypes; **Pinecone** when ops-free matters; **Qdrant** when you need control, hybrid search, and self-hosting.
- Plan for **embedding model changes** — all three support re-upsert, but budget re-index time.
- Evaluate with your real query distribution; benchmark marketing numbers rarely match your workload.
- Consider **pgvector** if you're already on Postgres and under ~1M vectors with moderate QPS.

## Common Mistakes

1. **Using Chroma in multi-tenant production** without isolation strategy — one noisy neighbor degrades everyone.
2. **Post-filtering instead of indexed filtering** — "top 10 similar" then filter by date often returns 0 results; use pre-filtered ANN.
3. **Ignoring distance metric mismatch** — Index built with cosine but querying with Euclidean distance ranks wrong results.
4. **No backup strategy on self-hosted** — Qdrant snapshots are easy to forget until disk corruption.
5. **Over-sharding too early** — Pinecone pods or Qdrant clusters add complexity; start single-node until metrics demand scale.
6. **Storing only vectors, no metadata** — Without `source`, `page`, `chunk_id` you cannot cite or debug retrieval.
7. **Choosing DB before measuring scale** — A 5,000-chunk wiki runs fine on in-memory numpy; don't operationalize prematurely.

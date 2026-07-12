# Senior Interview Questions

## What is it?

Senior AI engineering interviews assess **system design, organizational judgment, and depth under ambiguity**. You'll architect RAG/agent platforms at scale, make build-vs-buy decisions, define eval strategy for a team, handle model migrations, and reason about failure modes that affect revenue, compliance, or safety.

Expect 45–60 minute system design ("Design a copilot for 10k enterprise users"), leadership questions ("How would you improve a team shipping hallucinating features?"), and deep follow-ups on any claim you make.

## Real-Life Example

A staff engineer candidate for an AI platform role faced system design: **"Design document Q&A for a multinational bank — 50M documents, GDPR, audit requirements."**

Strong answer structure:
- **Requirements clarification** — Query types, latency SLO, languages, audit trail needs
- **Ingestion** — PII detection, access control at chunk level, versioning, EU residency
- **Retrieval** — Hybrid, filtered by user permissions, hierarchical chunks
- **Generation** — Citation-required, abstention, faithfulness validation, no training on client data
- **Eval & ops** — Golden set per jurisdiction, red team for injection, continuous monitoring
- **Tradeoffs** — Self-hosted Qdrant vs. managed; cost model at 50M chunks

He was evaluated on questions asked, not just the diagram. The senior list below mirrors that depth.

## Question List

### System Design

1. Design a RAG system for 10 million documents with sub-3-second p95 latency. Walk through all layers.
2. Design an enterprise AI assistant with per-user permissions on document access. How does retrieval enforce authz?
3. Design a multi-tenant SaaS RAG platform. How do you isolate customer data and control costs?
4. Design an agent platform that lets product teams deploy custom tools safely.
5. How would you architect real-time vs. batch document ingestion for a wiki with 1000 edits/day?
6. Design evaluation infrastructure for 5 product teams sharing a common LLM gateway.
7. How do you design for model provider failover (OpenAI down → Anthropic fallback)?

### Scale & Performance

8. Your vector index is 500M chunks. What breaks first and how do you fix it?
9. How do you shard a vector database by tenant vs. by content type?
10. Embedding 500M chunks — how long, how much cost, how do you parallelize and checkpoint?
11. Query QPS went from 10 to 10,000. What changes in your stack?
12. How do you cache RAG results without serving stale answers after doc updates?

### Strategy & Build vs. Buy

13. When should a company fine-tune vs. RAG vs. prompt engineer vs. switch models?
14. Build in-house LLM platform vs. buy (Glean, Azure AI Search, etc.) — decision framework?
15. How do you evaluate whether to adopt a new foundation model release?
16. Open-source model on own GPU vs. API — total cost of ownership factors?

### Reliability & Operations

17. How do you run a model/prompt migration with zero user-visible regression?
18. Design an observability stack for LLM apps — what do you log, alert on, dashboard?
19. An exec demo fails live — your postmortem process?
20. How do you version prompts, embeddings, and indexes together for reproducibility?
21. SLA definition for an LLM-powered feature — what's realistic?

### Security & Compliance

22. Design guardrails for HIPAA-compliant medical Q&A.
23. How do you prevent indirect prompt injection in a RAG system over user-uploaded content?
24. Red team found system prompt leakage — architectural fix, not just a filter?
25. How do you handle right-to-deletion (GDPR) in a vector index?
26. Audit requirement: prove which document version supported each answer. How?

### Team & Process

27. Engineering team ships RAG feature; support tickets spike on wrong answers. Your first 30 days?
28. How do you establish eval culture when PMs want to ship fast?
29. How do you structure a team across ML, backend, and product for AI features?
30. Junior engineer proposes fine-tuning on customer data — how do you coach the decision?

### Advanced Technical Depth

31. Compare HNSW vs. IVF — when reindex, memory, and recall tradeoffs matter at scale.
32. Explain how you'd implement online learning from user feedback without fine-tuning the base model.
33. Multi-modal RAG (text + images + tables) — architecture challenges?
34. How do constrained decoding and grammar-based output improve agent reliability?
35. Debate: end-to-end fine-tuned retriever vs. modular pipeline — long-term bet?

### Leadership & Ambiguity

36. Leadership disagrees on "AI-first" rewrite vs. incremental RAG — how do you facilitate?
37. Vendor claims 95% accuracy on their benchmark — how do you validate for your domain?
38. How do you communicate LLM limitations to non-technical stakeholders without killing momentum?
39. A feature wins on engagement but fails safety eval — what do you recommend?
40. How do you prioritize tech debt in an AI platform (eval infra, observability, migration tools)?

## Key Takeaways

- Senior interviews are **design + judgment + communication**, not trivia.
- Always **clarify requirements** before drawing boxes — compliance, scale, latency, budget.
- Name **failure modes and mitigations** unprompted (injection, stale index, permission leaks).
- Discuss **operational reality** — re-index time, migration strategy, cost at scale.
- Show **organizational thinking** — eval culture, team structure, stakeholder management.
- **Tradeoffs beat silver bullets** — interviewers want to hear what you'd sacrifice and why.
- Connect technical choices to **business risk** — hallucination in healthcare ≠ hallucination in meme generator.

## Common Mistakes

1. **Jumping to architecture without requirements** — Tenants? Latency? Compliance? Ask first.
2. **Ignoring authz** — Enterprise RAG without per-user document permissions is a non-starter.
3. **Happy path only** — No mention of provider outage, bad deploy, or index corruption.
4. **Underestimating migration** — "Swap the model" without re-embed, eval gate, rollback plan.
5. **Buzzword architecture** — "We'll use agents" for a FAQ bot that needs deterministic RAG.
6. **No cost model** — Senior candidates should rough-order magnitude at 50M chunks.
7. **Dismissing compliance** — "We'll add security later" fails in regulated design interviews.

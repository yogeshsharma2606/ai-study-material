# Intermediate Interview Questions

## What is it?

Intermediate questions assume you've built or contributed to LLM features — RAG pipelines, prompt templates, basic agents, or eval scripts. Interviewers probe **how and why**: implementation tradeoffs, failure modes, metric choices, and debugging approach.

Expect coding-adjacent discussion (pseudo-code, API design), whiteboard architecture for a RAG system, and "what would you do if X broke in production?"

## Real-Life Example

A mid-level engineer interviewed for an "AI Product Engineer" role. The technical round:

- **"Walk me through your RAG pipeline"** — She drew ingest → chunk → embed → store → retrieve → rerank → generate, naming chunk size (512), hybrid search, and faithfulness eval.
- **"Retrieval is good but answers are wrong — debug?"** — Checked generation prompt, chunk noise, context ordering, temperature; suggested isolating with fixed retrieved chunks.
- **"Design tool calling for a calendar agent"** — Defined 4 tools with schemas, read/write split, confirmation on `create_event`.

The intermediate list below covers the depth expected at this level.

## Question List

### RAG — Deep Dive

1. Walk through a production RAG architecture end to end. What are the main components?
2. How do you choose chunk size and overlap? What happens if chunks are too large or too small?
3. Compare dense retrieval, sparse retrieval (BM25), and hybrid search. When use each?
4. What is a re-ranker and where does it sit in the pipeline? Why not skip straight to top-5?
5. How do you evaluate retrieval quality separately from generation quality?
6. Explain context precision, context recall, and faithfulness. How would you measure them?
7. Your RAG system returns relevant docs but the LLM ignores them — what do you check?
8. How do you handle document updates? What's your re-indexing strategy?
9. Compare pgvector, Pinecone, Qdrant, and Chroma — tradeoffs for a 1M-chunk corpus.
10. What is HyDE? When would you use query expansion or multi-query retrieval?
11. How do you implement metadata filtering (e.g., by date, department) without killing recall?
12. What is parent-child / hierarchical chunking?

### Embeddings

13. How do embedding models differ from generation models?
14. What happens if you change your embedding model? How do you migrate?
15. What is cosine similarity vs. dot product? Does normalization matter?
16. What are asymmetric embeddings (query vs. document prefixes)?

### Prompting — Applied

17. How do you structure prompts for RAG to reduce hallucination?
18. What is prompt chaining vs. a single monolithic prompt?
19. How do you manage prompt versions in production?
20. Design a system prompt for a customer support bot with escalation rules.
21. What is JSON mode / structured output? When is it necessary?

### Agents & Tool Use

22. Explain the ReAct pattern. How does it differ from a fixed workflow?
23. How do you design tool schemas so the model selects the right tool?
24. What guardrails do you put on an agent that can call external APIs?
25. How do you prevent infinite tool-call loops?
26. Agent task failed after 8 steps — how do you debug from logs?
27. When would you use multi-agent vs. single agent with many tools?

### Fine-Tuning & Adaptation

28. Compare full fine-tuning, LoRA, and prompt tuning. Cost and use cases.
29. You have 500 labeled examples — RAG, fine-tune, or both?
30. What is catastrophic forgetting in fine-tuning context?

### Evaluation

31. How do you build a golden eval dataset for a RAG app?
32. What is LLM-as-judge? What are its biases?
33. How would you set up eval in CI to block regressions?
34. What's the difference between offline eval and online monitoring?

### Performance & Cost

35. How do you reduce latency in a RAG chatbot?
36. Strategies to reduce token cost without killing quality?
37. When would you use a smaller model vs. a larger one in a pipeline?

### Security

38. What is direct vs. indirect prompt injection? Mitigations for each in RAG.
39. How do you prevent an agent from exfiltrating data via tool calls?

## Key Takeaways

- Intermediate loops expect you to **draw architectures** and **debug systematically**.
- Always separate **retrieval vs. generation** failures in RAG debugging.
- Know **hybrid search + reranking** as the modern retrieval baseline.
- Tool design and **agent guardrails** are increasingly common interview topics.
- Discuss **eval metrics by name** (faithfulness, recall@k, MRR) with how you'd measure them.
- Articulate **tradeoffs**, not just best practices — "hybrid helps SKU lookup but adds latency."
- Reference **real constraints**: cost, latency, data residency, re-index time.

## Common Mistakes

1. **Monolithic RAG description** — Skipping chunking, eval, or citation shows no production experience.
2. **"Just increase top_k"** — More chunks often add noise; discuss reranking and prompt design.
3. **No debugging methodology** — Random guessing vs. isolate retrieval, generation, prompt layers.
4. **Ignoring embedding migration cost** — Changing models = full re-index; interviewers want to hear that.
5. **Agent answer without limits** — No mention of max steps, allowlists, or human approval.
6. **Eval = accuracy only** — For RAG, faithfulness and abstention matter as much as fluency.
7. **Framework name-dropping** — LangChain/LlamaIndex as answer substitute for design thinking.

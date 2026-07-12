# GenAI Study Guide (Go + Gemini)

A **self-contained, interview-prep-depth** curriculum for developers building production GenAI features with **Go** and the **Gemini API**: LLM internals, prompt engineering, embeddings, RAG, function calling, evaluation, hands-on labs, and a question bank. Every lab runs locally with `go run` — no Python notebook required.

**Estimated study time:** ~35 hours over 4 weeks.

Every module follows the same template: **TL;DR → Concept → How It Really Works (internals + diagram) → Why/When/Trade-offs → Worked Scenario → Gotchas → Interview Q&A → Verify → Further Reading**.

---

## Prerequisites

| Tool | Purpose | Install / obtain |
|------|---------|------------------|
| **Go 1.22+** | Run all labs and shared client | [go.dev/dl](https://go.dev/dl/) · `go version` |
| **Gemini API key** | Authenticate to Google AI | [Google AI Studio](https://aistudio.google.com/apikey) → set `GEMINI_API_KEY` |
| **Docker** (Lab 10 only) | Run Qdrant vector database | Docker Desktop or Rancher Desktop |
| **Git** | Clone this repo | Standard install |

You should be comfortable with Go basics (structs, interfaces, `context.Context`), HTTP APIs, and JSON. No ML math background required — we teach the mental models you need to ship safely.

---

## Quick Start

```bash
cd ai-study-material
go mod download
cp .env.example .env
# Edit .env and set GEMINI_API_KEY=your-key-here
go run ./labs/00-setup
```

Expected: a one-sentence greeting from Gemini confirming your API key works. Then continue to [Lab 01](labs/01-text-generation/).

---

## Priority Concepts

These six ideas appear in almost every interview and production incident. Master them before anything else.

| Concept | One-line mental model | Deep dive |
|---------|----------------------|-----------|
| **Embeddings** | Dense vectors that capture meaning — similar text → similar vectors | [M6](modules/06-embeddings-semantic-search.md) · [Lab 03](labs/03-embeddings/) |
| **Vector DB** | Specialized index for fast nearest-neighbor search over embeddings | [M7](modules/07-rag.md) · [Lab 10](labs/10-vector-db/) |
| **Context window** | Hard token budget for input + output; overflow = truncation or errors | [M5](modules/05-context-and-tokens.md) · [Lab 04](labs/04-chunking/) |
| **Temperature** | Sampling randomness — low = deterministic, high = creative | [M2](modules/02-how-llms-work.md) · [Lab 01](labs/01-text-generation/) |
| **Hallucination** | Confident but false output — not a bug, a property of next-token prediction | [M2](modules/02-how-llms-work.md) · [Lab 05](labs/05-rag/) |
| **Chain of Thought (CoT)** | Ask the model to reason step-by-step before the final answer | [M4](modules/04-prompt-engineering.md) · [Lab 02](labs/02-prompting/) |

---

## Curriculum (12 modules)

### Foundations

| # | Module | Topics |
|---|--------|--------|
| 1 | [AI Mental Model](modules/01-ai-mental-model.md) | AI/ML/DL/GenAI hierarchy, when NOT to use an LLM |
| 2 | [How LLMs Work](modules/02-how-llms-work.md) | Tokens, attention, temperature, hallucinations, model families |
| 3 | [Gemini API Fundamentals](modules/03-gemini-api-fundamentals.md) | Auth, models, GenerateContent, streaming, quotas |

### Prompting & Context

| # | Module | Topics |
|---|--------|--------|
| 4 | [Prompt Engineering](modules/04-prompt-engineering.md) | Anatomy, few-shot, CoT, injection, anti-patterns |
| 5 | [Context and Tokens](modules/05-context-and-tokens.md) | Token counting, context budget, truncation strategies |

### Retrieval & Grounding

| # | Module | Topics |
|---|--------|--------|
| 6 | [Embeddings & Semantic Search](modules/06-embeddings-semantic-search.md) | EmbedContent, cosine similarity, hybrid search |
| 7 | [RAG](modules/07-rag.md) | Chunking, retrieval, citations, vector DBs, grounding |

### Agents & Output

| # | Module | Topics |
|---|--------|--------|
| 8 | [Function Calling & Tools](modules/08-function-calling-tools.md) | Tool schemas, ReAct loop, grounding via APIs |
| 9 | [Conversations & Memory](modules/09-conversations-memory.md) | Multi-turn state, sliding window, summarization |
| 10 | [Structured Output](modules/10-structured-output.md) | JSON mode, response schema, validation |

### Production

| # | Module | Topics |
|---|--------|--------|
| 11 | [Evaluation & Testing](modules/11-evaluation-testing.md) | Human eval, automated metrics, red teaming |
| 12 | [Production Patterns](modules/12-production-patterns.md) | Latency, cost, guardrails, observability, anti-patterns |

---

## Hands-On Labs

Complete in order; each lab has its own `README.md`. Labs 00–09 need only Go + API key. Lab 10 requires Docker for Qdrant.

| Lab | Folder | Topic |
|-----|--------|-------|
| 00 | [labs/00-setup](labs/00-setup/) | API key, shared client, hello Gemini |
| 01 | [labs/01-text-generation](labs/01-text-generation/) | GenerateContent, temperature, streaming |
| 02 | [labs/02-prompting](labs/02-prompting/) | Direct vs chain-of-thought prompting |
| 03 | [labs/03-embeddings](labs/03-embeddings/) | EmbedContent, cosine similarity ranking |
| 04 | [labs/04-chunking](labs/04-chunking/) | Chunking strategies, context budget |
| 05 | [labs/05-rag](labs/05-rag/) | RAG pipeline, citations, anti-hallucination |
| 06 | [labs/06-function-calling](labs/06-function-calling/) | Tool declarations, API grounding |
| 07 | [labs/07-chat-memory](labs/07-chat-memory/) | Multi-turn chat, sliding context window |
| 08 | [labs/08-structured-output](labs/08-structured-output/) | JSON schema, typed responses |
| 09 | [labs/09-evaluation](labs/09-evaluation/) | Hallucination detection, eval harness |
| 10 | [labs/10-vector-db](labs/10-vector-db/) | Qdrant, persistent vector storage |

---

## Handbook (bite-sized topics)

For shorter reads between modules, see [ai-overview-concepts/](ai-overview-concepts/00-introduction/README.md) — nine chapters from introduction through interview prep. Priority deep-dives:

- [Temperature & sampling](ai-overview-concepts/02-llm-internals/03-temperature-and-sampling.md)
- [Context window](ai-overview-concepts/02-llm-internals/04-context-window.md)
- [Hallucinations](ai-overview-concepts/02-llm-internals/05-hallucinations.md)
- [Chain of thought](ai-overview-concepts/04-prompting/03-chain-of-thought.md)
- [Embeddings](ai-overview-concepts/05-rag/01-embeddings.md)
- [Vector databases](ai-overview-concepts/05-rag/02-vector-databases.md)

---

## Cheatsheets

- [Interview question bank](cheatsheets/interview-questions.md) — ~70 Q&A with follow-ups
- [Gemini API essentials](cheatsheets/gemini-api-essentials.md) — models, EmbedContent, GenerationConfig, Go snippets
- [Debugging playbook](cheatsheets/debugging-playbook.md) — symptom → cause → fix
- [Prompt patterns](cheatsheets/prompt-patterns.md) — CoT, few-shot, RAG, anti-hallucination templates

---

## Suggested Schedule

| Week | Modules | Labs | Hours |
|------|---------|------|-------|
| 1 | 1–3 | 00–01 | ~8 |
| 2 | 4–6 | 02–04 | ~9 |
| 3 | 7–9 | 05–07 | ~9 |
| 4 | 10–12 | 08–10 + interview bank | ~9 |

---

## How Each Module Is Structured

1. **TL;DR** — the mental model in a few lines
2. **Concept** — plain-language explanation
3. **How It Really Works** — internals with a diagram
4. **Why / When / Trade-offs** — senior decision-making
5. **Worked Scenario** — a realistic situation end-to-end
6. **Gotchas & Failure Modes** — what bites people in production
7. **Interview Q&A** — sharp answers + follow-ups
8. **Verify** — commands or code to prove understanding
9. **Further Reading** — official docs and papers

---

## Official References

- [Google AI Studio](https://aistudio.google.com/) — API keys and playground
- [Gemini API docs](https://ai.google.dev/gemini-api/docs)
- [google.golang.org/genai](https://pkg.go.dev/google.golang.org/genai) — official Go SDK
- [Embeddings guide](https://ai.google.dev/gemini-api/docs/embeddings)
- [Function calling](https://ai.google.dev/gemini-api/docs/function-calling)
- [Qdrant documentation](https://qdrant.tech/documentation/)

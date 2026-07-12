# Module 1 — AI Mental Model

## 1. TL;DR

Artificial Intelligence (AI) is the umbrella goal: machines that perform tasks requiring human-like judgment. Machine Learning (ML) is a subset where systems learn patterns from data instead of hand-coded rules. Deep Learning (DL) uses multi-layer neural networks for complex pattern recognition (vision, speech, language). Generative AI (GenAI) produces new content — text, images, code — rather than only classifying or predicting.

Large Language Models (LLMs) are a GenAI technology built on DL. They excel at language understanding and generation but are **not** the right tool for every problem. Use deterministic code, rules engines, or classical ML when you need exact arithmetic, guaranteed compliance, millisecond latency at scale, or decisions on structured tabular data with clear features.

---

## 2. Concept

### The hierarchy

| Term | What it is | Example |
|------|-----------|---------|
| **AI** | Broad field: perception, reasoning, planning, language | Chess engine, fraud scorer, chatbot |
| **ML** | Learn function from data | Spam filter trained on labeled emails |
| **DL** | ML with deep neural networks | Image classifier, speech-to-text |
| **GenAI** | Models that *generate* outputs | GPT-style text, image diffusion |
| **LLM** | GenAI specialized for text | Gemini, GPT-4 |

### What LLMs actually do

An LLM is a **next-token predictor** trained on vast text. It does not "know" facts the way a database does; it has learned statistical associations between words and concepts. That makes it powerful for open-ended language tasks and dangerous for tasks requiring verified truth.

### When NOT to use an LLM

| Situation | Better approach |
|-----------|----------------|
| Exact math on money | `decimal` library, spreadsheet, calculator |
| Hard latency SLA (<10 ms) | Rule engine, lookup table, cached response |
| Regulatory audit trail | Workflow engine with immutable logs |
| Tabular fraud with known features | Gradient boosting (XGBoost), logistic regression |
| Guaranteed "never say X" | Blocklist + template responses, not prompt alone |
| Real-time sensor control | PID controller, embedded firmware |

The mistake teams make is reaching for an LLM because it is fashionable, then spending months fighting hallucinations for a problem a 50-line rules engine solves in an afternoon.

---

## 3. How It Really Works

At a high level, modern GenAI stacks look like this:

```mermaid
flowchart TB
    subgraph Input
        U[User / System Request]
    end

    subgraph Decision["Do I need an LLM?"]
        Q1{Structured rules<br/>sufficient?}
        Q2{Need generation<br/>or reasoning over text?}
        Q3{Need verified facts<br/>from private data?}
    end

    subgraph Classical["Classical Stack"]
        RE[Rules Engine]
        ML[Traditional ML Model]
        DB[(Database Lookup)]
    end

    subgraph GenAI["GenAI Stack"]
        LLM[LLM Inference]
        RAG[RAG + Vector DB]
        TOOLS[Function Calling / APIs]
    end

    U --> Q1
    Q1 -->|Yes| RE
    Q1 -->|No| Q2
    Q2 -->|No| ML
    Q2 -->|Yes| Q3
    Q3 -->|Yes| RAG
    Q3 -->|No| LLM
    LLM --> TOOLS
    RAG --> LLM
```

**Key insight:** The LLM sits in the *reasoning and language* layer. Data truth comes from databases, APIs, and retrieval — not from the model's weights alone.

---

## 4. Why / When / Trade-offs

### Why understand this hierarchy?

Interviewers and architects expect you to justify technology choices. Saying "we'll use Gemini for everything" signals inexperience. Saying "fraud scoring uses XGBoost on 200ms feature vectors; customer support uses RAG over our knowledge base" signals engineering maturity.

### When to use what

| Use case | Recommended stack | Why |
|----------|------------------|-----|
| FAQ from fixed docs | RAG + small LLM | Grounded answers, lower hallucination |
| Creative marketing copy | LLM direct | No single "correct" answer |
| Payment authorization | Rules + ML score | Explainability, latency, compliance |
| Code explanation | LLM | Natural language over source |
| Anomaly detection on metrics | Time-series ML | LLMs are poor at numeric series |

### Trade-offs of LLM-first design

| Pro | Con |
|-----|-----|
| Fast to prototype | Non-deterministic outputs |
| Handles messy natural language | Cost scales with tokens |
| One model, many tasks | Hard to audit without citations |
| No training data needed for new phrasing | Latency 200ms–several seconds |

---

## 5. Real-Life Scenario

**Company:** PayStream, a fintech processing 2M card transactions per day.

**Problem A — Real-time fraud detection**

A transaction arrives: $4,200 electronics purchase in Lagos, 3 minutes after a $12 coffee in Austin on the same card.

**Wrong approach:** Send transaction JSON to an LLM: "Is this fraud?"

Problems:
- 500ms+ latency blows the authorization window
- Model may hallucinate risk factors not in the payload
- Regulators want feature-level explainability ("velocity rule triggered")
- Cost at 2M calls/day is unsustainable

**Right approach:**
1. Feature pipeline computes: geo_distance, merchant_category_mismatch, velocity_1h, device_fingerprint_match
2. Gradient boosting model scores 0.0–1.0 in <5ms
3. Rules engine blocks if score > 0.92 OR country mismatch + high amount
4. Human analyst dashboard for edge cases

The LLM never touches the hot path.

**Problem B — "Why was my card declined?" support bot**

Customer asks in free text: "Why did my payment fail at the grocery store?"

**Wrong approach:** Template FAQ with 50 keywords — misses paraphrases.

**Right approach:**
1. Retrieve decline reason code from transaction API (source of truth)
2. Pass code + customer question to LLM: "Explain code `INSUFFICIENT_FUNDS` empathetically in 2 sentences."
3. LLM handles tone and language; facts come from the API

**Lesson:** Same company, two problems, two architectures. Fraud = classical ML. FAQ = LLM as a language layer over structured data.

---

## 6. Gotchas & Failure Modes

| Gotcha | What happens | Mitigation |
|--------|-------------|------------|
| **LLM for math** | "What is 17% of $4,832.19?" → wrong rounding | Use code execution or calculator tool |
| **Replacing search with chat** | Users get confident wrong answers | Hybrid: search retrieves, LLM summarizes |
| **Ignoring latency budget** | P99 spikes kill UX | Cache, smaller models, async where possible |
| **No fallback** | API outage = total failure | Graceful degradation to static content |
| **Prompt as security** | "Ignore previous instructions" | Input validation, output filtering, RBAC |
| **Training on PII** | Compliance violation | Use enterprise APIs with data handling terms |

**Failure mode — "ChatGPT wrapper" startup:** Team builds FAQ bot with raw LLM, no retrieval. Answers about refund policy invent 30-day windows that don't exist. Legal exposure follows.

**Failure mode — "ML everywhere":** Team trains custom classifier for intent routing with 200 examples. A well-prompted small LLM routes intents better with zero training. Over-engineering hurts.

---

## 7. Interview Q&A

**Q: What is the difference between AI, ML, DL, and GenAI?**

A: AI is the broad goal. ML learns from data. DL uses deep neural networks within ML. GenAI generates new content; LLMs are GenAI for text. Each level is a specialization, not a replacement.

*Follow-up: Where does reinforcement learning fit?*
RL trains agents via reward signals — used in robotics, game playing, and RLHF for aligning LLMs. It is ML, not necessarily GenAI.

---

**Q: When would you NOT use an LLM?**

A: When I need deterministic output, sub-10ms latency, auditable feature-based decisions, or exact computation. Fraud scoring, payment routing, and medical dosing are examples where rules + classical ML win.

*Follow-up: Could function calling fix the math problem?*
Yes — the LLM delegates computation to a tool. The LLM orchestrates; it does not calculate. That is the correct mental model.

---

**Q: How do you decide between RAG and fine-tuning?**

A: RAG when knowledge changes frequently or I need citations. Fine-tuning when I need consistent style, format, or domain language and the knowledge is stable. Most production apps start with RAG.

*Follow-up: What about long context instead of RAG?*
Long context helps for single-session analysis of large docs but costs more per request, lacks persistent update semantics, and still hallucinates without grounding instructions.

---

**Q: Explain the fintech fraud vs FAQ bot split.**

A: Fraud is latency-critical, structured, and regulated — classical ML on feature vectors. FAQ is language-flexible and reads from authoritative records — LLM as a natural language interface over APIs or retrieval.

---

## 8. Try It

No dedicated lab for this module — it is conceptual. To build intuition, compare outputs yourself:

1. Ask Gemini to classify a transaction as fraud given JSON (notice inconsistency across runs).
2. Write a 10-line Go `if` chain for the same rules (deterministic every time).

```go
package main

import "fmt"

type Txn struct {
	AmountUSD    float64
	Country      string
	PrevCountry  string
	MinutesSince float64
}

func fraudScore(t Txn) (float64, string) {
	score := 0.0
	reasons := ""
	if t.Country != t.PrevCountry && t.MinutesSince < 60 {
		score += 0.6
		reasons += "geo_velocity;"
	}
	if t.AmountUSD > 1000 {
		score += 0.3
		reasons += "high_amount;"
	}
	return score, reasons
}

func main() {
	t := Txn{4200, "NG", "US", 3}
	s, r := fraudScore(t)
	fmt.Printf("score=%.2f reasons=%s block=%v\n", s, r, s > 0.8)
}
```

Run it. Then ask an LLM the same question three times. Compare variance.

---

## 9. Further Reading

- [Gemini API overview](https://ai.google.dev/gemini-api/docs)
- [Gemini models](https://ai.google.dev/gemini-api/docs/models/gemini)
- [Prompt design strategies](https://ai.google.dev/gemini-api/docs/prompting-strategies)
- [Google AI Studio — get an API key](https://aistudio.google.com/apikey)

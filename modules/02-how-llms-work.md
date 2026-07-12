# Module 2 — How LLMs Work

## 1. TL;DR

LLMs read and write **tokens** — subword chunks of text, not whole words. A **transformer** processes all tokens in parallel using **attention**, learning which other tokens matter for each prediction. **Pretraining** teaches general language patterns from massive corpora; **inference** is the forward pass that generates one token at a time at runtime.

**Hallucination** is when the model states false information confidently. Types include factual errors, fabricated citations, and logical inconsistencies. Mitigation: grounding (RAG), low temperature, explicit "I don't know" instructions, and never trusting the model as a database.

---

## 2. Concept

### Tokens

Text is split into tokens before the model sees it. Examples:

| Text | Approximate tokens |
|------|-------------------|
| `hello` | 1 |
| `Kubernetes` | 2–3 (`Kube` + `ernetes`) |
| `🎉` | 1–3 depending on tokenizer |
| `def fib(n):` | 5–8 |

Token count drives **cost**, **latency**, and **context limits**. English averages ~4 characters per token; code and JSON are often denser.

### Transformers (conceptual)

The transformer architecture (2017, "Attention Is All You Need") replaced sequential RNNs with:

1. **Embedding layer** — each token → vector in high-dimensional space
2. **Self-attention** — each token "looks at" all other tokens and weights their relevance
3. **Feed-forward layers** — per-token computation after attention
4. **Stacked blocks** — dozens of layers refine representations

You do not need to implement attention to use LLMs. You need to know: the model has **no memory** between API calls unless you send history; attention cost grows with context length.

### Pretraining vs inference

| Phase | When | What happens |
|-------|------|-------------|
| **Pretraining** | Once, by Google/OpenAI/etc. | Predict next token on trillions of tokens; learn grammar, facts, reasoning patterns |
| **Fine-tuning / RLHF** | Optional, by provider | Align outputs to human preferences, safety |
| **Inference** | Every API call you make | Feed prompt tokens; model samples next token; append; repeat until stop |

At inference, the model does **not** search the internet or query a database. It computes probabilities over its vocabulary given everything in the prompt.

### Hallucination

| Type | Example | Root cause |
|------|---------|------------|
| **Factual** | "Python 4.0 released in 2023" | Training data gaps; no live knowledge |
| **Fabrication** | Fake paper title + DOI | Pressure to complete plausible patterns |
| **Logical** | Correct steps, wrong conclusion | Reasoning is statistical, not symbolic |
| **Contextual** | Invents policy not in provided doc | Weak grounding instructions |

---

## 3. How It Really Works

```mermaid
sequenceDiagram
    participant User
    participant API as Gemini API
    participant Tok as Tokenizer
    participant Model as Transformer
    participant Sampler

    User->>API: Prompt text
    API->>Tok: Encode → [tok₁, tok₂, ..., tokₙ]
    Tok->>Model: Input token embeddings

    loop Until stop token or max tokens
        Model->>Model: Self-attention over all tokens
        Model->>Sampler: Logits for next token
        Sampler->>Sampler: Apply temperature, top_p, top_k
        Sampler->>Model: Append sampled token
        Model->>API: Stream / buffer output
    end

    API->>User: Generated text
```

**Autoregressive generation:** Token *n+1* depends on tokens *1…n*. Errors compound — a wrong early token skews everything after.

**Temperature:** Low (0.0–0.3) → pick highest-probability token → deterministic, factual tasks. High (0.8–1.2) → more random → creative writing.

---

## 4. Why / When / Trade-offs

### Why tokens matter to you

- A "1M context window" means ~1M **tokens**, not words or pages
- Billing is per token (input + output)
- Chunking strategies in RAG are token-budget problems

### When low temperature

- Data extraction, classification, JSON output, RAG answers grounded in context

### When higher temperature

- Brainstorming, marketing copy, diverse few-shot examples

### Trade-offs

| Choice | Benefit | Cost |
|--------|---------|------|
| Larger model | Better reasoning | Slower, pricier |
| Longer context | Fewer RAG chunks needed | Higher input cost, attention dilution |
| Low temperature | Consistency | Repetitive, may miss creative solutions |
| High temperature | Variety | Hallucination and format drift |

---

## 5. Real-Life Scenario

**Company:** MediQuery, a pharma startup building a "clinical trials assistant" for doctors.

**The pitch:** "Doctors can ask about trial eligibility and drug interactions in plain English."

**Week 1 prototype:** Raw Gemini API, no retrieval. Doctor asks:

> "What were the Phase III results for Drug XR-771 in diabetic nephropathy?"

**Model response (confident):**
> "The Phase III trial NCT04829177 showed a 34% reduction in eGFR decline (p<0.001) with XR-771 versus placebo across 1,240 patients in 2022."

Every detail sounds credible. None exist. XR-771 is fictional. The trial ID is fabricated. The p-value is invented.

**Root cause analysis:**
1. Model optimized to produce plausible medical text
2. No grounding source — weights contain real trial patterns mixed with gaps
3. Temperature default allows fluent fabrication
4. No "cite source or say unknown" guardrail

**Fix — production architecture:**
1. Ingest only FDA-approved labels and internal trial DB into vector store
2. RAG retrieves top chunks with metadata (NCT ID, phase, date)
3. System prompt: "Answer ONLY from context. Cite NCT ID. If not found, say 'No approved trial data on file.'"
4. Temperature 0.1
5. Post-check: output NCT IDs must exist in retrieved context

**Outcome:** Doctor asks same question → "No approved trial data on file for XR-771 in diabetic nephropathy."

That is the correct answer. The LLM is now a language interface, not a medical database.

---

## 6. Gotchas & Failure Modes

| Gotcha | Symptom | Fix |
|--------|---------|-----|
| Treating output as truth | Users trust fake citations | RAG + citation requirement + human review for high-stakes |
| Ignoring token limits | Silent truncation mid-document | Count tokens; chunk; summarize |
| High temp on extraction | JSON schema violations | temp=0, explicit format in prompt |
| Long prompts dilute attention | Model ignores middle sections | Put key instructions at start and end; RAG top-k small |
| Assuming model "remembers" training | Outdated facts (pre-cutoff) | Retrieval or tool for current data |
| Confident tone ≠ correct | Medical/legal harm | Disclaimers, escalation to human |

**Failure mode — compound hallucination:** Model generates fake study → user asks follow-up → model elaborates on fake study with more fake details. Each turn reinforces the fiction. Mitigation: session grounding, don't let ungrounded claims propagate.

---

## 7. Interview Q&A

**Q: What is a token and why does it matter?**

A: A token is a subword unit the model processes. Token count determines API cost, latency, and context window usage. "~1000 tokens" is roughly 750 English words but varies by content type.

*Follow-up: How do you estimate tokens without an API?*
Rule of thumb: chars/4 for English prose. For production, use the provider's count_tokens API or tokenizer.

---

**Q: Explain transformers at a high level.**

A: Transformers use self-attention so each token can weigh the importance of every other token in parallel. Stacked layers build rich representations. At inference, the model predicts the next token autoregressively.

*Follow-up: Why is attention O(n²)?*
Each token attends to all n tokens; doubling context quadruples attention compute. That is why long context is expensive.

---

**Q: What is the difference between pretraining and inference?**

A: Pretraining learns weights from massive data once. Inference applies those fixed weights to your prompt at runtime. You only control inference — prompt, temperature, tools, retrieval.

---

**Q: What causes hallucination and how do you mitigate it?**

A: Causes: next-token prediction without truth verification, training gaps, pressure to answer. Mitigation: RAG grounding, low temperature, explicit abstention prompts, tool use for facts, human review for critical domains.

*Follow-up: Can you eliminate hallucination entirely?*
No — it is structural to autoregressive LMs. You reduce risk and detect failures; you don't achieve mathematical zero.

---

## 8. Try It

**Lab:** [05-rag](../labs/05-rag/) — compare ungrounded vs RAG-grounded answers side by side.

Minimal snippet — same question, with and without context:

```go
ctx := context.Background()
client, _ := gemini.New(ctx)
lowTemp := &genai.GenerateContentConfig{Temperature: genai.Ptr(float32(0.1))}

// Unguarded — hallucination risk
unguarded, _ := client.GenerateText(ctx,
    "How many weeks of paid parental leave do primary caregivers get at ACME?",
    nil)

// Grounded — facts in prompt
grounded, _ := client.GenerateText(ctx, `
Use ONLY this context. If unknown, say "I don't know."
Context: Primary caregivers receive 12 weeks paid parental leave.
Question: How many weeks for primary caregivers?`, lowTemp)

fmt.Println("Unguarded:", unguarded)
fmt.Println("Grounded:", grounded)
```

Run the full lab to see citation-style grounding with chunk IDs.

---

## 9. Further Reading

- [Text generation](https://ai.google.dev/gemini-api/docs/text-generation)
- [Models — context windows and capabilities](https://ai.google.dev/gemini-api/docs/models/gemini)
- [Understand and count tokens](https://ai.google.dev/gemini-api/docs/tokens)
- [Prompt design strategies](https://ai.google.dev/gemini-api/docs/prompting-strategies)

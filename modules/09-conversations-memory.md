# Module 9 — Conversations & Memory

## TL;DR

Multi-turn chat requires you to **manage conversation state** explicitly — the model is stateless between API calls. You append each user and assistant turn to a `history` slice and send the full (or trimmed) context on every request. As history grows, **context limits** force trade-offs: **sliding window** (drop old turns), **summarization memory** (compress middle turns into a digest), or **external memory** (vector DB, key-value store). Production support bots combine session memory with escalation handoff so humans inherit compressed context, not a 200-message paste.

## Concept

Every `GenerateContent` call is independent. The model does not "remember" your last message unless you include it in `contents`. **Conversation memory** is therefore an application concern: what to store, how long to keep it, and how to fit it in the token budget.

Memory layers in typical systems:

| Layer | Scope | Mechanism |
|-------|-------|-----------|
| **Working memory** | Current request | Full message history in prompt |
| **Session memory** | One chat thread | In-memory or Redis history per `session_id` |
| **User memory** | Cross-session | Profile facts, preferences in DB |
| **Long-term / semantic** | Knowledge | RAG over past tickets, docs |

This module focuses on **working + session memory** inside the context window: multi-turn flow, token estimation, sliding window, and summarization.

### Multi-turn message roles

A coherent thread alternates roles (exact names vary by SDK):

```
system/user context → user → model → user → model → ...
```

Rules of thumb:

- Keep **system instructions** at the start (or use API system channel)
- Preserve **pairing** — don't drop a user question without its answer
- After compression, inject a clear marker: `[Earlier conversation summary]`

### Token budget

Models have a **context window** (input + output). You must reserve space for:

- System prompt
- Retrieved RAG chunks (if any)
- Tool definitions and responses
- The model's reply (`max_output_tokens`)

If history alone exceeds the budget, you must compress or retrieve — silent truncation causes amnesia and contradictions.

## How It Really Works (Internals)

### Context growth and compression decision

```mermaid
flowchart TD
    msg["New user message"] --> append["Append to history"]
    append --> estimate["Estimate token count"]
    estimate --> check{"tokens > threshold?"}
    check -->|No| generate["Call LLM with full history"]
    check -->|Yes| strategy{"Compression strategy"}
    strategy --> slide["Sliding window: keep last N turns"]
    strategy --> sum["Summarization: LLM condenses middle"]
    strategy --> hybrid["Hybrid: summary + last K turns"]
    slide --> generate
    sum --> generate
    hybrid --> generate
    generate --> reply["Append model reply to history"]
```

### Sliding window

Drop oldest turns after a fixed count or token limit. Simple and fast.

```
Before: [sys, u1, m1, u2, m2, u3, m3, u4]
After:  [sys, u3, m3, u4]   // keep last 2 Q&A pairs
```

**Pros:** No extra LLM call, deterministic. **Cons:** Loses facts from dropped turns (order numbers, names).

### Summarization memory

When over threshold, call the model to summarize "middle" turns; keep system prompt + summary + recent tail.

```
Before: [sys, u1, m1, u2, m2, u3, m3, u4]
After:  [sys, summary(u1..m2), u3, m3, u4]
```

**Pros:** Retains salient facts cheaply. **Cons:** Summary may omit details; extra latency and cost per compression.

### Hybrid (recommended for support)

| Segment | Content |
|---------|---------|
| Fixed head | System prompt + user profile snippet |
| Compressed middle | Rolling summary updated every N turns |
| Tail | Last 2–4 full Q&A pairs for conversational coherence |

### Token estimation

Exact tokenization requires the model's tokenizer. For budgeting, use heuristics:

- ~4 characters per token (English prose)
- `len(text)/4` or dedicated counters (tiktoken, SDK helpers)
- Count **all** parts: tool JSON, RAG chunks, not just user chat

Always leave **headroom** (10–20%) for tokenizer mismatch and output.

## Why / When / Trade-offs

**Multi-turn memory is essential when:**

- Users refer to prior messages ("that order", "the refund you mentioned")
- Tasks unfold over several clarifying questions
- Tone and constraints must persist (support persona, legal disclaimers)

**Choose sliding window when:**

- Conversations are short (< 10 turns)
- Only recent context matters (debug assistant)
- You cannot afford summarization latency

**Choose summarization when:**

- Sessions run long (support, coaching, coding agents)
- Early turns contain IDs, policies, or commitments you must not lose
- You're already paying for an LLM call each turn

**External memory (vector DB) when:**

- Facts must survive session end
- History is far longer than any window
- Many users × long threads → storing full text is expensive

| Strategy | Cost | Fidelity | Complexity |
|----------|------|----------|------------|
| Full history | High tokens | Perfect until limit | Low |
| Sliding window | Low | Poor for long threads | Low |
| Summarization | +1 LLM call per compress | Good | Medium |
| RAG over history | Embed + search | Retrieves facts, may miss nuance | High |

## Real-Life Scenario

**Customer support escalation** — A user opens chat:

1. *"My order #4521 is late."*
2. Bot checks order API, explains delay.
3. *"What's the refund policy?"*
4. Bot answers from policy RAG.
5. *"I want to speak to a human."*

Without memory, turn 5 loses order `#4521` and the bot asks "which order?" — infuriating. With session memory:

- Turns 1–4 stay in `history` under token budget
- At escalation, attach **structured handoff**: `{order_id: 4521, issue: late_delivery, policy_discussed: refund_14d}`
- Human agent sees summary + last messages, not raw logs

Compression triggers when the session exceeds ~6000 estimated tokens: middle turns summarize to three bullets; tail keeps last two exchanges so "refund policy" context remains adjacent to the escalation request.

Production additions:

- Persist `session_id` in Redis with TTL (24h)
- PII redaction before summarization logs
- Separate **authoritative** order facts in DB from conversational summary

## Gotchas

- **Compressing too aggressively** — Summary drops order IDs. Always pin critical entities in structured fields outside the summary.
- **Summarizing the tail** — Never summarize the most recent turns; coherence breaks.
- **Role confusion** — Injecting summary as `user` vs `system` changes behavior; test your SDK's conventions.
- **Unbounded history in DB** — Memory leak + GDPR issues. TTL and deletion policies required.
- **Tokenizer mismatch** — Estimate says 5k, API returns context length error. Keep threshold at 70–80% of limit.
- **Duplicate system prompts** — Re-appending system every turn wastes tokens; keep one head.
- **Cross-session bleed** — Bug: same history slice shared across users. Scope by `session_id`.
- **Stale summary** — Rolling summary not updated after major topic change causes contradictions. Re-summarize on topic shift detection or every N turns.

## Interview Q&A

**Q: Are LLM chat APIs stateful?**
A: No. State is client-managed. You resend conversation history (or a compressed representation) on each request unless the vendor offers a server-side threads API — which is still stored messages under the hood.

**Q: Sliding window vs summarization — when would you pick each?**
A: Sliding window for short, recency-focused chats with low implementation cost. Summarization when sessions are long and early facts matter (support, sales). Often hybrid: summary + recent verbatim turns.

**Q: How do you estimate tokens in production?**
A: Use the model's tokenizer when available; otherwise conservative heuristics with safety margin. Monitor actual `usage` fields from API responses and calibrate thresholds.

**Q: What should you pass to a human agent on escalation?**
A: Structured ticket fields (IDs, category, sentiment), a short narrative summary, and the last few verbatim messages — not the entire token history.

**Q: How does conversation memory relate to RAG?**
A: Memory is sequential dialogue state; RAG retrieves static or indexed knowledge. Many apps use both: RAG for policy docs, memory for what this user said five minutes ago.

## Try It

**Lab:** [07-chat-memory](../labs/07-chat-memory/README.md)

```bash
go run ./labs/07-chat-memory
```

Interactive ACME support chat compresses history when estimated tokens exceed 6000.

```go
const summarizeThreshold = 6000

history := []*genai.Content{
    genai.NewContentFromText(system, genai.RoleUser),
}

// Each turn:
history = append(history, genai.NewContentFromText(userLine, genai.RoleUser))
history = compressIfNeeded(ctx, client, history)

resp, _ := client.Generate(ctx, history, &genai.GenerateContentConfig{
    Temperature: genai.Ptr(float32(0.5)),
})
history = append(history, genai.NewContentFromText(resp.Text(), genai.RoleModel))
```

```go
func compressIfNeeded(ctx context.Context, client *gemini.Client, history []*genai.Content) []*genai.Content {
    if estimateHistoryTokens(history) < summarizeThreshold {
        return history
    }
    middle := history[1 : len(history)-2] // keep system + last 2 turns
    summary, _ := client.GenerateText(ctx, "Summarize in 3 bullets:\n"+joinTexts(middle), nil)
    return []*genai.Content{
        history[0],
        genai.NewContentFromText("[Earlier conversation summary]\n"+summary, genai.RoleUser),
        history[len(history)-2],
        history[len(history)-1],
    }
}
```

**Exercise ideas:**

- Extract `order_id` with regex and pin it in a fixed header line the compressor never touches
- Compare answer quality with sliding window vs summarization on a 20-turn script
- Add Redis persistence keyed by `session_id`

## Further Reading

- [Gemini multi-turn conversations](https://ai.google.dev/gemini-api/docs/text-generation#multi-turn-conversations)
- [OpenAI conversation state / Assistants threads](https://platform.openai.com/docs/guides/conversation-state)
- [Lost in the Middle (Liu et al.)](https://arxiv.org/abs/2307.03172) — models underweight mid-context information
- [LangChain memory types overview](https://python.langchain.com/docs/concepts/memory/)
- [Redis for session store patterns](https://redis.io/docs/latest/develop/use/patterns/)


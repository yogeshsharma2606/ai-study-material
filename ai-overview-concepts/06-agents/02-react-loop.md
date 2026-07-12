# ReAct Loop

## What is it?

**ReAct** (Reasoning + Acting) is a prompting and agent pattern where the LLM alternates between **thought** (reasoning about what to do), **action** (calling a tool), and **observation** (processing the tool's result) until it can produce a final answer.

Published by Yao et al. (2022), ReAct showed that interleaving reasoning traces with actions improves task success on question answering, fact verification, and interactive decision making compared to acting without explicit reasoning.

### The loop

```
Thought: I need to find the current stock price of Apple.
Action: search("AAPL stock price today")
Observation: Apple Inc. (AAPL) is trading at $198.42 as of market close.

Thought: I have the price. I can answer the user.
Final Answer: Apple (AAPL) is trading at $198.42.
```

### Structured ReAct (function calling)

Modern implementations replace free-text actions with **structured tool calls**:

```json
{
  "thought": "Need stock price",
  "tool": "web_search",
  "arguments": { "query": "AAPL stock price" }
}
```

Frameworks like LangChain's `AgentExecutor` and OpenAI function calling implement this pattern under the hood.

### ReAct vs. other patterns

| Pattern | Flow | When to use |
|---------|------|-------------|
| **ReAct** | Think → Act → Observe (repeat) | General tool use, exploration |
| **Plan-and-Execute** | Plan all steps → execute | Known decomposition, cheaper |
| **Reflection** | Act → critique → retry | Quality-critical outputs |
| **Chain-of-Thought** | Think only, no tools | Pure reasoning, no external data |

### Implementation considerations

- **Scratchpad:** Append each thought/action/observation to context so the model sees full history
- **Stop conditions:** Final answer token, max iterations, or explicit "I cannot complete this"
- **Parsing:** Legacy ReAct parses `Action:` / `Observation:` from text; fragile. Prefer native tool calling APIs.
- **Error handling:** Feed tool errors back as observations ("Error: API timeout") so the model can retry or abort

### Prompt skeleton

```
You are an agent that solves tasks using tools.

Available tools:
- search(query): Search the web
- calculator(expression): Evaluate math

For each step, reason about what to do, then call a tool or give Final Answer.

Task: {user_input}
```

## Real-Life Example

A travel booking assistant uses ReAct to handle: *"Find the cheapest round-trip NYC to London next month and check if I need a visa."*

| Step | Type | Content |
|------|------|---------|
| 1 | Thought | User wants flights + visa info. Start with flight search. |
| 1 | Action | `flight_search(origin="NYC", dest="LON", month="August")` |
| 1 | Observation | 12 results, cheapest $487 on Norse Atlantic |
| 2 | Thought | Have flights. User is US citizen → check UK visa for tourism. |
| 2 | Action | `web_search("US citizen tourist visa UK 2025")` |
| 2 | Observation | No visa required for stays under 6 months (ETA needed from 2025) |
| 3 | Thought | Can answer both parts. |
| 3 | Final | Cheapest flight ~$487 Norse Atlantic. No visa needed; ETA required. |

**Failure case handled:** Step 1 returned zero flights (bad date format). Observation included error message; agent retried with ISO dates and succeeded on step 1b.

## Key Takeaways

- ReAct interleaves **reasoning and action** — the model explains *why* before *what*.
- Use **native function calling** over text parsing when available — more reliable.
- Maintain a **scratchpad** of the full trajectory in context.
- Set **max iterations** and detect **infinite loops** (repeated identical actions).
- Feed **errors as observations** so the agent can recover gracefully.
- ReAct adds latency per step — balance thoroughness with UX expectations.
- Log the full ReAct trace for debugging and user transparency.

## Common Mistakes

1. **Text parsing ReAct in production** — Regex on `Action:` breaks with model format drift; use structured outputs.
2. **Truncated scratchpad** — Dropping early observations makes the agent "forget" what it learned.
3. **No loop detection** — Agent calls `search("flights")` five times identically; burn budget.
4. **Omitting thought step** — Jumping straight to tools reduces accuracy on multi-hop tasks.
5. **Huge observations in context** — Dumping 10k-token API responses overwhelms context; summarize tool outputs.
6. **Wrong stop condition** — Model says "Final Answer" mid-task before gathering required data.
7. **Not testing edge cases** — Tool returns empty, malformed JSON, or permission denied — agent must handle all three.

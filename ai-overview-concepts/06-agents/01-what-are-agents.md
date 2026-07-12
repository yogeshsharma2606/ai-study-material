# What Are Agents?

## What is it?

An **AI agent** is a system where an LLM drives a loop of reasoning and action toward a goal, using **tools** to interact with the outside world and **observations** from those tools to decide what to do next. Unlike a single-shot prompt ("answer this question"), an agent may take many steps — search, calculate, call APIs, write files — before producing a final response.

### Core components

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Goal /    │────▶│    LLM      │────▶│   Action    │
│   Task      │     │  (reasoning)│     │  (tool call)│
└─────────────┘     └──────▲──────┘     └──────┬──────┘
                           │                    │
                           │    ┌───────────────┘
                           │    ▼
                     ┌─────────────┐
                     │ Observation │
                     │  (result)   │
                     └─────────────┘
```

| Component | Role |
|-----------|------|
| **LLM** | Decides next action based on goal, history, and observations |
| **Tools** | Functions the agent can invoke (search, DB, code, APIs) |
| **Memory** | Conversation history, scratchpad, long-term store |
| **Planner** (optional) | Breaks complex goals into subtasks |
| **Guardrails** | Limits on steps, cost, allowed tools, human approval |

### Degrees of autonomy

| Level | Description | Example |
|-------|-------------|---------|
| **Assistant** | Suggests actions; human executes | Copilot autocomplete |
| **Semi-autonomous** | Executes with confirmation | "Send this email?" → user approves |
| **Autonomous** | Executes until goal or limit | Cron job agent triaging tickets |

### Agents vs. workflows

**Workflows** (LangGraph nodes, n8n, Airflow) have predefined paths. **Agents** choose paths dynamically. Use workflows when steps are known; use agents when the path depends on intermediate results.

| Use workflow when | Use agent when |
|-------------------|----------------|
| Steps are fixed | Path is unpredictable |
| Compliance needs audit trail per step | Exploration is required |
| Latency must be minimal | Quality beats speed |

### Popular frameworks

- **LangChain / LangGraph** — Chains, agents, stateful graphs
- **CrewAI** — Role-based multi-agent teams
- **AutoGen** — Conversational multi-agent (Microsoft)
- **OpenAI Assistants API** — Managed threads, tools, code interpreter
- **Claude tool use** — Native function calling in Messages API

## Real-Life Example

A DevOps team deploys an **incident triage agent** in Slack:

**Goal:** "Investigate alert `high-latency-api-prod` and summarize root cause."

**Agent loop:**
1. **Think:** Need alert details → call `pagerduty.get_incident`
2. **Observe:** Incident started 14:32 UTC, service `payment-api`
3. **Think:** Check recent deploys → call `github.list_commits`
4. **Observe:** Deploy at 14:28 UTC, changed connection pool settings
5. **Think:** Pull error logs → call `datadog.query_logs`
6. **Observe:** `ConnectionPoolExhausted` errors spike post-deploy
7. **Think:** Sufficient evidence → write summary, suggest rollback

**Guardrails:** Max 10 tool calls, read-only on production DB, must cite log timestamps in summary.

**Outcome:** Mean time to initial diagnosis dropped from 25 minutes (human) to 4 minutes (agent draft, human confirms).

## Key Takeaways

- Agents = **LLM + tools + feedback loop**, not just a smarter chatbot.
- Autonomy is a spectrum — start semi-autonomous with human approval.
- Agents excel at **multi-step, branching tasks**; overkill for single-shot Q&A.
- **Guardrails** (step limits, tool allowlists, cost caps) are non-negotiable in production.
- Prefer **workflows** when the path is known; agents when it isn't.
- Every tool call is a failure surface — design tools to return clear, parseable observations.
- Observability (log every thought, action, observation) is essential for debugging.

## Common Mistakes

1. **Calling everything an agent** — A RAG chatbot with one retrieval step is not an agent.
2. **Unbounded loops** — Without max iterations, agents burn tokens and API quotas indefinitely.
3. **Too many tools** — 50 tools confuse the model; curate 5–15 well-described tools per task.
4. **No human in the loop for destructive actions** — Auto-deleting resources or sending emails without approval.
5. **Opaque reasoning** — Black-box agent decisions are impossible to debug or trust.
6. **Ignoring latency** — 15 sequential API calls × 2s LLM each = unusable for real-time UX.
7. **No fallback** — When the agent fails, users need a clear error and escalation path.

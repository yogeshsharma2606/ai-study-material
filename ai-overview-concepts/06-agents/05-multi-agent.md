# Multi-Agent

## What is it?

A **multi-agent system** coordinates multiple LLM-powered agents — each with its own role, tools, and instructions — to solve tasks that are too complex, too broad, or too specialized for a single agent.

Patterns range from simple manager–worker delegation to conversational debate between peer agents.

### Why multiple agents?

| Reason | Example |
|--------|---------|
| **Specialization** | Research agent + writer agent + critic agent |
| **Context isolation** | Each agent has focused tools and smaller context |
| **Parallelism** | Three agents research competitors simultaneously |
| **Checks and balances** | Critic agent reviews planner's output before execution |
| **Role clarity** | "You are a security reviewer" beats one agent juggling hats |

### Common architectures

**1. Manager / Worker (hierarchical)**
```
User → Manager → delegates → [Worker A, Worker B, Worker C]
                      ↓
              Manager synthesizes → User
```

**2. Sequential pipeline**
```
Researcher → Analyst → Writer → Editor → Output
```

**3. Debate / consensus**
```
Agent A proposes → Agent B critiques → Agent A revises → ... → Final
```

**4. Handoff (router)**
```
Router classifies intent → hands off to Specialist Agent (billing / tech / sales)
```

### Framework patterns

| Framework | Model |
|-----------|-------|
| **CrewAI** | Role + goal + backstory per agent; manager coordinates |
| **AutoGen** | Group chat between agents; human optional participant |
| **LangGraph** | Graph of agent nodes with explicit state and edges |
| **OpenAI Swarm** | Lightweight handoffs between agent contexts |

### Communication mechanisms

- **Shared state / blackboard** — All agents read/write a central state object
- **Message passing** — Agents send messages to each other or a manager
- **Shared memory** — Vector store or DB all agents query
- **Structured handoff** — `transfer_to_agent_b(context_summary, open_items)`

### Design considerations

| Decision | Options |
|----------|---------|
| Who routes? | Fixed pipeline, LLM manager, rule-based router |
| Shared or private context? | Full history vs. summarized handoff |
| Conflict resolution | Manager decides, vote, or human escalation |
| Termination | Max rounds, consensus signal, manager approval |

## Real-Life Example

A software consultancy uses a **multi-agent proposal generator**:

| Agent | Role | Tools |
|-------|------|-------|
| **Intake** | Clarifies requirements with structured questions | CRM lookup |
| **Researcher** | Gathers client industry context, competitors | Web search, RAG over past proposals |
| **Architect** | Designs technical solution and timeline | Internal wiki, pricing calculator |
| **Writer** | Drafts proposal document | Document template tool |
| **Reviewer** | Checks consistency, flags overpromises | Read-only access to draft |

**Flow:**
1. Intake agent interviews user (3 rounds max), writes requirements brief
2. Manager spawns Researcher + Architect in **parallel** with brief
3. Writer receives research + architecture summaries (not full 50k-token traces)
4. Reviewer scores draft; if score < 0.8, returns specific edits to Writer (max 2 loops)
5. Manager delivers final PDF

**Results:** Proposal draft time 6 hours → 45 minutes. Human still reviews before send.

**Failure handled:** Architect agent proposed unsupported integration; Reviewer caught it, Writer revised scope language.

## Key Takeaways

- Multi-agent systems trade **orchestration complexity** for specialization and quality on large tasks.
- **Manager–worker** is the most common production pattern; start there.
- Pass **summaries between agents**, not full conversation history — context limits bite fast.
- Define **clear roles** with narrow tool access per agent (principle of least privilege).
- Set **max rounds** and termination conditions to prevent agent chatter loops.
- **Parallelize** independent subtasks (research branches) to save wall-clock time.
- Instrument inter-agent messages for debugging — "why did Writer ignore Architect?" needs logs.

## Common Mistakes

1. **Multi-agent by default** — Single ReAct agent handles 80% of tasks; don't over-engineer.
2. **Agent telephone game** — Summaries degrade each hop; use structured handoff schemas.
3. **Unclear ownership** — Two agents both think the other will call the API; nothing happens.
4. **Infinite debate** — Critic and writer loop forever; cap revision rounds.
5. **Duplicate tools everywhere** — Every agent gets 20 tools; specialization is lost.
6. **No shared ground truth** — Agents work from inconsistent facts; use shared state or RAG.
7. **Ignoring cost** — 5 agents × 10 LLM calls each = 50× single-agent cost; budget accordingly.

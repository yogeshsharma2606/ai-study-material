# Planning

## What is it?

**Planning** in AI agents means decomposing a complex goal into ordered (or parallel) subtasks before or during execution. While ReAct decides one step at a time, planning produces a roadmap — explicit steps the agent (or multiple agents) follows to reach the goal.

Planning reduces wasted tool calls, improves success on multi-hop tasks, and makes agent behavior auditable.

### Planning approaches

| Approach | How | Pros | Cons |
|----------|-----|------|------|
| **Upfront planning** | LLM outputs full plan, then executes | Predictable, fewer LLM calls | Plan may be wrong before any observation |
| **Iterative replanning** | Plan → execute step → replan with new info | Adapts to reality | More LLM calls |
| **Hierarchical (HTN)** | High-level plan → sub-planner per step | Handles deep tasks | Complex to implement |
| **LLM-as-planner + executor** | Planner model writes steps; worker model executes | Role separation | Two models to maintain |

### Plan-and-Execute pattern

```
User goal
    ↓
Planner LLM → [Step 1, Step 2, Step 3, ...]
    ↓
For each step:
    Executor LLM + tools → observation
    ↓ (optional)
Replanner → updated remaining steps
    ↓
Final synthesis
```

### When planning helps

- Task requires **5+ distinct steps** (research report, data pipeline debug)
- Steps have **dependencies** (can't send email before drafting)
- **Cost control** — planner uses cheap model; executor uses capable model only on hard steps
- **Human review** — show plan for approval before execution

### When planning hurts

- Simple 1–2 tool tasks (overhead exceeds benefit)
- Highly exploratory tasks where the path is unknown until step 3
- Strict latency requirements

### Plan representation

**Natural language:**
```
1. Search for Q2 revenue figures
2. Compare against Q1
3. Identify top 3 growth drivers
4. Write executive summary
```

**Structured (preferred for parsing):**
```json
{
  "steps": [
    { "id": 1, "action": "search", "depends_on": [], "description": "..." },
    { "id": 2, "action": "compare", "depends_on": [1], "description": "..." }
  ]
}
```

### Replanning triggers

- Tool returned unexpected or empty result
- User changed requirements mid-task
- Step failed after max retries
- New information invalidates remaining steps

## Real-Life Example

**Task:** "Analyze why signup conversion dropped last week and recommend fixes."

**Initial plan (planner LLM):**
1. Pull signup funnel metrics for last 14 days
2. Compare week-over-week by step (landing → form → verify → complete)
3. Check for deploys or experiments during drop period
4. Segment by traffic source and device
5. Synthesize findings and recommend actions

**Execution:**
- Steps 1–2: `analytics.query` → drop concentrated at "verify email" step (−23%)
- Step 3: `github.commits` → email provider SDK updated Tuesday
- **Replan:** Insert step 3b — `check_email_delivery_logs`
- 3b finding: 18% bounce rate spike
- Steps 4–5 proceed with adjusted hypothesis

**Output:** Structured report with evidence chain per recommendation.

**Without planning:** ReAct agent queried random metrics for 12 steps before stumbling on email logs — 3× token cost, missed device segmentation.

## Key Takeaways

- Planning trades **upfront LLM cost** for fewer wasted actions and better outcomes on complex tasks.
- Use **Plan-and-Execute** when steps are somewhat predictable; pure ReAct when highly exploratory.
- **Replanning** is essential — first plans are wrong; build replan triggers into the loop.
- Represent plans in **structured JSON** when downstream code must parse or display them.
- Show plans to users for **approval** on high-stakes workflows.
- Consider **cheaper models for planning**, expensive models for execution/synthesis.
- Cap plan length — 7±2 steps per plan level keeps executors focused.

## Common Mistakes

1. **Over-planning simple tasks** — 6-step plan to look up one fact adds latency for no gain.
2. **Rigid plans** — No replanning when step 2 reveals the approach is wrong.
3. **Plans without dependencies** — Parallel-safe steps run sequentially, wasting time.
4. **Monolithic plans** — 25-step plan in one shot; errors compound. Use hierarchical planning.
5. **Planner with no tool awareness** — Plans steps the available tools can't execute.
6. **No plan visibility** — Users see spinner for 2 minutes with no idea what's happening.
7. **Executing plan without validation** — Planner hallucinates a "sentiment_analysis" tool that doesn't exist.

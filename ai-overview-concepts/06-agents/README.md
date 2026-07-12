# Chapter 06: AI Agents

Agents extend LLMs from text generators into systems that **perceive, reason, act, and observe** in a loop. This chapter covers what agents are, the ReAct pattern, tool use, planning, and multi-agent architectures.

## Topics

| # | Topic | File |
|---|-------|------|
| 1 | What Are Agents? | [01-what-are-agents.md](./01-what-are-agents.md) |
| 2 | ReAct Loop | [02-react-loop.md](./02-react-loop.md) |
| 3 | Tool Use | [03-tool-use.md](./03-tool-use.md) |
| 4 | Planning | [04-planning.md](./04-planning.md) |
| 5 | Multi-Agent | [05-multi-agent.md](./05-multi-agent.md) |

## How to Read This Chapter

1. **What Are Agents** establishes the mental model — autonomy, tools, and feedback loops.
2. **ReAct Loop** is the foundational pattern most frameworks implement.
3. **Tool Use** covers designing reliable function calling and integrations.
4. **Planning** addresses decomposition for complex, multi-step tasks.
5. **Multi-Agent** explores when and how to split work across specialized agents.

## Agent vs. Chain vs. RAG

| Pattern | Behavior | Example |
|---------|----------|---------|
| **Chain** | Fixed sequence of steps | Summarize → translate → email |
| **RAG** | Retrieve then generate once | Q&A over docs |
| **Agent** | Dynamic loop until goal met | Research topic, file ticket, send report |

## Prerequisites

- LLM fundamentals and prompting (Chapters 01–03)
- RAG basics (Chapter 05) — agents often use retrieval as a tool

# Scenario-Based Interview Questions

## What is it?

Scenario-based questions present a **concrete situation** — often messy, incomplete, or production-adjacent — and ask how you'd respond. There's rarely one correct answer. Interviewers evaluate structured thinking, prioritization, communication, and whether you've encountered similar problems.

Format: read the scenario, ask clarifying questions, outline your approach, identify risks, propose metrics, and describe follow-up. Practice out loud with a timer (5–8 minutes per scenario).

## Real-Life Example

**Scenario given:** "Users report the legal Q&A bot cited outdated policy after a company-wide policy update last Monday. Retrieval seems fine in your spot checks."

**Strong candidate flow:**
1. **Clarify** — When was index last rebuilt? Partial vs. full update? Can users share the bad citation?
2. **Hypothesize** — Stale index, duplicate doc versions (old chunks still indexed), cache layer, or user viewing cached answer
3. **Investigate** — Query logs for cited chunk IDs; compare `doc_version` in index vs. CMS; check ingest job logs from Monday
4. **Fix** — Immediate: force re-index of legal namespace; purge CDN/cache; communicate to users
5. **Prevent** — Version metadata on chunks; block answers when retrieved version < latest; ingest webhook triggers partial re-index
6. **Measure** — Add eval case per major policy doc; alert on version mismatch in citations

This structured response beats jumping to "we need better embeddings."

## Scenario List

### RAG — Production Incidents

**S1.** Users say the bot "makes things up" about product pricing. Support escalations up 40% this week. What do you do?

**S2.** After deploying a new embedding model Friday night, Monday morning retrieval quality tanked. Walk through your response.

**S3.** A customer uploaded a PDF to their private knowledge base. Now the bot tells other users information from that PDF. How is this possible and how do you fix it?

**S4.** Retrieval returns the right document but the answer is always wrong for tables and pricing grids. Diagnosis and fix?

**S5.** Legal team says citations are correct but the answer misinterprets the cited clause. Is this a RAG problem? How do you fix it?

**S6.** Your chunking pipeline processed 10,000 docs. Users report answers mix content from page headers/footers ("Copyright 2024..."). What happened and what's the fix?

### Agents — Failures & Abuse

**S7.** An agent sent 200 emails to customers overnight due to a loop bug. Postmortem and prevention?

**S8.** User tricked the support agent into applying a 100% discount code via prompt injection. What failed and what do you ship?

**S9.** Agent completes tasks but takes 45 seconds average (15 tool calls). Product wants sub-5-second UX. Options?

**S10.** Agent frequently calls the wrong tool — `delete_ticket` instead of `close_ticket`. How do you debug and fix?

### Evaluation & Quality

**S11.** PM wants to ship tomorrow. Your eval set shows faithfulness at 78% (threshold 90%). What do you tell them?

**S12.** Automated eval says 95% pass rate. User thumbs-down rate is 25%. How do you reconcile this?

**S13.** You have budget for 100 human labels this month. How do you spend them across 3 product features?

**S14.** New model scores higher on automated metrics but beta users prefer the old model. Decision process?

### Scale & Migration

**S15.** Company acquired a subsidiary. You need to merge 5M docs into RAG with different formats and languages. Plan?

**S16.** OpenAI announces deprecation of the embedding model you indexed 100M vectors with — 90-day sunset. Your plan?

**S17.** Vector DB costs doubled this quarter. CFO wants 50% reduction. What levers do you pull?

### Security & Compliance

**S18.** Security scan found user prompts logged with PII in plaintext. Immediate actions and long-term fix?

**S19.** Red team demonstrated indirect prompt injection via a malicious Confluence page in your index. Mitigation plan?

**S20.** EU regulator asks how you ensure no US person's data is in embeddings sent to a US API. Answer?

### Cross-Functional & Product

**S21.** Sales demo'd a feature using GPT-4. Production uses GPT-4o-mini for cost. Prospect complains quality differs. Response?

**S22.** Non-technical CEO asks "can't we just train our own model on all company data?" — How do you respond?

**S23.** Two teams built separate RAG systems with duplicate indexes and inconsistent answers. Consolidation plan?

**S24.** Feature flag rollout: 5% of users get new RAG pipeline. What metrics decide full rollout vs. rollback?

### Design Scenarios (Open-Ended)

**S25.** Design a copilot for software engineers that reads codebase + docs + Jira. 30-minute whiteboard.

**S26.** Build an internal "ask HR" bot. HR policies change quarterly; some info is confidential per employee. Design it.

**S27.** Customer wants AI chat on their e-commerce site — 2M products, real-time inventory, brand voice requirements. Approach?

**S28.** Hospital wants discharge instructions generator from doctor notes. Regulatory constraints apply. Architecture?

## How to Structure Your Answer

Use **SCARF** or similar:

1. **Situation** — Restate the problem in your words
2. **Clarify** — 2–3 questions you'd ask
3. **Hypothesize** — Ranked list of likely causes
4. **Act** — Immediate mitigation + root cause fix
5. **Prevent** — Process, eval, monitoring changes
6. **Measure** — How you'll know it's fixed

## Key Takeaways

- Scenario questions test **judgment under uncertainty**, not memorized definitions.
- Always **ask clarifying questions** before solving — interviewers leave gaps intentionally.
- Separate **immediate mitigation** from **root cause fix** from **long-term prevention**.
- Reference **specific metrics** (faithfulness, recall@k, citation version match) in your response.
- Acknowledge **stakeholder tension** (ship date vs. quality) and how you'd communicate tradeoffs.
- Real experience helps — borrow stories from debugging, incidents, or migrations you've seen.
- 5–8 minutes structured beats 15 minutes rambling.

## Common Mistakes

1. **Solving before clarifying** — Assumptions lead to wrong diagnosis.
2. **Single root cause** — Production issues are often multi-factor; show hypothesis ranking.
3. **Only technical fix** — Ignoring comms to users, legal, or support teams.
4. **No prevention** — Fix the bug but not the eval/monitoring that would've caught it.
5. **Over-engineering** — Rebuilding the platform when re-index + cache purge fixes S1.
6. **Under-engineering** — "Add a filter" for systemic permission leak (S3).
7. **No metrics** — "We'll monitor it" without naming what you'd alert on.

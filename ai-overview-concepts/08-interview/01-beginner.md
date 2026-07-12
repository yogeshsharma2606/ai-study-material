# Beginner Interview Questions

## What is it?

Beginner-level AI interview questions test foundational literacy: what LLMs are, how they differ from traditional ML, basic prompting concepts, and awareness of common patterns like RAG and fine-tuning. Interviewers expect clear definitions, not deep implementation — but vague hand-waving fails.

These questions appear in phone screens, graduate roles, and cross-functional interviews where engineers need to collaborate with AI teams.

## Real-Life Example

A backend engineer transitioning to an AI platform team faced a 30-minute screen:

- "What's the difference between fine-tuning and RAG?" — She explained RAG as dynamic retrieval vs. fine-tuning as weight updates; mentioned when each fits.
- "What is temperature?" — Described it as randomness control with an example (creative writing vs. factual Q&A).
- "How would you know if your chatbot is bad?" — Mentioned user feedback, eval datasets, and hallucination — enough to advance.

She prepared by drilling the question list below with flashcard-style answers under 90 seconds each.

## Question List

### LLM Fundamentals

1. What is a large language model? How does it differ from a traditional classification model?
2. What is a token? Why do tokens matter for cost and context limits?
3. What is the context window? What happens when you exceed it?
4. Explain temperature and top-p sampling. When would you use low vs. high temperature?
5. What is the difference between pre-training, fine-tuning, and inference?
6. What is a hallucination? Why do LLMs hallucinate?
7. What is the difference between open-source models (Llama, Mistral) and proprietary APIs (GPT, Claude)?
8. What is an API rate limit and why does it affect application design?

### Prompting Basics

9. What is a system prompt vs. a user prompt?
10. What is few-shot prompting? Give an example.
11. What is chain-of-thought prompting? When is it useful?
12. How would you instruct a model to say "I don't know" instead of guessing?
13. What is prompt injection in simple terms?

### RAG & Data (Intro Level)

14. What is RAG and why is it used?
15. What is an embedding in plain language?
16. What is a vector database and what problem does it solve?
17. What is chunking and why can't you just embed an entire 500-page PDF as one vector?
18. What is the difference between keyword search and semantic search?

### Fine-Tuning & Adaptation (Awareness)

19. When would you choose RAG over fine-tuning?
20. When would you choose fine-tuning over RAG?
21. What is LoRA and why is it popular?

### Agents (Awareness)

22. What is an AI agent in simple terms?
23. What is a tool / function call in the context of LLMs?
24. How is an agent different from a chatbot that just answers questions?

### Evaluation & Safety (Awareness)

25. How would you evaluate if a chatbot gives good answers?
26. What is human-in-the-loop and why is it used?
27. What are guardrails in an LLM application?

### General Engineering

28. How would you handle API failures or timeouts from an LLM provider?
29. Why should you log prompts and responses in production?
30. What is streaming and why do chat UIs use it?

## Key Takeaways

- Beginner interviews reward **clear, concise definitions** with one concrete example each.
- Know the **RAG vs. fine-tuning** decision at a high level — it's asked constantly.
- Understand **tokens, context window, temperature** — the operational basics of every LLM app.
- Show awareness of **hallucination, eval, and guardrails** even if you haven't built them.
- You don't need to derive transformers math; you do need to explain what problems LLMs solve.
- Practice **90-second answers** — interviewers will probe deeper if they want more.

## Common Mistakes

1. **Defining LLM as "AI that understands language"** — Too vague; mention training on text, next-token prediction, probabilistic output.
2. **Confusing embeddings with fine-tuning** — Embeddings are vectors for search; fine-tuning updates model weights.
3. **Saying RAG "eliminates hallucination"** — It reduces but doesn't eliminate; grounding and eval still matter.
4. **Ignoring cost** — Tokens cost money; beginners who mention cost stand out positively.
5. **No examples** — "Temperature controls randomness" vs. "Low temperature (0.2) for SQL generation, high (0.9) for brainstorming."
6. **Pretending to know acronyms** — Say "I'm not sure, but I'd guess..." rather than inventing.
7. **Only knowing buzzwords** — "We'd use LangChain" without explaining what problem it solves.

# Learning Path

## What is it?

This handbook is a structured introduction to generative AI, large language models (LLMs), and practical API usage. It is designed for developers, technical leads, and curious professionals who want to understand AI concepts deeply enough to build real applications—not just follow tutorials.

The path moves from **why** (motivation and context) through **how** (foundations and internals) to **do** (Gemini API and prompting). Each chapter builds on the previous one. Skipping ahead to prompting without understanding tokens and context windows leads to frustration; skipping foundations makes LLM internals feel like magic instead of engineering.

**Recommended pace:** One chapter per week for a thorough read, or one topic per day for an intensive two-week sprint. Revisit priority topics (temperature, context window, hallucinations, chain-of-thought) after you have built at least one small project.

## Real-Life Example

Imagine you are onboarding a new team member who will integrate Gemini into your product. You hand them this handbook with a simple schedule:

- **Week 1:** Chapters 00 and 01 — they understand what ML is and why GenAI differs from rule-based systems
- **Week 2:** Chapter 02 — they can explain why the model sometimes invents facts and how context limits affect long documents
- **Week 3:** Chapters 03 and 04 — they ship a prototype with streaming, proper `generationConfig`, and prompts that use chain-of-thought for complex tasks

After three weeks, that person can debug "the model gave a wrong answer" by checking temperature, context size, and prompt structure—not by randomly changing the prompt.

## Key Takeaways

- Follow chapters in order; later topics assume earlier vocabulary
- Priority deep-dive files (marked in chapter READMEs) deserve a second read after hands-on practice
- Pair reading with a small project: a CLI that calls Gemini, a summarizer, or a Q&A bot over your own docs
- Use the "Common Mistakes" section in each topic as a checklist before production deployments

## Common Mistakes

- **Treating the handbook as reference-only** — Reading without building leaves gaps; concepts like temperature only click when you change them and observe output
- **Skipping Chapter 01** — Jumping straight to LLM APIs without ML foundations leads to misconfigured models and unrealistic expectations
- **Reading everything once** — LLM internals and prompting improve with repetition; schedule a review after your first production issue
- **Ignoring security topics** — Prompt injection (Chapter 04) is not optional if users can type into your application

# Model Families

## What is it?

**Model families** are product lines from labs or open-source communities sharing architecture, training data philosophy, and API surfaces—but differing in size, modality, context length, latency, and cost.

Major families (as of common production use):

| Family | Provider / origin | Typical strengths |
|--------|-------------------|-------------------|
| **Gemini** | Google | Multimodal (text, image, audio, video), integration with Google Cloud, long-context variants |
| **GPT** | OpenAI | Broad ecosystem, tool use, widespread third-party support |
| **Claude** | Anthropic | Long context, document analysis, safety-focused positioning |
| **Llama / Mistral / Qwen** | Open weights | Self-hosting, customization, data residency control |

Within each family, **tiers** matter more than brand:

- **Pro / Ultra** — Higher quality, slower, pricier; complex reasoning
- **Flash / Mini / Haiku** — Lower latency and cost; good for high-volume or simple tasks

Capabilities change per **version** (`gemini-2.0-flash` vs `gemini-1.5-pro`). Pin versions in production; read release notes before upgrading.

### Choosing a model

Decision matrix:

1. **Modality** — Need image/video input? Filter to multimodal models
2. **Context length** — Document size vs RAG strategy
3. **Latency SLA** — User-facing chat vs batch
4. **Cost at your token volume** — Flash at scale often beats Pro on cost per successful task
5. **Compliance** — Region, data processing terms, VPC options
6. **Tooling** — Function calling, JSON schema, caching, batch API

Run **head-to-head evals** on your prompts and data; leaderboard scores rarely predict your domain performance.

## Real-Life Example

A document processing pipeline stages models:

- **Ingest:** Gemini Flash extracts tables from PDF scans (cheap, fast, multimodal)
- **QA:** Gemini Pro answers analyst questions with RAG over extracted tables
- **Red-team:** Adversarial prompts tested on both; upgrade safety filters if jailbreak rate exceeds threshold

They avoid running Pro on every page of every PDF—10× cost savings with negligible quality loss on OCR-style extraction.

## Key Takeaways

- Families differ in modality, context, ecosystem, and deployment model (API vs self-host)
- Tier selection (Flash vs Pro) often dominates family selection for unit economics
- Pin model versions; upgrades are regression-test events
- Open weights trade API convenience for ops ownership

## Common Mistakes

- **Defaulting to the largest model** — Latency and cost scale; quality may not
- **Mixing model versions mid-conversation** — Behavior and token limits change abruptly
- **Ignoring deprecation schedules** — Migrate before shutdown dates
- **Choosing on marketing context length alone** — RAG may still outperform naive mega-prompts

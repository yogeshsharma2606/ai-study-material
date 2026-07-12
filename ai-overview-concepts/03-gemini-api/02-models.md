# Models

## What is it?

A **model ID** string selects which Gemini variant handles your request—for example `gemini-2.0-flash`, `gemini-2.5-pro-preview-03-25`. Each ID differs in:

- Quality and reasoning depth
- Input/output modalities (text-only vs image/audio/video)
- Context window size
- Latency and throughput
- Pricing tier
- Feature support (function calling, JSON mode, caching, batch)

List available models via API or documentation; **do not hardcode** without a config layer—IDs evolve.

Selection heuristic:

| Need | Direction |
|------|-----------|
| High-volume classification/extraction | Flash-class |
| Complex analysis, coding, multi-step | Pro-class |
| Images in prompt | Multimodal-capable ID |
| Huge single document | Long-context variant or RAG |

Always evaluate on **your** eval set when switching models.

## Real-Life Example

Configuration-driven model map in `config.yaml`:

```yaml
models:
  default: gemini-2.0-flash
  deep_analysis: gemini-2.5-pro-preview-03-25
  vision_ocr: gemini-2.0-flash
```

Feature flags route traffic; A/B tests compare edit-distance on human-reviewed drafts. When Google releases a new Flash revision, ops updates YAML and runs regression suite—no code deploy for ID strings.

## Key Takeaways

- Model ID is a versioned product choice, not a cosmetic label
- Flash for scale; Pro for hard tasks; confirm modality support
- Centralize IDs in config for painless upgrades and rollbacks

## Common Mistakes

- **Using preview models in prod without pin strategy** — Preview IDs may change or retire
- **Assuming feature parity** — JSON schema, context caching, and batch may vary by model
- **No fallback model** — If primary is rate-limited, degrade gracefully to Flash with user notice

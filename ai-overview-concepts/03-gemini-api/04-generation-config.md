# Generation Config

## What is it?

`generationConfig` (and related fields like `safetySettings`) parameterize inference behavior on each `generateContent` call.

Common fields:

| Field | Purpose |
|-------|---------|
| `temperature` | Randomness (see Chapter 02 deep dive) |
| `topP`, `topK` | Nucleus / top-k sampling |
| `maxOutputTokens` | Cap response length |
| `stopSequences` | Halt generation when string appears |
| `candidateCount` | Number of alternative completions |
| `responseMimeType` | e.g. `application/json` for JSON mode |
| `responseSchema` | Structured output constraint |

```python
response = client.models.generate_content(
    model="gemini-2.0-flash",
    contents="List three colors as JSON array.",
    config={
        "temperature": 0.1,
        "max_output_tokens": 256,
        "response_mime_type": "application/json",
    },
)
```

**Safety settings** adjust block thresholds per harm category (harassment, hate speech, etc.). Enterprise apps tune these with legal/comms guidance—not max permissiveness by default.

Separate **systemInstruction** (persistent behavior) from **generationConfig** (per-call inference knobs).

## Real-Life Example

Invoice parser endpoint:

- `temperature: 0`
- `response_schema` matching `{ vendor, date, line_items[] }`
- `max_output_tokens: 2048`
- Post-validate with Pydantic; on failure, retry once with repair prompt

Changing `temperature` to 0.8 for "better OCR" increases JSON syntax errors 5×—generation config is part of the API contract.

## Key Takeaways

- generationConfig shapes length, randomness, and structure—not domain knowledge
- JSON schema mode reduces parse errors; still validate server-side
- Safety settings are product decisions; test edge cases after changes

## Common Mistakes

- **maxOutputTokens too low** — Truncated JSON mid-object; users see cryptic partial responses
- **Conflicting JSON mode and prose prompts** — Ask for raw JSON only when using `application/json`
- **One global config for all endpoints** — Extraction and brainstorming need different profiles
- **Disabling safety without review** — Compliance and abuse risk

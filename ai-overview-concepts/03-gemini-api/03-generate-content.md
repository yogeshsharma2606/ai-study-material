# Generate Content

## What is it?

`generateContent` is the primary RPC for text and multimodal generation. You send **contents** (a conversation structure with roles and parts) and receive **candidates** (model responses).

Core structure:

- **role:** `user` or `model` (and `system` via `systemInstruction` in many SDKs)
- **parts:** text, inline image bytes, file URIs, etc.

```python
from google import genai

client = genai.Client()
response = client.models.generate_content(
    model="gemini-2.0-flash",
    contents="Explain Kubernetes Pods in three bullet points.",
)
print(response.text)
```

Multi-turn: pass a list of `Content` objects alternating user/model messages.

```python
contents = [
    {"role": "user", "parts": [{"text": "What is a Service?"}]},
    {"role": "model", "parts": [{"text": "A Service routes traffic to Pods..."}]},
    {"role": "user", "parts": [{"text": "How does ClusterIP differ from LoadBalancer?"}]},
]
```

Response handling:

- Check `response.candidates[0].finish_reason` — `STOP`, `MAX_TOKENS`, `SAFETY`, etc.
- Empty or blocked candidates require fallback UX
- `usage_metadata` reports token counts for billing observability

## Real-Life Example

Internal wiki Q&A service:

1. User question + retrieved chunks assembled into `contents`
2. `systemInstruction` sets tone, citation rules, and refusal policy
3. `generate_content` returns answer with `finish_reason`
4. If `SAFETY`, log prompt hash and return generic message; if `MAX_TOKENS`, prompt user to narrow question

Structured logging of `usage_metadata` feeds a Grafana dashboard: tokens per team per day.

## Key Takeaways

- Contents are role-structured messages with multimodal parts
- Always inspect finish reason and handle blocked/empty responses
- Log usage_metadata for cost attribution

## Common Mistakes

- **Assuming `response.text` always exists** — Blocked safety or empty candidates throw or return null
- **Unbounded conversation history** — Resending entire chat blows context and cost
- **Ignoring systemInstruction** — Putting rules only in first user message weakens adherence across turns

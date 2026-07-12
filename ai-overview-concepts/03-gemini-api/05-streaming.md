# Streaming

## What is it?

**Streaming** returns the model output incrementally as tokens are generated, rather than waiting for the full completion. Improves perceived latency in chat UIs and allows early cancellation.

SDK pattern (Python):

```python
stream = client.models.generate_content_stream(
    model="gemini-2.0-flash",
    contents="Write a short poem about clouds.",
)
for chunk in stream:
    print(chunk.text, end="", flush=True)
```

Each chunk may contain a **delta** of text. Aggregate client-side for logging; display progressively for UX.

Considerations:

- **Partial JSON** — Do not parse structured output until stream completes (or use incremental parsers with caution)
- **Timeouts** — Long streams need heartbeat and client disconnect handling
- **Billing** — Typically same tokens whether streamed or not
- **Error mid-stream** — Handle network drops; show retry affordance

Server-sent events (SSE) or WebSockets wrap streams for browser clients via your backend proxy.

## Real-Life Example

Coding assistant UI:

- Stream tokens into Monaco editor at 30–80 ms perceived start
- User hits Esc → abort controller cancels HTTP stream, saving tokens if backend supports cancel
- Final message persisted to DB only after `finish_reason: STOP`

Without streaming, users stare at a spinner for 8 seconds on long answers; support tickets drop 25% after streaming ship.

## Key Takeaways

- Streaming improves UX latency, not necessarily total generation time
- Buffer carefully for structured outputs
- Support cancellation to save cost on abandoned requests

## Common Mistakes

- **Parsing JSON per chunk** — Invalid until complete
- **No backpressure on slow clients** — Memory buildup; disconnect stale streams
- **Exposing raw API stream to browser with embedded key** — Proxy through authenticated backend
- **Assuming chunks align with words** — UI should handle mid-word splits gracefully

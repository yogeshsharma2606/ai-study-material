# Tool Use

## What is it?

**Tool use** (function calling) lets an LLM invoke external functions during generation. The model outputs structured JSON specifying which tool to call and with what arguments; your runtime executes the function and returns the result to the model for the next step.

Tools are how agents read databases, send emails, run code, search the web, and interact with any API — anything beyond generating text from training data.

### How function calling works

```
1. You define tools (name, description, JSON schema for parameters)
2. User sends a message
3. Model responds with tool_calls: [{ name, arguments }]
4. Your code executes the function
5. You send tool result back as a message
6. Model continues or returns final text
```

### Tool definition best practices

```json
{
  "name": "get_order_status",
  "description": "Get the current status of a customer order by order ID. Use when user asks about shipping, delivery, or order tracking.",
  "parameters": {
    "type": "object",
    "properties": {
      "order_id": {
        "type": "string",
        "description": "Order ID like ORD-12345"
      }
    },
    "required": ["order_id"]
  }
}
```

| Principle | Why |
|-----------|-----|
| **Clear description** | Model chooses tools based on description, not name |
| **When to use / not use** | Reduces wrong tool selection |
| **Typed parameters** | Enables validation before execution |
| **Examples in description** | "Order ID like ORD-12345" beats "the order identifier" |

### Tool design patterns

| Pattern | Description |
|---------|-------------|
| **Thin wrapper** | One API endpoint = one tool; simple but many tools |
| **Aggregated** | `search_products(filters)` vs. separate price/color/size tools |
| **Read vs. write split** | Read tools auto-approved; write tools need confirmation |
| **Idempotent** | Safe to retry on timeout |
| **Structured return** | JSON with `success`, `data`, `error` fields |

### Security essentials

- **Validate all arguments** before execution (SQL injection, path traversal)
- **Scope credentials** per tool — search tool shouldn't access admin APIs
- **Allowlist** which tools each agent role can use
- **Rate limit** expensive or external tools
- **Never expose secrets** in tool return values to the model or user logs

### Error handling contract

```json
{
  "success": false,
  "error": "ORDER_NOT_FOUND",
  "message": "No order with ID ORD-99999",
  "retryable": false
}
```

The model reads `message` and decides whether to ask the user, retry, or try another tool.

## Real-Life Example

A CRM assistant has 8 tools: `lookup_contact`, `create_task`, `send_email_draft`, `search_deals`, `get_calendar`, `log_call`, `search_kb`, `escalate_to_human`.

**User:** "Schedule a follow-up with Jane Doe about the Acme deal next Tuesday."

**Tool sequence:**
1. `lookup_contact(name="Jane Doe")` → `contact_id: 8821`
2. `search_deals(contact_id=8821, company="Acme")` → `deal_id: 4410, stage: negotiation`
3. `get_calendar(date="2025-07-15")` → free slots 10:00, 14:00
4. `create_task(contact_id=8821, deal_id=4410, type="follow_up", date="2025-07-15T10:00")` → **requires user confirmation**
5. User approves → task created

**Design choice:** `send_email_draft` returns draft text only; `send_email` is a separate confirmed action. Prevents accidental sends.

## Key Takeaways

- Tool descriptions are **prompt engineering** — invest as much effort as system prompts.
- **Validate inputs** server-side; never trust model-generated arguments.
- Return **structured, concise** observations; summarize large payloads before feeding back.
- Separate **read and write** tools; gate destructive actions behind human approval.
- **5–15 tools per agent** is a practical ceiling; more causes selection errors.
- Design tools to be **idempotent** where possible for safe retries.
- Log tool name, arguments, latency, and result for every call.

## Common Mistakes

1. **Vague tool names** — `process` tells the model nothing; `get_invoice_pdf` is clear.
2. **Missing parameter descriptions** — Model hallucinates argument formats.
3. **Returning raw API dumps** — 50 KB JSON blows context and confuses the model.
4. **No input validation** — `delete_user(user_id="'; DROP TABLE users;--")` 
5. **One giant `run_sql` tool** — Gives model arbitrary DB access; use scoped query tools.
6. **Silent failures** — Empty string on error; model assumes success.
7. **Tool sprawl** — 40 overlapping tools; consolidate or use tool routing layer.

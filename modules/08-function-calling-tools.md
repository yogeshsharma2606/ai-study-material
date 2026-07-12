# Module 8 — Function Calling & Tools

## TL;DR

Function calling (tool use) lets an LLM **decide when and how to invoke external code** instead of hallucinating facts. You declare **JSON schemas** for each tool; the model returns structured `FunctionCall` objects with arguments; your app executes the real API and feeds results back until the model produces a final answer. Production agents combine **parallel tool calls**, **grounding** (only trust tool output), and a **bounded loop** to handle multi-step tasks like travel planning without inventing weather or calendar data.

## Concept

A language model trained on text cannot natively check live weather, query a database, or charge a credit card. **Function calling** bridges that gap: you expose capabilities as named functions with typed parameters, and the model learns to emit machine-readable requests for those functions when the user's question requires fresh or private data.

The pattern has three roles:

| Role | Responsibility |
|------|----------------|
| **Tool schema** | JSON Schema describing name, description, parameters, required fields |
| **Model** | Chooses which tool(s) to call and fills in arguments from context |
| **Your runtime** | Executes the function, validates args, returns `FunctionResponse` |

This is not the model "running code" — it is **orchestration**. The model proposes actions; your code is the source of truth for side effects and external state.

Key vocabulary:

- **Tool / function declaration** — static schema registered with the API
- **Function call** — model output: `{name, args}` 
- **Function response** — your app's result passed back into the conversation
- **Agent loop** — repeat generate → execute tools → append responses until no more calls
- **Grounding** — final answers must cite tool results, not free-form invention

## How It Really Works (Internals)

### The agent loop

```mermaid
sequenceDiagram
    participant U as User
    participant A as Your App
    participant M as LLM
    participant T as Tools (APIs/DB)

    U->>A: "Weather in Paris + afternoon meetings July 15?"
    A->>M: messages + tool schemas
    M->>A: FunctionCall get_weather(city=Paris)
    M->>A: FunctionCall get_calendar(date=2026-07-15)
    Note over M,A: Parallel calls in one response
    A->>T: execute get_weather
    A->>T: execute get_calendar
    T-->>A: {temp_c: 18, condition: cloudy}
    T-->>A: {events: [{14:00 Client review}]}
    A->>M: FunctionResponse results appended to history
    M->>A: natural-language answer grounded in tool data
    A->>U: "Paris will be 18°C and cloudy. You have Client review at 14:00."
```

### Tool schema design

The model selects tools based on **name + description + parameter descriptions**. Vague schemas cause wrong tool choice or malformed args.

```json
{
  "name": "get_weather",
  "description": "Get current weather for a city. Use when user asks about temperature or conditions.",
  "parameters": {
    "type": "object",
    "properties": {
      "city": {
        "type": "string",
        "description": "City name, e.g. Paris, New York"
      }
    },
    "required": ["city"]
  }
}
```

Best practices:

- One tool = one clear responsibility (avoid mega-functions)
- Descriptions written for the **model**, not developers
- Use `enum` when choices are finite (cabin class, status filter)
- Mark `required` fields explicitly; validate server-side anyway

### Parallel vs sequential calls

Modern models can return **multiple function calls in a single turn** when requests are independent (weather + calendar). Dependent steps (search flights → book selected flight) require sequential rounds. Your loop should:

1. Collect all calls from one response
2. Execute independent calls concurrently (goroutines / `errgroup`)
3. Append all `FunctionResponse` parts before the next generate call

### Grounding and hallucination control

Without grounding, the model may ignore tool output and invent plausible numbers. Mitigations:

| Technique | Effect |
|-----------|--------|
| System prompt: "Only use tool results for factual claims" | Reduces but does not eliminate drift |
| Force tool use via `tool_config` / mode | Ensures retrieval before answer |
| Validate args (city exists, date format) | Prevents bad API calls |
| Log tool I/O | Audit trail for debugging |
| RAG + tools together | Docs in context, live data via tools |

## Why / When / Trade-offs

**Use function calling when:**

- Answers need **live or private data** (inventory, user profile, calendar)
- Actions must be taken (create ticket, send email, book room)
- You want **structured intermediate steps** instead of parsing free text

**Skip or defer when:**

- Static knowledge suffices (use RAG or long context)
- Latency budget is tight (each round = extra API call)
- Tool surface is huge without search/routing (100+ tools overwhelm selection)

**Trade-offs:**

| Approach | Pros | Cons |
|----------|------|------|
| Many small tools | Precise, testable | Schema maintenance, selection errors |
| Few large tools | Simpler registry | Bloated params, harder validation |
| Model picks tools freely | Flexible UX | Wrong tool / arg hallucination |
| Deterministic routing (code picks tool) | Reliable | Less adaptive to phrasing |
| Server-side only execution | Safe | Cannot do client-only actions without bridge |

**Security:** Never expose destructive tools without authZ, confirmation flows, and argument sanitization. Treat model-produced args as **untrusted input**.

## Real-Life Scenario

**Travel assistant** — A user asks: *"I'm traveling to Paris on 2026-07-15. What's the weather and do I have afternoon meetings?"*

A naive chatbot might invent "72°F and sunny" and "no meetings." A tool-enabled assistant:

1. Registers `get_weather` and `get_calendar` schemas
2. Model emits parallel calls: `get_weather(city="Paris")`, `get_calendar(date="2026-07-15")`
3. App hits weather API and calendar service (or mocks in the lab)
4. Returns structured JSON to the model
5. Model synthesizes: *"Paris will be 18°C and cloudy. You have Client review at 14:00."*

Extensions for production:

- Add `search_flights` with human-in-the-loop before `book_flight`
- Cache weather responses (5-minute TTL) to cut API cost
- Rate-limit per user; timeout tools at 3s with graceful fallback message
- Store tool traces in observability for support escalations

## Gotchas

- **Unbounded agent loops** — Model keeps calling tools forever. Cap rounds (e.g. 5) and fail gracefully.
- **Wrong argument types** — `fc.Args["city"]` may not be a string. Always type-assert and validate.
- **Ignoring parallel calls** — Processing only the first `FunctionCall` drops half the user's question.
- **Oversized tool responses** — Dumping 10MB JSON into context blows the window. Summarize or paginate.
- **Description drift** — Renaming a tool without updating descriptions confuses the model until you redeploy schemas.
- **Side effects without idempotency** — Retrying a failed generate may re-execute `charge_card`. Use idempotency keys.
- **Trusting model for auth** — Never pass API keys or user tokens based on model-suggested scopes.
- **Missing error responses** — Return `{error: "city not found"}` as function response so the model can apologize accurately.

## Interview Q&A

**Q: What is function calling and how does it differ from fine-tuning?**
A: Function calling is runtime orchestration — the model outputs structured call requests against schemas you provide, and your code executes them. Fine-tuning changes model weights. Tools give live data and actions without retraining; fine-tuning embeds patterns but cannot fetch today's weather.

**Q: How do you handle parallel tool calls?**
A: Parse all function calls from one model response, execute independent calls concurrently, collect results, append every `FunctionResponse` to the message history, then call generate again. Dependent steps stay sequential across loop iterations.

**Q: How do you prevent the model from hallucinating after tools return data?**
A: Combine grounding instructions, validate that answers reference tool output, use evaluation sets that check factual alignment, and in high-stakes flows require citations or structured output tied to tool fields.

**Q: What goes wrong with 50+ tools?**
A: Tool selection accuracy drops. Mitigate with routing layers (embed tool descriptions, retrieve top-k tools per query), grouping by domain, or a planner model that narrows the set first.

**Q: How do you test tool-calling agents?**
A: Mock tool implementations, golden datasets of (user message → expected tool name + args), integration tests for the loop, and chaos tests (tool timeout, 500, malformed args).

## Try It

**Lab:** [06-function-calling](../labs/06-function-calling/README.md)

```bash
go run ./labs/06-function-calling
```

The lab wires mock weather and calendar tools through Gemini's `FunctionDeclaration` API and runs a bounded agent loop.

```go
weatherTool := &genai.FunctionDeclaration{
    Name:        "get_weather",
    Description: "Get current weather for a city",
    Parameters: &genai.Schema{
        Type: genai.TypeObject,
        Properties: map[string]*genai.Schema{
            "city": {Type: genai.TypeString, Description: "City name e.g. Paris"},
        },
        Required: []string{"city"},
    },
}

cfg := &genai.GenerateContentConfig{
    Tools: []*genai.Tool{{FunctionDeclarations: []*genai.FunctionDeclaration{weatherTool, calendarTool}}},
}

for round := 0; round < 5; round++ {
    resp, _ := client.Generate(ctx, contents, cfg)
    if len(resp.FunctionCalls()) == 0 {
        fmt.Println(resp.Text()) // grounded final answer
        return
    }
    for _, fc := range resp.FunctionCalls() {
        result := executeTool(fc) // your code, not the model
        contents = append(contents, functionResponse(fc.Name, result))
    }
}
```

**Exercise ideas:**

- Add `search_flights(origin, dest, date)` and require two-round sequential flow
- Reject invalid dates in `get_calendar` and return structured errors
- Run weather + calendar handlers in parallel with `sync.WaitGroup`

## Further Reading

- [Google Gemini function calling guide](https://ai.google.dev/gemini-api/docs/function-calling)
- [OpenAI tool / function calling](https://platform.openai.com/docs/guides/function-calling)
- [Anthropic tool use](https://docs.anthropic.com/en/docs/build-with-claude/tool-use)
- [JSON Schema specification](https://json-schema.org/)
- [ReAct pattern (reasoning + acting)](https://arxiv.org/abs/2210.03629)
- [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) — emerging standard for tool servers

# Module 10 — Structured Output

## TL;DR

**Structured output** forces the model to return **machine-parseable data** (usually JSON) matching a **JSON Schema** instead of free-form prose. Use it for extraction, classification, API integration, and downstream pipelines where regex on natural language fails. The flow: define schema → set response format / `response_schema` → parse and validate → handle retries on malformed output. Production systems treat LLM JSON as **untrusted** until validated with `json.Unmarshal` and a schema validator.

## Concept

LLMs naturally emit human language. That is fine for chat; it is painful for:

- Posting to a billing API
- Populating a database row
- Driving a UI form
- Comparing fields in tests

**Structured output** constrains generation so the model emits valid JSON (or XML, YAML) with predictable keys and types.

Two complementary mechanisms:

| Mechanism | What it does |
|-----------|----------------|
| **Prompting** | "Return only JSON matching this schema…" |
| **API-enforced schema** | Provider constrains decoding (Gemini `ResponseSchema`, OpenAI `response_format`) |

API enforcement dramatically reduces parse failures; prompting alone is brittle under edge cases.

Common patterns:

- **Extraction** — unstructured document → `{vendor, line_items, total}`
- **Classification** — email → `{category, priority, sentiment}`
- **Generation** — natural language spec → `{api_endpoints: [...]}`
- **Tool args** — overlap with function calling; structured output is the *response* shape, tools are *actions*

### JSON Schema essentials for LLMs

```json
{
  "type": "object",
  "properties": {
    "invoice_number": { "type": "string" },
    "vendor_name": { "type": "string" },
    "line_items": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "description": { "type": "string" },
          "quantity": { "type": "integer" },
          "unit_price": { "type": "number" }
        },
        "required": ["description", "quantity", "unit_price"]
      }
    },
    "total_amount": { "type": "number" }
  },
  "required": ["invoice_number", "vendor_name", "line_items", "total_amount"]
}
```

Keep schemas **flat where possible**; deep nesting increases omission errors. Use `description` on fields — models use them during generation.

## How It Really Works (Internals)

### Extraction pipeline

```mermaid
flowchart LR
    raw["Raw document (PDF text, email)"] --> prep["Preprocess: OCR, strip noise"]
    prep --> prompt["Prompt + JSON Schema"]
    prompt --> llm["LLM constrained decode"]
    llm --> rawjson["JSON string"]
    rawjson --> parse["json.Unmarshal"]
    parse --> valid{"Schema valid?"}
    valid -->|Yes| app["Downstream API / DB"]
    valid -->|No| retry["Retry with error feedback or repair prompt"]
    retry --> llm
```

### Constrained decoding (conceptual)

When the API supports schema mode, the tokenizer/logits are restricted so only tokens that keep partial JSON valid are allowed. Effectively:

- Invalid `{total: "fifty"}` when `number` required → blocked or retried internally
- Reduces "almost JSON" with trailing commas or markdown fences

Without native support, you post-process: strip ` ```json ` fences, run `jsonrepair`, retry with "your output failed validation: …".

### Parsing and validation layers

1. **Syntactic** — valid JSON (`json.Unmarshal`)
2. **Schema** — types, required fields, enums (`gojsonschema`, custom checks)
3. **Semantic** — business rules (line items sum ≈ total, dates plausible)
4. **Cross-source** — compare extracted total to OCR regex anchor

Never skip layer 3 because schema-valid JSON can still be **wrong**.

### Handling partial or ambiguous source documents

| Situation | Strategy |
|-----------|----------|
| Missing field in source | Schema allows `null` + `confidence` field |
| Ambiguous handwriting | Multiple hypotheses in array, human review if low confidence |
| Multi-page invoice | Chunk per page, merge with dedup rules |
| Non-English | Specify locale in prompt; validate number formats |

## Why / When / Trade-offs

**Use structured output when:**

- Downstream code expects typed fields
- You measure quality with field-level precision/recall
- Integration with SQL, protobuf, or OpenAPI models
- Batch processing thousands of documents

**Stick to free text when:**

- Creative writing, empathy-heavy support replies
- Explanation matters more than fields
- Schema would be huge and rarely filled completely

**Trade-offs:**

| Choice | Benefit | Cost |
|--------|---------|------|
| Strict schema | Reliable parsing | Model may omit optional nuance |
| Loose schema + post-validate | Flexible | More repair loops |
| `additionalProperties: false` | No surprise keys | Fails when model has extra info |
| Include `reasoning` field | Debuggable | Tokens + possible training of chain-of-thought leakage |
| Single-shot extraction | Simple | Long docs may need chunking |

**vs Function calling:** Tools **do** things; structured output **describes** things. An invoice pipeline uses structured output; a "file ticket" button uses tools.

## Real-Life Scenario

**Invoice to JSON** — Accounts payable receives PDF invoices. Manual entry costs $5/invoice and introduces typos.

Pipeline:

1. OCR extracts plain text (or vendor sends EDI)
2. Prompt: extract fields per `InvoiceSchema`
3. Gemini returns:

```json
{
  "invoice_number": "INV-2026-0042",
  "vendor_name": "Acme Supplies Ltd",
  "line_items": [
    {"description": "Widget A", "quantity": 10, "unit_price": 12.50}
  ],
  "total_amount": 125.00
}
```

4. Validator checks: `sum(quantity * unit_price) ≈ total_amount`
5. Low-confidence rows route to human review queue
6. Approved JSON posts to ERP API

Failure modes caught in prod:

- Model swapped `tax` into `total` → semantic validator flags mismatch
- Duplicate line items from two-page PDF → dedup by description+amount
- European decimal commas → normalize in preprocess

SLA: 95% straight-through processing, 5% human review, zero unvalidated JSON to ERP.

## Gotchas

- **Markdown wrappers** — Model returns ` ```json\n{...}\n``` `. Strip fences before parse.
- **Silent string numbers** — `"quantity": "10"` fails strict typing. Coerce or reject explicitly.
- **Hallucinated fields** — Invoice never had `po_number` but schema required it; model invents one. Use optional fields + `null`, or mark `source_text_span`.
- **Over-large schemas** — 80 fields → omissions. Split into stages (header extract → line items extract).
- **No retry budget** — Single parse failure should not drop the document; retry with temperature 0 and error context.
- **Conflicting instructions** — "Be concise" + 50-field schema → pick one priority.
- **Unicode and dates** — `01/02/2026` ambiguity. Request ISO 8601 in schema descriptions.
- **Logging PII** — Structured JSON logs full invoices. Redact account numbers in observability.

## Interview Q&A

**Q: How is structured output different from function calling?**
A: Structured output shapes the model's *reply content* as JSON. Function calling shapes *requests for your code to execute*. You often use both: tools fetch data, structured output formats the final record.

**Q: What if the model returns invalid JSON?**
A: Retry with schema enforcement if available; otherwise repair pass (strip fences, `jsonrepair`), feed validation errors back in a second prompt, and fall back to human review after N attempts.

**Q: How do you evaluate extraction quality?**
A: Golden dataset with labeled JSON; field-level precision/recall; fuzzy match on strings; strict match on numbers and IDs; track regression per schema version.

**Q: Should `additionalProperties` be false?**
A: In strict integration pipelines, yes — fail fast on unexpected keys. In exploratory extraction, allow optional fields or a catch-all `notes` string.

**Q: How do you extract from documents longer than the context window?**
A: Chunk with overlap, extract per chunk, merge with rules; or two-pass (find sections, then extract per section). Validate merged result globally.

## Try It

**Lab:** [08-structured-output](../labs/08-structured-output/README.md)

```bash
go run ./labs/08-structured-output
```

```go
invoiceSchema := &genai.Schema{
    Type: genai.TypeObject,
    Properties: map[string]*genai.Schema{
        "invoice_number": {Type: genai.TypeString},
        "vendor_name":    {Type: genai.TypeString},
        "line_items": {
            Type: genai.TypeArray,
            Items: &genai.Schema{
                Type: genai.TypeObject,
                Properties: map[string]*genai.Schema{
                    "description": {Type: genai.TypeString},
                    "quantity":      {Type: genai.TypeInteger},
                    "unit_price":    {Type: genai.TypeNumber},
                },
                Required: []string{"description", "quantity", "unit_price"},
            },
        },
        "total_amount": {Type: genai.TypeNumber},
    },
    Required: []string{"invoice_number", "vendor_name", "line_items", "total_amount"},
}

cfg := &genai.GenerateContentConfig{
    ResponseMIMEType: "application/json",
    ResponseSchema:   invoiceSchema,
}

rawText := `Invoice INV-2026-0042 from Acme Supplies Ltd. 10x Widget A @ $12.50. Total $125.00`
resp, _ := client.Generate(ctx, []*genai.Content{
    genai.NewContentFromText("Extract invoice fields:\n"+rawText, genai.RoleUser),
}, cfg)

var invoice Invoice
if err := json.Unmarshal([]byte(resp.Text()), &invoice); err != nil {
    log.Fatal("parse:", err)
}
if !validateTotals(invoice) {
    log.Fatal("semantic validation failed")
}
```

**Exercise ideas:**

- Add `confidence` per field and route below 0.8 to review
- Implement retry loop that includes `json.Unmarshal` error in the follow-up prompt
- Compare extraction accuracy with vs without `ResponseSchema`

## Further Reading

- [Gemini structured output](https://ai.google.dev/gemini-api/docs/json-mode)
- [OpenAI structured outputs](https://platform.openai.com/docs/guides/structured-outputs)
- [JSON Schema](https://json-schema.org/learn/getting-started-step-by-step)
- [Instructor (Python) — schema-first LLM library](https://python.useinstructor.com/)
- [Pydantic validation patterns](https://docs.pydantic.dev/latest/)
- [Document AI / OCR preprocessing best practices](https://cloud.google.com/document-ai/docs)


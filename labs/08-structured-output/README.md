# Lab 08 — Structured JSON Output

Extract invoice fields into validated JSON using `ResponseSchema`.

## Objectives

- Define a JSON schema with `genai.Schema`
- Set `ResponseMIMEType: application/json`
- Parse and print structured output

## Steps

```bash
go run ./labs/08-structured-output
```

## Expected Output

Pretty-printed JSON with invoice_number, vendor, totals, and line_items.

## Related Module

[Module 10 — Structured Output](../../modules/10-structured-output.md)

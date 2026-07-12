# Lab 00 — Setup & Hello Gemini

Verify Go, your API key, and the shared Gemini client.

## Objectives

- Install Go 1.22+
- Obtain a Gemini API key
- Run your first `GenerateContent` call from Go

## Prerequisites

- Go 1.22+ (`go version`)
- API key from [Google AI Studio](https://aistudio.google.com/apikey)

## Steps

### 1. Clone and install dependencies

```bash
cd ai-study-material
go mod download
```

### 2. Configure API key

```bash
cp .env.example .env
# Edit .env and set GEMINI_API_KEY
```

### 3. Run hello world

```bash
go run ./labs/00-setup
```

## Expected Output

A one-sentence greeting from Gemini confirming the API connection works.

## Cleanup

None — no external services started.

## Related Module

[Module 3 — Gemini API Fundamentals](../../modules/03-gemini-api-fundamentals.md)

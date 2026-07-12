# Authentication

## What is it?

Gemini API access requires proving identity to Google. The two primary paths for application developers:

**API key** — Simplest for prototypes and server-side apps. Create in [Google AI Studio](https://aistudio.google.com/) or Google Cloud console. Pass via header or query parameter depending on SDK.

**Application Default Credentials (ADC)** — Preferred on Google Cloud (GCE, Cloud Run, GKE): workloads use service accounts without embedding keys in code. Vertex AI Gemini uses GCP IAM.

Security principles:

- **Never commit keys** to git; use environment variables or secret managers (Secret Manager, Vault)
- **Restrict keys** by IP, referrer (client-side caution), and API scope where possible
- **Rotate** on leak or schedule
- **Server-side proxy** — Browser clients should not hold production keys; route through your backend

```python
import os
from google import genai

client = genai.Client(api_key=os.environ["GEMINI_API_KEY"])
```

For Vertex:

```python
client = genai.Client(vertexai=True, project="my-project", location="us-central1")
```

## Real-Life Example

A mobile app team initially embeds the API key in the app binary. Within a week, scrapers extract it and run up a $12k bill. Remediation:

1. Revoke compromised key immediately
2. Deploy Cloud Run proxy that validates user JWT before calling Gemini
3. Store new key in Secret Manager; inject at runtime
4. Enable billing alerts and per-user rate limits

## Key Takeaways

- API keys for dev/small server apps; ADC/service accounts for GCP production
- Keys in client apps are public; always backend-gate production traffic
- Separate keys per environment (dev/staging/prod) for blast-radius control

## Common Mistakes

- **Committing `.env` to GitHub** — Use `.gitignore` and secret scanning
- **Sharing one key across all microservices** — Rotation becomes painful; use per-service keys
- **No quota alerts** — Financial surprise when keys leak or loops run wild
- **Using personal Gmail keys for enterprise prod** — Align with org IAM and compliance

# Citations & Grounding

## What is it?

**Grounding** means tying LLM outputs to retrieved source material so answers reflect your data, not model hallucinations. **Citations** make that grounding visible to users — showing which document, page, or passage supported each claim.

A RAG system without grounding is just an expensive chatbot that happens to read documents. Grounding and citations turn it into a trustworthy knowledge tool.

### Levels of grounding

| Level | Description | User trust |
|-------|-------------|------------|
| **Ungrounded** | LLM answers from parametric memory | Low |
| **Context-injected** | Retrieved chunks in prompt, no citation | Medium |
| **Cited** | Answer references specific sources | High |
| **Attribution-enforced** | Answer rejected if unsupported by sources | Highest |

### How grounding works in practice

1. **Retrieve** relevant chunks with metadata (`source`, `page`, `chunk_id`)
2. **Instruct** the LLM: "Answer only from the provided context. Cite sources as [1], [2]."
3. **Validate** (optional): post-hoc check that claims appear in cited chunks
4. **Display** citations as links, footnotes, or inline references

### Citation formats

```
Inline:  "Refunds are processed within 14 days [1]."
Footnote: "...within 14 days¹" → ¹ Return Policy, Section 3.2
Structured: { "answer": "...", "citations": [{ "id": 1, "source": "policy.pdf", "page": 12 }] }
```

### Reducing hallucination

| Technique | How |
|-----------|-----|
| **Strict system prompt** | "If not in context, say 'I don't know'" |
| **Low temperature** | 0–0.3 for factual Q&A |
| **Citation-required mode** | Model must attach source per sentence |
| **Faithfulness scoring** | NLI model checks answer ⊆ context |
| **Abstention** | Return "no answer" when retrieval scores are low |

### Grounding vs. fine-tuning

RAG grounding is **dynamic** — update documents, answers update. Fine-tuning bakes knowledge into weights — static, expensive to update, still hallucinates. Use both when you need style/format consistency *and* fresh facts.

## Real-Life Example

A hospital intranet assistant answers clinical protocol questions. Regulatory requirement: every answer must trace to an approved document version.

**Architecture:**
- Each chunk tagged: `doc_id`, `version`, `approval_date`, `section`
- Prompt: "Cite using [doc_id:section]. Do not answer if context is insufficient."
- Post-generation: script verifies each `[doc_id:section]` exists in retrieved set
- UI: clickable links to source PDF with highlighted section

**Incident:** Model cited "Protocol 4.2" for pediatric dosing, but retrieved chunk was adult protocol — same drug, different section. Post-validation caught the mismatch (cited section not in retrieved chunks). System responded: "I found related information but cannot confirm pediatric dosing. Consult Protocol 4.2-P directly."

**Metric tracked:** Faithfulness rate (claims supported by cited chunk) — target 98%, achieved 96.5% after prompt tuning.

## Key Takeaways

- Grounding is the **point of RAG** — retrieval without citation is incomplete.
- Store rich metadata on every chunk so citations are meaningful, not just "chunk_47."
- Instruct models to **abstain** when context is insufficient; forced answers hallucinate.
- **Post-validation** (citation exists, claim ⊆ chunk) catches model sloppiness.
- Separate **user-facing citations** (clean links) from **debug citations** (chunk_id, score).
- Track faithfulness and citation accuracy as core product metrics.
- Low temperature and citation-required prompts materially reduce fabrication.

## Common Mistakes

1. **No citation in UI** — Users cannot verify; trust erodes after first hallucination.
2. **Citing retrieval set but not specific chunk** — "Source: handbook.pdf" for a 400-page doc is useless.
3. **Not handling stale documents** — Citing v1.0 when v2.0 exists is a compliance risk; version metadata is mandatory.
4. **Trusting citations blindly** — Models cite plausible-sounding sources that don't support the claim; validate.
5. **Weak abstention** — "I don't know" is a feature, not a failure.
6. **Mixing grounded and ungrounded modes** — User can't tell when the bot is guessing vs. citing.
7. **Ignoring citation in eval** — Measuring answer fluency but not faithfulness misses the main failure mode.

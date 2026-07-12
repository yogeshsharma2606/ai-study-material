# Attention

## What is it?

**Attention** is the mechanism that lets each token in a sequence weigh the importance of every other token when building its representation. In transformers, **self-attention** computes, for each position, a blend of all prior (and sometimes bidirectional during training) positions.

Simplified intuition:

1. Each token gets Query (Q), Key (K), and Value (V) vectors from learned projections
2. Attention scores measure compatibility between queries and keys (often scaled dot-product)
3. Scores softmax-normalize into weights; values are weighted and summed
4. **Multi-head attention** runs several attention patterns in parallel—one head might track syntax, another coreference ("Alice … she")

For LLMs, attention is why "the cat sat on the mat because **it** was tired" can resolve **it** → cat when context is local—but also why very long contexts get expensive: naive attention scales **O(n²)** with sequence length, motivating sparse attention, sliding windows, and long-context optimizations in modern architectures.

You do not configure attention directly in API calls. You **feel** it in behavior: models connect instructions at the start of a prompt to outputs at the end; they lose focus when critical facts are buried in the middle of huge contexts ("lost in the middle" phenomenon).

## Real-Life Example

A support bot prompt structure:

```
System: Always cite ticket ID from the user message.
User: Ticket #8842 — billing issue, charged twice on March 3.
```

Attention links `System` instruction to generation of `8842` in the reply. If you move the ticket ID to an attached 50-page log **without** repeating it near the question, the model may miss it—not because it "forgot," but because salience and position in long contexts degrade retrieval of specific facts.

Mitigation: repeat critical fields, use structured sections, or RAG that surfaces the ticket header explicitly in the prompt tail.

## Key Takeaways

- Attention = dynamic, content-based linking between tokens
- Multi-head layers capture different relational patterns
- Long context is not uniform; beginnings and ends often dominate middle content
- Architectural advances (FlashAttention, ring attention) make long windows feasible, not free

## Common Mistakes

- **Dumping huge documents without structure** — Models struggle to find needles in haystacks
- **Assuming bidirectional reading at generation time** — Decoder-only LLMs generate left-to-right; they cannot "look ahead" at ungenerated tokens
- **Ignoring positional encodings effects** — Very long prompts may behave differently than short ones even within the same window
- **Confusing attention with memory** — Context is ephemeral per request unless you use external memory stores

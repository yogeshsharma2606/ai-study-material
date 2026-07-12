# Neural Networks Intuition

## What is it?

A neural network is a stack of **layers** that transform input data into output predictions. Each layer applies learned **weights** to inputs, adds **biases**, and passes results through a **non-linear activation** so the network can represent complex patterns—not just straight lines.

Intuition for one forward pass:

1. **Input layer** — Raw features (pixels, token embeddings)
2. **Hidden layers** — Combine and recombine signals; deeper layers often capture more abstract concepts
3. **Output layer** — Produces logits (scores) for classes or next-token distributions

**Training** uses backpropagation: compare output to desired target, compute error, adjust weights slightly in the direction that reduces error. Repeat for millions of examples and steps.

Transformers (the architecture behind most LLMs) replace sequential recurrence with **attention**: each token can directly attend to every other token in context, enabling long-range dependencies and parallel training on GPUs.

You do not need to implement backprop to use Gemini—but knowing that outputs are **weighted sums + nonlinearities + softmax over vocabulary** explains why models are smooth, probabilistic, and sensitive to input phrasing.

## Real-Life Example

Handwritten digit recognition (classic MNIST):

- Input: 28×28 grayscale image flattened to 784 numbers
- Hidden layers: detect edges → strokes → digit parts
- Output: 10 logits for digits 0–9; softmax converts to probabilities

Misclassifying a sloppy "4" as "9" happens because activations for those classes overlap—similar to an LLM assigning probability mass to multiple plausible next words. Temperature and sampling (Chapter 02) generalize this idea from digits to language.

## Key Takeaways

- Networks learn hierarchical features; depth and width increase capacity—and overfitting risk
- Activations and softmax turn scores into probability distributions
- Attention lets LLMs relate distant tokens in one step
- Inference is one forward pass; training is many forward + backward passes

## Common Mistakes

- **Thinking neurons mirror biological neurons** — The analogy is loose; focus on math and engineering
- **Assuming more layers always help** — Data and task matter; small tabular data often prefers simpler models
- **Ignoring overfitting** — Perfect training accuracy with poor validation means memorization, not learning
- **Expecting linear behavior** — Small input changes can flip argmax predictions near decision boundaries

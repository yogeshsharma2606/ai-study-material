package main

import (
	"fmt"
	"os"

	"github.com/practice/ai-study-material/internal/chunk"
)

const modelContextLimit = 1_000_000 // gemini-2.0-flash input budget (approx)

func main() {
	sample, err := os.ReadFile("labs/04-chunking/sample-policy.txt")
	if err != nil {
		sample, err = os.ReadFile("sample-policy.txt")
	}
	if err != nil {
		sample = []byte(embeddedPolicy)
	}
	text := string(sample)

	fmt.Println("=== Context window budget calculator ===\n")
	totalTokens := chunk.EstimateTokens(text)
	fmt.Printf("Document: %d chars, ~%d tokens\n", len(text), totalTokens)
	fmt.Printf("Model budget (gemini-2.0-flash): ~%d tokens\n\n", modelContextLimit)

	reserve := 2000 // system + output reserve
	budget := modelContextLimit - reserve
	fmt.Printf("Usable budget after %d token reserve: ~%d tokens\n\n", reserve, budget)

	if totalTokens > budget {
		fmt.Printf("Document EXCEEDS budget — chunking required (%d chunks needed at ~%d tokens each)\n\n",
			(totalTokens/budget)+1, budget/2)
	} else {
		fmt.Println("Document fits in a single context window.\n")
	}

	fmt.Println("=== Chunking strategies ===\n")

	sizeChunks := chunk.BySize(text, 400, 50)
	fmt.Printf("BySize (400 chars, 50 overlap): %d chunks\n", len(sizeChunks))
	for i, c := range sizeChunks[:min(3, len(sizeChunks))] {
		fmt.Printf("  Chunk %d: ~%d tokens — %q...\n", i+1, chunk.EstimateTokens(c), truncate(c, 60))
	}

	paraChunks := chunk.ByParagraph(text, 600)
	fmt.Printf("\nByParagraph (max 600 chars): %d chunks\n", len(paraChunks))
	for i, c := range paraChunks[:min(3, len(paraChunks))] {
		fmt.Printf("  Chunk %d: ~%d tokens — %q...\n", i+1, chunk.EstimateTokens(c), truncate(c, 60))
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func logFatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}

const embeddedPolicy = `ACME Corp Remote Work Policy (Excerpt)

Section 1 — Eligibility: All full-time employees who have completed 90 days may request remote work up to three days per week.

Section 2 — Equipment: Company provides laptop, monitor, and headset.

Section 3 — Security: Multi-factor authentication (MFA) is mandatory for all cloud applications.

Section 4 — Data Handling: Confidential customer data must not be stored on local drives.

Section 5 — Expenses: Internet stipend of $50/month for fully remote employees.`

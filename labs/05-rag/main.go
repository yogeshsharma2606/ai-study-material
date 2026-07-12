package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/practice/ai-study-material/internal/chunk"
	"github.com/practice/ai-study-material/internal/gemini"
	"github.com/practice/ai-study-material/internal/vector"
	"google.golang.org/genai"
)

const handbook = `ACME Employee Handbook — Benefits

Health Insurance: Full-time employees are eligible on day 1. ACME pays 80% of premium for employee-only coverage.

Paid Time Off: New hires receive 15 PTO days per year, accruing monthly. Unused PTO rolls over up to 5 days.

Parental Leave: 12 weeks paid leave for primary caregivers; 4 weeks for secondary caregivers.

401(k): Company matches 100% of contributions up to 4% of salary. Vesting is immediate.

Remote Work: Up to 3 days per week remote after 90 days. See Remote Work Policy for security requirements.

MFA Requirement: All employees must enroll multi-factor authentication within 14 days of hire.

Expense Reimbursement: Submit receipts within 30 days via the expense portal.`

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	question := "How many weeks of paid parental leave do primary caregivers get?"
	lowTemp := &genai.GenerateContentConfig{Temperature: genai.Ptr(float32(0.1))}

	fmt.Println("=== WITHOUT RAG (hallucination risk) ===\n")
	unguarded, err := client.GenerateText(ctx, question+" Answer briefly.", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(unguarded)

	fmt.Println("\n=== WITH RAG (grounded + citations) ===\n")
	store := vector.NewStore()
	chunks := chunk.ByParagraph(handbook, 400)
	docs := make([]vector.Document, len(chunks))
	for i, c := range chunks {
		docs[i] = vector.Document{
			ID:       fmt.Sprintf("chunk-%d", i),
			Text:     c,
			Metadata: map[string]string{"source": "handbook"},
		}
	}
	if err := store.UpsertWithEmbed(ctx, client, docs); err != nil {
		log.Fatal(err)
	}

	hits, err := store.SearchText(ctx, client, question, 2, nil)
	if err != nil {
		log.Fatal(err)
	}

	var contextParts []string
	for _, h := range hits {
		contextParts = append(contextParts, fmt.Sprintf("[%s score=%.3f] %s", h.Document.ID, h.Score, h.Document.Text))
	}

	ragPrompt := fmt.Sprintf(`Use ONLY the context below. If the answer is not in the context, say "I don't know."
Cite the chunk ID in brackets like [chunk-0].

Context:
%s

Question: %s`, strings.Join(contextParts, "\n\n"), question)

	grounded, err := client.GenerateText(ctx, ragPrompt, lowTemp)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(grounded)
}

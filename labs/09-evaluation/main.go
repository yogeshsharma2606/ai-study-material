package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/practice/ai-study-material/internal/gemini"
	"google.golang.org/genai"
)

type testCase struct {
	Question       string
	ExpectedAnswer string
	Context        string // empty = ungrounded test
}

var goldenSet = []testCase{
	{
		Question:       "How many weeks of parental leave do primary caregivers get?",
		ExpectedAnswer: "12",
		Context:        "Parental Leave: 12 weeks paid leave for primary caregivers; 4 weeks for secondary caregivers.",
	},
	{
		Question:       "What is the 401(k) company match percentage?",
		ExpectedAnswer: "4%",
		Context:        "401(k): Company matches 100% of contributions up to 4% of salary.",
	},
	{
		Question:       "How many PTO days do new hires get?",
		ExpectedAnswer: "15",
		Context:        "Paid Time Off: New hires receive 15 PTO days per year.",
	},
}

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Golden-set evaluation (grounded vs ungrounded) ===\n")
	passed, failed := 0, 0

	for i, tc := range goldenSet {
		fmt.Printf("--- Test %d: %s ---\n", i+1, tc.Question)

		// Ungrounded — hallucination risk
		unguarded, _ := client.GenerateText(ctx, tc.Question+" Answer in one short phrase.", nil)
		unguardedScore := containsExpected(unguarded, tc.ExpectedAnswer)

		// Grounded with context
		groundedPrompt := fmt.Sprintf(`Answer ONLY from this context. If unknown, say "unknown".
Context: %s
Question: %s
Answer briefly.`, tc.Context, tc.Question)
		grounded, _ := client.GenerateText(ctx, groundedPrompt, &genai.GenerateContentConfig{
			Temperature: genai.Ptr(float32(0.0)),
		})
		groundedScore := containsExpected(grounded, tc.ExpectedAnswer)

		fmt.Printf("  Ungrounded: %q → %s\n", truncate(unguarded, 80), passFail(unguardedScore))
		fmt.Printf("  Grounded:   %q → %s\n", truncate(grounded, 80), passFail(groundedScore))

		if groundedScore {
			passed++
		} else {
			failed++
		}
		fmt.Println()
	}

	fmt.Printf("=== Summary: %d/%d grounded answers passed ===\n", passed, len(goldenSet))
	if failed > 0 {
		fmt.Printf("%d failed — review prompts, temperature, or context quality.\n", failed)
	}
}

func containsExpected(answer, expected string) bool {
	return strings.Contains(strings.ToLower(answer), strings.ToLower(expected))
}

func passFail(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL (possible hallucination)"
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

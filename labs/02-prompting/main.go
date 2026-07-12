package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/practice/ai-study-material/internal/gemini"
)

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	question := `A store sells notebooks for $3 each and pens for $2 each.
Maria bought 4 notebooks and some pens. She spent $22 total.
How many pens did she buy?`

	directPrompt := question + "\nAnswer with just the number."
	cotPrompt := question + "\nThink step by step, show your reasoning, then give the final answer on the last line starting with 'Answer:'"

	fmt.Println("=== Direct prompt ===")
	direct, err := client.GenerateText(ctx, directPrompt, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(direct)

	fmt.Println("\n=== Chain-of-Thought prompt ===")
	cot, err := client.GenerateText(ctx, cotPrompt, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cot)

	fmt.Println("\n=== Parsed answers ===")
	fmt.Printf("Direct: %s\n", extractAnswer(direct))
	fmt.Printf("CoT:    %s\n", extractAnswer(cot))
}

func extractAnswer(text string) string {
	text = strings.TrimSpace(text)
	if idx := strings.LastIndex(strings.ToLower(text), "answer:"); idx >= 0 {
		return strings.TrimSpace(text[idx+7:])
	}
	lines := strings.Split(text, "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

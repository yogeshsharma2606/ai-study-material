package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/practice/ai-study-material/internal/chunk"
	"github.com/practice/ai-study-material/internal/gemini"
	"google.golang.org/genai"
)

const maxContextTokens = 8000
const summarizeThreshold = 6000

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	system := "You are ACME Corp support. Be concise. Remember prior messages in this session."
	history := []*genai.Content{
		genai.NewContentFromText(system, genai.RoleUser),
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("ACME Support Chat (type 'quit' to exit)")
	fmt.Println("Try: 'My order #4521 is late' then 'What's the refund policy?'")

	for {
		fmt.Print("\nYou: ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" || strings.EqualFold(line, "quit") {
			break
		}

		history = append(history, genai.NewContentFromText(line, genai.RoleUser))
		history = compressIfNeeded(ctx, client, history)

		resp, err := client.Generate(ctx, history, &genai.GenerateContentConfig{
			Temperature: genai.Ptr(float32(0.5)),
		})
		if err != nil {
			log.Fatal(err)
		}
		answer := resp.Text()
		fmt.Printf("Bot: %s\n", answer)
		history = append(history, genai.NewContentFromText(answer, genai.RoleModel))
	}
}

func compressIfNeeded(ctx context.Context, client *gemini.Client, history []*genai.Content) []*genai.Content {
	tokens := estimateHistoryTokens(history)
	if tokens < summarizeThreshold {
		return history
	}
	fmt.Printf("[compressing history: ~%d tokens → summarizing older turns]\n", tokens)

	// Keep system + last 2 turns, summarize the middle
	if len(history) <= 4 {
		return history
	}
	middle := history[1 : len(history)-2]
	var parts []string
	for _, c := range middle {
		for _, p := range c.Parts {
			if p.Text != "" {
				parts = append(parts, p.Text)
			}
		}
	}
	summaryPrompt := "Summarize this support conversation in 3 bullet points:\n" + strings.Join(parts, "\n")
	summary, err := client.GenerateText(ctx, summaryPrompt, nil)
	if err != nil {
		return history
	}

	compressed := []*genai.Content{history[0]}
	compressed = append(compressed, genai.NewContentFromText("[Earlier conversation summary]\n"+summary, genai.RoleUser))
	compressed = append(compressed, history[len(history)-2:]...)
	fmt.Printf("[compressed to ~%d tokens]\n", estimateHistoryTokens(compressed))
	return compressed
}

func estimateHistoryTokens(history []*genai.Content) int {
	var total int
	for _, c := range history {
		for _, p := range c.Parts {
			total += chunk.EstimateTokens(p.Text)
		}
	}
	if total > maxContextTokens {
		fmt.Printf("[warning: history ~%d tokens exceeds budget %d]\n", total, maxContextTokens)
	}
	return total
}

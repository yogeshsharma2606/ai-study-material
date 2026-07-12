package main

import (
	"context"
	"fmt"
	"log"

	"github.com/practice/ai-study-material/internal/gemini"
	"google.golang.org/genai"
)

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	prompt := "Write a 2-sentence product tagline for a reusable water bottle aimed at hikers. Be punchy."

	configs := []struct {
		name string
		cfg  *genai.GenerateContentConfig
	}{
		{"temperature=0.0 (deterministic)", &genai.GenerateContentConfig{Temperature: genai.Ptr(float32(0.0))}},
		{"temperature=0.7 (balanced)", &genai.GenerateContentConfig{Temperature: genai.Ptr(float32(0.7))}},
		{"temperature=1.2 (creative)", &genai.GenerateContentConfig{Temperature: genai.Ptr(float32(1.2))}},
	}

	fmt.Println("=== Same prompt, different temperature ===\n")
	fmt.Printf("Prompt: %q\n\n", prompt)

	for _, c := range configs {
		text, err := client.GenerateText(ctx, prompt, c.cfg)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("--- %s ---\n%s\n\n", c.name, text)
	}

	// Streaming demo
	fmt.Println("=== Streaming (temperature=0.7) ===")
	stream := client.API.Models.GenerateContentStream(ctx, client.Model,
		[]*genai.Content{genai.NewContentFromText("Summarize why temperature matters in 3 bullet points.", genai.RoleUser)},
		&genai.GenerateContentConfig{Temperature: genai.Ptr(float32(0.7))},
	)
	for resp, err := range stream {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(resp.Text())
	}
	fmt.Println()
}

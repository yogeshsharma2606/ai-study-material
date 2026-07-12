package main

import (
	"context"
	"fmt"
	"log"

	"github.com/practice/ai-study-material/internal/gemini"
)

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	reply, err := client.GenerateText(ctx,
		"You are a friendly AI study guide. Greet the learner in one sentence and mention one thing they will learn today about Gemini APIs.",
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Gemini says:")
	fmt.Println(reply)
	fmt.Println("\nSetup complete. Next: labs/01-text-generation")
}

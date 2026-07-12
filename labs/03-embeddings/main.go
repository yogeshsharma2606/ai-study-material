package main

import (
	"context"
	"fmt"
	"log"
	"sort"

	"github.com/practice/ai-study-material/internal/gemini"
)

var tickets = []struct {
	ID   string
	Text string
}{
	{"T-101", "I forgot my password and cannot log in to the portal."},
	{"T-102", "My two-factor authentication app was reset — how do I enroll again?"},
	{"T-103", "Billing shows a duplicate charge for March on invoice #8842."},
	{"T-104", "VPN disconnects every 10 minutes on Windows 11."},
	{"T-105", "Need to export all customer records to CSV for compliance audit."},
}

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Embedding support tickets ===\n")
	type scored struct {
		id    string
		text  string
		score float64
	}
	query := "How do I reset MFA on my phone?"
	fmt.Printf("Query: %q\n\n", query)

	qVec, err := client.Embed(ctx, query)
	if err != nil {
		log.Fatal(err)
	}

	var results []scored
	for _, t := range tickets {
		vec, err := client.Embed(ctx, t.Text)
		if err != nil {
			log.Fatal(err)
		}
		results = append(results, scored{t.ID, t.Text, gemini.CosineSimilarity(qVec, vec)})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].score > results[j].score })

	fmt.Println("Ranked by cosine similarity:")
	for i, r := range results {
		fmt.Printf("%d. [%s] score=%.4f — %s\n", i+1, r.id, r.score, r.text)
	}
}

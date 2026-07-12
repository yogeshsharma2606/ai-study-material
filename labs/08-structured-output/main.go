package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/practice/ai-study-material/internal/gemini"
	"google.golang.org/genai"
)

const invoiceText = `INVOICE #INV-2026-8842
Vendor: CloudHost Pro
Date: July 1, 2026
Bill To: ACME Corp, 100 Market St, San Francisco CA

Line items:
- Kubernetes cluster (prod)     $1,240.00
- Load balancer hours           $   89.50
- Egress bandwidth 2.1 TB       $  210.00

Subtotal: $1,539.50
Tax (8.5%): $130.86
Total Due: $1,670.36
Payment terms: Net 30`

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"invoice_number": {Type: genai.TypeString},
			"vendor":         {Type: genai.TypeString},
			"date":           {Type: genai.TypeString},
			"subtotal":       {Type: genai.TypeNumber},
			"tax":            {Type: genai.TypeNumber},
			"total":          {Type: genai.TypeNumber},
			"line_items": &genai.Schema{
				Type: genai.TypeArray,
				Items: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"description": {Type: genai.TypeString},
						"amount":      {Type: genai.TypeNumber},
					},
				},
			},
		},
		Required: []string{"invoice_number", "vendor", "total"},
	}

	prompt := "Extract structured data from this invoice:\n\n" + invoiceText
	resp, err := client.Generate(ctx,
		[]*genai.Content{genai.NewContentFromText(prompt, genai.RoleUser)},
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   schema,
			Temperature:      genai.Ptr(float32(0.0)),
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(resp.Text()), &parsed); err != nil {
		log.Fatal(err)
	}
	out, _ := json.MarshalIndent(parsed, "", "  ")
	fmt.Println(string(out))
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/practice/ai-study-material/internal/chunk"
	"github.com/practice/ai-study-material/internal/gemini"
	"google.golang.org/genai"
)

const collection = "ai_study_handbook"
const qdrantURL = "http://localhost:6333"

const handbook = `ACME Employee Handbook

MFA Requirement: All employees must enroll multi-factor authentication within 14 days of hire.

Parental Leave: 12 weeks paid leave for primary caregivers; 4 weeks for secondary caregivers.

Paid Time Off: New hires receive 15 PTO days per year, accruing monthly.

Remote Work: Up to 3 days per week remote after 90 days of employment.

401(k): Company matches 100% of contributions up to 4% of salary. Vesting is immediate.

Expense Reimbursement: Submit receipts within 30 days via the expense portal.`

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if err := ensureCollection(); err != nil {
		log.Fatalf("Qdrant not ready: %v\nStart with: docker compose up -d", err)
	}

	chunks := chunk.ByParagraph(handbook, 300)
	fmt.Printf("Ingesting %d chunks into Qdrant...\n", len(chunks))

	type point struct {
		ID      int               `json:"id"`
		Vector  []float32         `json:"vector"`
		Payload map[string]string `json:"payload"`
	}
	var points []point

	for i, c := range chunks {
		vec, err := client.Embed(ctx, c)
		if err != nil {
			log.Fatal(err)
		}
		points = append(points, point{
			ID:      i + 1,
			Vector:  vec,
			Payload: map[string]string{"text": c, "chunk": fmt.Sprintf("chunk-%d", i)},
		})
		time.Sleep(150 * time.Millisecond)
	}

	if err := qdrantPUT("/collections/"+collection+"/points", map[string]any{"points": points}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Ingest complete.")

	query := "What is the MFA enrollment deadline for new hires?"
	qVec, err := client.Embed(ctx, query)
	if err != nil {
		log.Fatal(err)
	}

	var searchResp struct {
		Result []struct {
			ID      int               `json:"id"`
			Score   float64           `json:"score"`
			Payload map[string]string `json:"payload"`
		} `json:"result"`
	}
	if err := qdrantPOST("/collections/"+collection+"/points/search", map[string]any{
		"vector":       qVec,
		"limit":        3,
		"with_payload": true,
	}, &searchResp); err != nil {
		log.Fatal(err)
	}

	var contextParts []string
	for _, hit := range searchResp.Result {
		fmt.Printf("Retrieved: %s (score=%.3f)\n", hit.Payload["chunk"], hit.Score)
		contextParts = append(contextParts, fmt.Sprintf("[%s score=%.3f] %s",
			hit.Payload["chunk"], hit.Score, hit.Payload["text"]))
	}

	ragPrompt := fmt.Sprintf(`Use ONLY the context. Cite chunk IDs. If unknown, say "I don't know".

Context:
%s

Question: %s`, strings.Join(contextParts, "\n\n"), query)

	answer, err := client.GenerateText(ctx, ragPrompt, &genai.GenerateContentConfig{
		Temperature: genai.Ptr(float32(0.1)),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n=== Answer ===")
	fmt.Println(answer)
}

func ensureCollection() error {
	_ = qdrantDELETE("/collections/" + collection)
	body := map[string]any{
		"vectors": map[string]any{"size": 768, "distance": "Cosine"},
	}
	return qdrantPUT("/collections/"+collection, body)
}

func qdrantPUT(path string, body any) error {
	return qdrantReq(http.MethodPut, path, body, nil)
}

func qdrantPOST(path string, body, out any) error {
	return qdrantReq(http.MethodPost, path, body, out)
}

func qdrantDELETE(path string) error {
	return qdrantReq(http.MethodDelete, path, nil, nil)
}

func qdrantReq(method, path string, body any, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, qdrantURL+path, r)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 && method != http.MethodDelete {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s %s: %s", method, path, string(b))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

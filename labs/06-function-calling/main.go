package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/practice/ai-study-material/internal/gemini"
	"google.golang.org/genai"
)

func getWeather(city string) map[string]any {
	city = strings.ToLower(strings.TrimSpace(city))
	data := map[string]map[string]any{
		"paris":    {"temp_c": 18, "condition": "cloudy"},
		"new york": {"temp_c": 22, "condition": "sunny"},
		"tokyo":    {"temp_c": 26, "condition": "humid"},
	}
	if w, ok := data[city]; ok {
		return w
	}
	return map[string]any{"temp_c": 20, "condition": "unknown"}
}

func getCalendar(date string) []map[string]string {
	return []map[string]string{
		{"time": "09:00", "title": "Team standup"},
		{"time": "14:00", "title": "Client review"},
	}
}

func main() {
	ctx := context.Background()
	client, err := gemini.New(ctx)
	if err != nil {
		log.Fatal(err)
	}

	weatherTool := &genai.FunctionDeclaration{
		Name:        "get_weather",
		Description: "Get current weather for a city",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"city": {Type: genai.TypeString, Description: "City name e.g. Paris"},
			},
			Required: []string{"city"},
		},
	}
	calendarTool := &genai.FunctionDeclaration{
		Name:        "get_calendar",
		Description: "Get calendar events for a date (YYYY-MM-DD)",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"date": {Type: genai.TypeString, Description: "Date in YYYY-MM-DD format"},
			},
			Required: []string{"date"},
		},
	}

	cfg := &genai.GenerateContentConfig{
		Tools: []*genai.Tool{{FunctionDeclarations: []*genai.FunctionDeclaration{weatherTool, calendarTool}}},
	}

	userMsg := "I'm traveling to Paris on 2026-07-15. What's the weather and do I have afternoon meetings?"
	contents := []*genai.Content{genai.NewContentFromText(userMsg, genai.RoleUser)}

	for round := 0; round < 5; round++ {
		resp, err := client.Generate(ctx, contents, cfg)
		if err != nil {
			log.Fatal(err)
		}

		if len(resp.FunctionCalls()) == 0 {
			fmt.Println("\n=== Final answer ===")
			fmt.Println(resp.Text())
			return
		}

		contents = append(contents, resp.Candidates[0].Content)
		for _, fc := range resp.FunctionCalls() {
			fmt.Printf("Tool call: %s(%v)\n", fc.Name, fc.Args)
			var result map[string]any
			switch fc.Name {
			case "get_weather":
				city, _ := fc.Args["city"].(string)
				result = getWeather(city)
			case "get_calendar":
				date, _ := fc.Args["date"].(string)
				result = map[string]any{"events": getCalendar(date)}
			default:
				result = map[string]any{"error": "unknown function"}
			}
			b, _ := json.Marshal(result)
			var respMap map[string]any
			_ = json.Unmarshal(b, &respMap)
			contents = append(contents, genai.NewContentFromFunctionResponse(fc.Name, respMap, genai.RoleUser))
		}
	}
	fmt.Println("Max tool rounds reached")
}

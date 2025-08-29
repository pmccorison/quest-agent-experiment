package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/ollama/ollama/api"
	"github.com/pmccorison/quest-agent-experimment/menu"
)

const SystemPrompt = `
You are a system that generates events along a quest line. 
The user should give you an event that they have reached, and what the next goal in the quest line is.
You should generate a linear series of events the player will encounter as they travel to the next goal.
These events could be encounters with NPCs, monsters, or environmental challenges.
`

func main() {
	fmt.Println("Starting Quest Agent...")
	mainMenu := NewMainMenu()

	var activeMenu menu.MenuInterface = mainMenu
	for {
		activeMenu.Display()
		var input string
		fmt.Scanln(&input)
		result := activeMenu.HandleInput(input)
		if result.NextInterface != nil {
			activeMenu = result.NextInterface
		}

		if result.ExitApplication {
			break
		}
	}
}

func LLMLoop() {
	parsedURL, err := url.Parse("http://localhost:11434")
	if err != nil {
		log.Fatal(err)
	}
	client := api.NewClient(parsedURL, http.DefaultClient)

	messages := []api.Message{
		{
			Role:    "system",
			Content: SystemPrompt,
		},
		{
			Role:    "user",
			Content: "The quest is to find the lost sword of Banzor. You have met the village elder. The next goal is to travel to the dark forest 20 miles away. The player has low health and is carrying a torch.",
		},
	}

	f := false
	ctx := context.Background()
	req := &api.ChatRequest{
		Model:    "llama3.1:8b",
		Messages: messages,
		Stream:   &f,
		Tools: []api.Tool{
			{
				Type: "function",
				Function: api.ToolFunction{
					Name:        "get_landmarks",
					Description: "Get a list of landmarks along the way from the start location to the end location.",
					Parameters: api.ToolFunctionParameters{
						Type: "object",
						Properties: map[string]api.ToolProperty{
							"start_location": {
								Type:        []string{"string"},
								Description: "The location the player is starting from.",
							},
							"end_location": {
								Type:        []string{"string"},
								Description: "The location the player is traveling to.",
							},
						},
					},
				},
			},
		},
	}

	requestDone := false

	respFunc := func(resp api.ChatResponse) error {
		if resp.Message.ToolCalls == nil {
			fmt.Println(resp.Message.Content)
			requestDone = true
			return nil
		}

		for _, call := range resp.Message.ToolCalls {
			if call.Function.Name == "get_landmarks" {
				fmt.Println("Tool call:", call.Function.Name)
				req.Messages = append(req.Messages, api.Message{
					Role:      "tool",
					ToolName:  "get_landmarks",
					ToolCalls: []api.ToolCall{call},
					Content:   `[{"name": "oberoth", "distance": "5miles"},{"name": "babbel river", "distance": "10miles"}]`,
				})
			}
		}

		return nil
	}

	for {
		if requestDone {
			break
		}
		err = client.Chat(ctx, req, respFunc)
		if err != nil {
			log.Fatal(err)
		}
	}
}

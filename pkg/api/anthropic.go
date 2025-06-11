package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	
	"github.com/vikrant/gcursor/pkg/config"
)

const (
	AnthropicAPI = "https://api.anthropic.com/v1/messages"
	Model        = "claude-3-haiku-20240307"
)

// AnthropicRequest structure for Anthropic API
type AnthropicRequest struct {
	Model       string    `json:"model"`
	MaxTokens   int       `json:"max_tokens"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	System      string    `json:"system,omitempty"`
}

// Message structure for Anthropic API
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// AnthropicResponse structure for Anthropic API
type AnthropicResponse struct {
	Content []ContentBlock `json:"content"`
	ID      string         `json:"id"`
	Model   string         `json:"model"`
	Role    string         `json:"role"`
	Type    string         `json:"type"`
	Usage   Usage          `json:"usage"`
}

// ContentBlock structure for Anthropic API
type ContentBlock struct {
	Text string `json:"text"`
	Type string `json:"type"`
}

// Usage structure for Anthropic API
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// SendPromptToClaude sends a prompt to Claude API and returns the response
func SendPromptToClaude(prompt string, apiKey string, systemPrompt string, thread *config.Thread) (string, *Usage, error) {
	// Create a new request with the given model and system prompt
	request := AnthropicRequest{
		Model:     Model,
		MaxTokens: 4096,
		Temperature: 0.7,
		System:      systemPrompt,
	}
	
	// Initialize messages array
	request.Messages = []Message{}

	// If thread is provided, convert thread messages to Anthropic messages
	if thread != nil && len(thread.Messages) > 0 {
		for _, msg := range thread.Messages {
			// Convert config.MessageType to string for Anthropic API
			role := "user"
			if msg.Role == config.AssistantMessage {
				role = "assistant"
			}
			
			request.Messages = append(request.Messages, Message{
				Role:    role,
				Content: msg.Content,
			})
		}
	}
	
	// If the last message is not from the user, or there are no messages, add current prompt as a user message
	if len(request.Messages) == 0 || request.Messages[len(request.Messages)-1].Role != "user" {
		request.Messages = append(request.Messages, Message{
			Role:    "user",
			Content: prompt,
		})
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", nil, fmt.Errorf("error marshalling request: %s", err)
	}

	req, err := http.NewRequest("POST", AnthropicAPI, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", nil, fmt.Errorf("error creating request: %s", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("error sending request: %s", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, fmt.Errorf("error reading response: %s", err)
	}

	if resp.StatusCode != 200 {
		return "", nil, fmt.Errorf("error from API (status %d): %s", resp.StatusCode, string(body))
	}

	var response AnthropicResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return "", nil, fmt.Errorf("error unmarshalling response: %s", err)
	}

	// Extract response text
	var responseText string
	for _, block := range response.Content {
		if block.Type == "text" {
			responseText = block.Text
			break
		}
	}

	return responseText, &response.Usage, nil
}

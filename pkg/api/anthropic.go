package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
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

// SendMessagesToClaude sends a prompt to Claude API and returns the response
func SendMessagesToClaude(messages []Message, apiKey string, systemPrompt string) (string, *Usage, error) {
	request := AnthropicRequest{
		Model:       Model,
		MaxTokens:   4096,
		Messages:    messages,
		Temperature: 0.2,
		System:      systemPrompt,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", nil, fmt.Errorf("error marshalling request: %w", err)
	}

	req, err := http.NewRequest("POST", AnthropicAPI, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, fmt.Errorf("error reading response: %w", err)
	}

	var response AnthropicResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", nil, fmt.Errorf("error unmarshalling response: %w", err)
	}

	// Extract response text
	var responseText string
	for _, block := range response.Content {
		if block.Type == "text" {
			responseText = block.Text
			break
		}
	}

	if resp.StatusCode != 200 {
		return "", nil, fmt.Errorf("error from API (status %d): %s", resp.StatusCode, string(body))
	}

	return responseText, &response.Usage, nil
}

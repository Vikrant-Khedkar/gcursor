package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/vikrant/gcursor/pkg/tracing"
	"go.opentelemetry.io/otel/attribute"
)

const (
	AnthropicAPI = "https://api.anthropic.com/v1/messages"
	Model        = "claude-3-5-sonnet-20241022"
)

// AnthropicRequest structure for Anthropic API
type AnthropicRequest struct {
	Model       string            `json:"model"`
	MaxTokens   int               `json:"max_tokens"`
	Messages    []Message         `json:"messages"`
	Temperature float64           `json:"temperature,omitempty"`
	System      string            `json:"system,omitempty"`
	ToolChoice  *ToolChoice       `json:"tool_choice,omitempty"`
	Tools       []Tool            `json:"tools,omitempty"`
}

// ToolChoice specifies how the model should use tools
type ToolChoice struct {
	Type string `json:"type"` // "auto", "any", or "tool"
	Name string `json:"name,omitempty"`
}

// Tool defines a structured tool for the model to use
type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema *JSONSchema `json:"input_schema"`
}

// JSONSchema defines the structure for tool parameters or response format
type JSONSchema struct {
	Type                 string                    `json:"type"`
	Properties           map[string]*JSONSchema    `json:"properties,omitempty"`
	Required             []string                  `json:"required,omitempty"`
	Items                *JSONSchema               `json:"items,omitempty"`
	Enum                 []interface{}             `json:"enum,omitempty"`
	Description          string                    `json:"description,omitempty"`
	AdditionalProperties interface{}               `json:"additionalProperties,omitempty"`
}

// Message structure for Anthropic API
type Message struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

// ContentItem represents a single content item (text or image)
type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	Source *ImageSource `json:"source,omitempty"`
}

// ImageSource represents image data for multimodal content
type ImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

// AnthropicResponse structure for Anthropic API
type AnthropicResponse struct {
	Content    []ContentBlock `json:"content"`
	ID         string         `json:"id"`
	Model      string         `json:"model"`
	Role       string         `json:"role"`
	Type       string         `json:"type"`
	Usage      Usage          `json:"usage"`
	StopReason string         `json:"stop_reason,omitempty"`
}

// ContentBlock structure for Anthropic API
type ContentBlock struct {
	Type    string          `json:"type"`
	Text    string          `json:"text,omitempty"`
	ID      string          `json:"id,omitempty"`
	Name    string          `json:"name,omitempty"`
	Input   json.RawMessage `json:"input,omitempty"`
}

// Usage structure for Anthropic API
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// CreateTextMessage creates a simple text message
func CreateTextMessage(role, text string) Message {
	return Message{
		Role:    role,
		Content: text,
	}
}

// CreateMultiModalMessage creates a message with both text and image content
func CreateMultiModalMessage(role, text, imageBase64 string) Message {
	content := []ContentItem{
		{
			Type: "text",
			Text: text,
		},
		{
			Type: "image",
			Source: &ImageSource{
				Type:      "base64",
				MediaType: "image/png",
				Data:      imageBase64,
			},
		},
	}
	
	return Message{
		Role:    role,
		Content: content,
	}
}

// CreateImageMessage creates a message with only image content
func CreateImageMessage(role, imageBase64 string) Message {
	content := []ContentItem{
		{
			Type: "image",
			Source: &ImageSource{
				Type:      "base64",
				MediaType: "image/png",
				Data:      imageBase64,
			},
		},
	}
	
	return Message{
		Role:    role,
		Content: content,
	}
}

// SendMessagesToClaude sends a prompt to Claude API and returns the response
func SendMessagesToClaude(messages []Message, apiKey string, systemPrompt string) (string, *Usage, error) {
	return SendMessagesWithOptions(messages, apiKey, systemPrompt, nil, nil)
}

// SendMessagesToClaudeWithContext sends messages with context for tracing
func SendMessagesToClaudeWithContext(ctx context.Context, messages []Message, apiKey string, systemPrompt string) (string, *Usage, error) {
	return SendMessagesWithOptionsAndContext(ctx, messages, apiKey, systemPrompt, nil, nil)
}

// SendMessagesWithStructuredOutput sends messages and requests a structured JSON response
func SendMessagesWithStructuredOutput(messages []Message, apiKey string, systemPrompt string, schema *JSONSchema) (string, *Usage, error) {
	return SendMessagesWithStructuredOutputAndContext(context.Background(), messages, apiKey, systemPrompt, schema)
}

// SendMessagesWithStructuredOutputAndContext sends messages and requests a structured JSON response with context
func SendMessagesWithStructuredOutputAndContext(ctx context.Context, messages []Message, apiKey string, systemPrompt string, schema *JSONSchema) (string, *Usage, error) {
	if schema != nil {
		// Add JSON schema instruction to system prompt
		structuredPrompt := systemPrompt + "\n\nIMPORTANT: Respond with valid JSON that matches this exact schema:\n" + formatSchemaForPrompt(schema)
		return SendMessagesWithOptionsAndContext(ctx, messages, apiKey, structuredPrompt, nil, nil)
	}
	return SendMessagesWithOptionsAndContext(ctx, messages, apiKey, systemPrompt, nil, nil)
}

// SendMessagesWithOptions sends messages with full control over request options
func SendMessagesWithOptions(messages []Message, apiKey string, systemPrompt string, tools []Tool, toolChoice *ToolChoice) (string, *Usage, error) {
	return SendMessagesWithOptionsAndContext(context.Background(), messages, apiKey, systemPrompt, tools, toolChoice)
}

// SendMessagesWithOptionsAndContext sends messages with full control over request options and context for tracing
func SendMessagesWithOptionsAndContext(ctx context.Context, messages []Message, apiKey string, systemPrompt string, tools []Tool, toolChoice *ToolChoice) (string, *Usage, error) {
	tracer := tracing.GetGlobalTracer()
	
	// Start LLM span for tracing
	ctx, span := tracer.StartLLMSpan(ctx, Model, "anthropic",
		attribute.String("llm.request.system", systemPrompt),
		attribute.Int("llm.request.message_count", len(messages)),
	)
	defer span.End()
	
	// Add input messages to span
	if tracer.IsEnabled() {
		for i, msg := range messages {
			tracer.RecordEvent(span, fmt.Sprintf("input_message_%d", i),
				attribute.String("message.role", msg.Role),
				attribute.String("message.content", truncateForTracing(fmt.Sprintf("%v", msg.Content), 1000)),
			)
		}
	}
	request := AnthropicRequest{
		Model:       Model,
		MaxTokens:   4096,
		Messages:    messages,
		Temperature: 0.2,
		System:      systemPrompt,
		Tools:       tools,
		ToolChoice:  toolChoice,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		span.RecordError(err)
		return "", nil, fmt.Errorf("error marshalling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", AnthropicAPI, bytes.NewBuffer(jsonData))
	if err != nil {
		span.RecordError(err)
		return "", nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	// Record API call start
	tracer.RecordEvent(span, "api_call_start",
		attribute.String("api.endpoint", AnthropicAPI),
		attribute.String("api.method", "POST"),
	)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		span.RecordError(err)
		tracer.RecordEvent(span, "api_call_error", attribute.String("error", err.Error()))
		return "", nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		span.RecordError(err)
		return "", nil, fmt.Errorf("error reading response: %w", err)
	}

	var response AnthropicResponse
	if err := json.Unmarshal(body, &response); err != nil {
		span.RecordError(err)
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
		tracer.RecordEvent(span, "api_error",
			attribute.Int("http.status_code", resp.StatusCode),
			attribute.String("error.response", string(body)),
		)
		span.RecordError(fmt.Errorf("API error: status %d", resp.StatusCode))
		return "", nil, fmt.Errorf("error from API (status %d): %s", resp.StatusCode, string(body))
	}

	// Add LLM usage metrics to span
	tracer.AddLLMAttributes(span, response.Usage.InputTokens, response.Usage.OutputTokens, 0.2)
	
	// Record successful response
	tracer.RecordEvent(span, "api_call_success",
		attribute.Int("response.input_tokens", response.Usage.InputTokens),
		attribute.Int("response.output_tokens", response.Usage.OutputTokens),
		attribute.String("response.content", truncateForTracing(responseText, 1000)),
	)

	return responseText, &response.Usage, nil
}

// formatSchemaForPrompt converts a JSON schema to a human-readable format for the prompt
func formatSchemaForPrompt(schema *JSONSchema) string {
	schemaBytes, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return "Invalid schema"
	}
	return string(schemaBytes)
}

// ParseStructuredResponse attempts to parse a structured JSON response
func ParseStructuredResponse(response string) (map[string]interface{}, error) {
	var result map[string]interface{}
	
	// Try to find JSON in the response (it might be wrapped in other text)
	startIdx := strings.Index(response, "{")
	endIdx := strings.LastIndex(response, "}")
	
	if startIdx == -1 || endIdx == -1 || startIdx >= endIdx {
		return nil, fmt.Errorf("no valid JSON found in response")
	}
	
	jsonStr := response[startIdx : endIdx+1]
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	
	return result, nil
}

// ProcessStructuredPlannerResponse processes a structured planner response
func ProcessStructuredPlannerResponse(response string) (string, error) {
	parsed, err := ParseStructuredResponse(response)
	if err != nil {
		// If parsing fails, return the original response
		return response, nil
	}
	
	responseType, ok := parsed["type"].(string)
	if !ok {
		return response, nil
	}
	
	switch responseType {
	case "conversation":
		if message, ok := parsed["message"].(string); ok {
			return "<conversation>" + message + "</conversation>", nil
		}
		return "<conversation>Let's chat!</conversation>", nil
	case "tool_execution":
		if tools, ok := parsed["tools"].([]interface{}); ok {
			var toolCalls []string
			for _, tool := range tools {
				if toolMap, ok := tool.(map[string]interface{}); ok {
					if name, ok := toolMap["name"].(string); ok {
						params := ""
						if paramsMap, ok := toolMap["parameters"].(map[string]interface{}); ok {
							var paramPairs []string
							for k, v := range paramsMap {
								paramPairs = append(paramPairs, fmt.Sprintf("%s=\"%v\"", k, v))
							}
							params = strings.Join(paramPairs, ", ")
						}
						toolCalls = append(toolCalls, fmt.Sprintf("<tool>%s(%s)</tool>", name, params))
					}
				}
			}
			return strings.Join(toolCalls, "\n"), nil
		}
	}
	
	return response, nil
}

// ValidateResponseAgainstSchema validates a parsed response against a JSON schema
func ValidateResponseAgainstSchema(response map[string]interface{}, schema *JSONSchema) error {
	// Basic validation - check required fields
	if schema.Required != nil {
		for _, field := range schema.Required {
			if _, exists := response[field]; !exists {
				return fmt.Errorf("required field '%s' is missing", field)
			}
		}
	}
	
	// Validate field types
	if schema.Properties != nil {
		for field, fieldSchema := range schema.Properties {
			if value, exists := response[field]; exists {
				if err := validateFieldType(value, fieldSchema); err != nil {
					return fmt.Errorf("field '%s': %w", field, err)
				}
			}
		}
	}
	
	return nil
}

// truncateForTracing truncates content for tracing to avoid large spans
func truncateForTracing(content string, maxLen int) string {
	if len(content) <= maxLen {
		return content
	}
	return content[:maxLen] + "... [truncated]"
}

// validateFieldType validates a single field against its schema
func validateFieldType(value interface{}, schema *JSONSchema) error {
	switch schema.Type {
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("expected string, got %T", value)
		}
	case "integer":
		if _, ok := value.(float64); !ok { // JSON numbers are float64
			return fmt.Errorf("expected integer, got %T", value)
		}
	case "number":
		if _, ok := value.(float64); !ok {
			return fmt.Errorf("expected number, got %T", value)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("expected boolean, got %T", value)
		}
	case "array":
		if _, ok := value.([]interface{}); !ok {
			return fmt.Errorf("expected array, got %T", value)
		}
	case "object":
		if _, ok := value.(map[string]interface{}); !ok {
			return fmt.Errorf("expected object, got %T", value)
		}
	}
	
	// Validate enum values
	if schema.Enum != nil {
		found := false
		for _, enumValue := range schema.Enum {
			if value == enumValue {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("value '%v' is not in allowed enum values", value)
		}
	}
	
	return nil
}

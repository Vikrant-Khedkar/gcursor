package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/vikrant/gcursor/pkg/api"
	"github.com/vikrant/gcursor/pkg/tracing"
	"go.opentelemetry.io/otel/attribute"
)

// ToolCall represents a function call that Claude can request
type ToolCall struct {
	Name      string            `json:"name"`
	Arguments map[string]string `json:"arguments"`
}

// FileTool creates or edits a file with the given content.
// If the file doesn't exist, it's created. If it exists, it's overwritten.
func FileTool(path, content string) (string, error) {
	// Create any necessary directories
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory for %s: %v", path, err)
	}

	// Write the content to the file, creating it if it doesn't exist.
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write file at %s: %v", path, err)
	}

	return fmt.Sprintf("File processed successfully at %s", path), nil
}

// FileReadTool reads the content of a file
func FileReadTool(path string) (string, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist at %s", path)
	}

	// Read the file content
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	return string(content), nil
}

// FileDeleteTool deletes a file
func FileDeleteTool(path string) (string, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist at %s", path)
	}

	// Delete the file
	if err := os.Remove(path); err != nil {
		return "", fmt.Errorf("failed to delete file: %v", err)
	}

	return fmt.Sprintf("File deleted successfully at %s", path), nil
}

// FileListTool lists all files in a given directory
func FileListTool(directory string) (string, error) {
	files, err := os.ReadDir(directory)
	if err != nil {
		return "", fmt.Errorf("failed to read directory: %v", err)
	}

	var fileNames []string
	for _, file := range files {
		fileNames = append(fileNames, file.Name())
	}

	return strings.Join(fileNames, "\n"), nil
}

// ParseToolCallArgs parses arguments from a tool call string with better handling for quoted content
func ParseToolCallArgs(argString string) []string {
	// This is a simplified parser for demonstration
	var args []string
	var currentArg strings.Builder
	inQuotes := false

	for i := 0; i < len(argString); i++ {
		char := argString[i]

		if char == '"' {
			// Toggle quote state
			inQuotes = !inQuotes
			currentArg.WriteByte(char)
		} else if char == ',' && !inQuotes {
			// End of argument if comma outside quotes
			args = append(args, strings.TrimSpace(currentArg.String()))
			currentArg.Reset()
		} else {
			// Add character to current argument
			currentArg.WriteByte(char)
		}
	}

	// Add the last argument
	if currentArg.Len() > 0 {
		args = append(args, strings.TrimSpace(currentArg.String()))
	}

	// Return parsed args
	// Clean up quotes from all arguments
	for i, arg := range args {
		args[i] = strings.Trim(arg, `"'`)
	}
	return args
}

// RetryConfig holds configuration for retry mechanism
type RetryConfig struct {
	MaxRetries  int
	InitialWait time.Duration
	MaxWait     time.Duration
}

// DefaultRetryConfig returns the default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:  3,
		InitialWait: 100 * time.Millisecond,
		MaxWait:     2 * time.Second,
	}
}

// executeWithRetry executes a tool function with retry mechanism
func executeWithRetry(toolName string, args map[string]string, config RetryConfig) (string, error) {
	return executeWithRetryAndContext(context.Background(), toolName, args, config)
}

// executeWithRetryAndContext executes a tool function with retry mechanism and context for tracing
func executeWithRetryAndContext(ctx context.Context, toolName string, args map[string]string, config RetryConfig) (string, error) {
	tracer := tracing.GetGlobalTracer()

	// Start tool span for tracing
	ctx, span := tracer.StartToolSpan(ctx, toolName,
		attribute.String("tool.retry_config.max_retries", fmt.Sprintf("%d", config.MaxRetries)),
	)
	defer span.End()

	// Add tool arguments to span
	if tracer.IsEnabled() {
		for key, value := range args {
			tracer.RecordEvent(span, "tool_argument",
				attribute.String("arg.name", key),
				attribute.String("arg.value", truncateForTracing(value, 500)),
			)
		}
	}

	var output string
	var lastErr error
	waitTime := config.InitialWait

	for attempt := 0; attempt < config.MaxRetries; attempt++ {
		// Record retry attempt
		tracer.RecordEvent(span, "tool_attempt",
			attribute.Int("attempt.number", attempt+1),
			attribute.Int("attempt.max", config.MaxRetries),
		)
		var err error
		switch toolName {
		case "File":
			output, err = FileTool(args["path"], args["content"])
		case "FileRead":
			output, err = FileReadTool(args["path"])
		case "FileDelete":
			output, err = FileDeleteTool(args["path"])
		case "FileList":
			output, err = FileListTool(args["directory"])
		case "CodeSearch":
			output, err = CodeSearchTool(args["query"], args["filePattern"])
		case "RepoMap":
			path := ""
			if p, ok := args["path"]; ok {
				path = p
			}
			output, err = RepoMapTool(path)
		case "MouseClick", "MouseMove", "MouseScroll", "KeyboardType", "KeyboardKey",
			"ScreenCapture", "ScreenFullCapture", "ScreenSize", "MouseLocation", "GetPixelColor",
			"LaunchApplication", "FindWindow", "ActivateWindow", "ClipboardCopy", "ClipboardPaste",
			"ClipboardGet", "DragDrop", "Wait", "FindImage", "ClickImage", "GetActiveWindow",
			"MinimizeWindow", "MaximizeWindow", "GetDesktopContext", "GetDesktopContextCompact",
			"GetRegionContext", "InteractWithApp", "SmartClick", "TypeInActiveApp", "OpenUrlInBrowser",
			"LaunchDesktopApp", "AnalyzeAndPlanNextStep", "ExecuteSequentialStep", "MessageContact", "VisualTaskExecutor":
			output, err = ExecuteDesktopTool(toolName, args)
		default:
			return "", fmt.Errorf("unknown tool: %s", toolName)
		}

		if err == nil {
			// Tool execution succeeded
			tracer.AddToolAttributes(span, toolName, true, "")
			tracer.RecordEvent(span, "tool_success",
				attribute.String("output", truncateForTracing(output, 1000)),
			)
			return output, nil // Success
		}

		lastErr = err

		// Record tool error
		tracer.RecordEvent(span, "tool_error",
			attribute.Int("attempt.number", attempt+1),
			attribute.String("error", err.Error()),
		)

		// Don't retry on certain errors (e.g., file not found for read)
		if os.IsNotExist(err) && toolName == "FileRead" {
			tracer.RecordEvent(span, "tool_no_retry", attribute.String("reason", "file_not_found"))
			break
		}

		if attempt < config.MaxRetries-1 {
			tracer.RecordEvent(span, "tool_retry_wait",
				attribute.String("wait_time", waitTime.String()),
			)
			time.Sleep(waitTime)
			waitTime *= 2 // Exponential backoff
			if waitTime > config.MaxWait {
				waitTime = config.MaxWait
			}
		}
	}

	// Tool execution failed after all retries
	tracer.AddToolAttributes(span, toolName, false, lastErr.Error())
	span.RecordError(lastErr)

	return "", fmt.Errorf("failed after %d retries: %v", config.MaxRetries, lastErr)
}

// ExtractImageFromContext extracts base64 image data from tool results
func ExtractImageFromContext(toolResult string) (string, string) {
	// Look for base64 image data in the tool result
	imagePattern := regexp.MustCompile(`Screenshot: data:image/png;base64,([A-Za-z0-9+/=]+)`)
	matches := imagePattern.FindStringSubmatch(toolResult)
	if len(matches) > 1 {
		// Return the text without the base64 data and the base64 data separately
		textResult := imagePattern.ReplaceAllString(toolResult, "Screenshot: [Image captured for analysis]")
		return textResult, matches[1]
	}
	return toolResult, ""
}

// CreateVisualContextMessage creates a message with visual context if image data is present
func CreateVisualContextMessage(role, content string) api.Message {
	textContent, imageBase64 := ExtractImageFromContext(content)

	if imageBase64 != "" {
		// Create multimodal message with both text and image
		return api.CreateMultiModalMessage(role, textContent, imageBase64)
	}

	// Create regular text message
	return api.CreateTextMessage(role, textContent)
}

// DetectAndExecuteToolCalls parses Claude's response for tool calls and executes them
func DetectAndExecuteToolCalls(response string) string {
	// First normalize the response to replace newlines with spaces but preserve the structure
	normalizedResponse := strings.ReplaceAll(response, "\n", " ")
	normalizedResponse = strings.Join(strings.Fields(normalizedResponse), " ")

	// Match tool calls with flexible whitespace handling
	toolCallPattern := regexp.MustCompile(`<tool>\s*(\w+)\s*\(([^)]*)\)\s*</tool>`)
	namedParamPattern := regexp.MustCompile(`(\w+)\s*=\s*"([^"]*)"`)
	retryConfig := DefaultRetryConfig()

	// First try with the normalized response
	matches := toolCallPattern.FindAllStringSubmatch(normalizedResponse, -1)

	// If no matches found in normalized response, try the original response
	if len(matches) == 0 {
		matches = toolCallPattern.FindAllStringSubmatch(response, -1)
	}

	if len(matches) == 0 {
		return response
	}

	result := response
	for _, match := range matches {
		toolName := match[1]
		argStr := match[2]
		argsMap := make(map[string]string)

		// Check for named parameters first
		namedParams := namedParamPattern.FindAllStringSubmatch(argStr, -1)
		if len(namedParams) > 0 {
			// Handle named parameters
			for _, param := range namedParams {
				if len(param) >= 3 {
					argsMap[param[1]] = param[2]
				}
			}
		} else {
			// Fall back to positional arguments
			args := ParseToolCallArgs(argStr)
			// Map positional args to named args based on tool
			switch toolName {
			case "File":
				if len(args) > 0 {
					argsMap["path"] = args[0]
				}
				if len(args) > 1 {
					argsMap["content"] = args[1]
				}
			case "FileRead", "FileDelete":
				if len(args) > 0 {
					argsMap["path"] = args[0]
				}
			case "FileList":
				if len(args) > 0 {
					argsMap["directory"] = args[0]
				}
			case "CodeSearch":
				if len(args) > 0 {
					argsMap["query"] = args[0]
				}
				if len(args) > 1 {
					argsMap["filePattern"] = args[1]
				}
			case "RepoMap":
				if len(args) > 0 {
					argsMap["path"] = args[0]
				}
			case "MouseClick":
				if len(args) > 0 {
					argsMap["x"] = args[0]
				}
				if len(args) > 1 {
					argsMap["y"] = args[1]
				}
				if len(args) > 2 {
					argsMap["button"] = args[2]
				}
			case "MouseMove":
				if len(args) > 0 {
					argsMap["x"] = args[0]
				}
				if len(args) > 1 {
					argsMap["y"] = args[1]
				}
			case "MouseScroll":
				if len(args) > 0 {
					argsMap["direction"] = args[0]
				}
				if len(args) > 1 {
					argsMap["amount"] = args[1]
				}
			case "KeyboardType":
				if len(args) > 0 {
					argsMap["text"] = args[0]
				}
			case "KeyboardKey":
				if len(args) > 0 {
					argsMap["key"] = args[0]
				}
				if len(args) > 1 {
					argsMap["modifiers"] = args[1]
				}
			case "ScreenCapture":
				if len(args) > 0 {
					argsMap["x"] = args[0]
				}
				if len(args) > 1 {
					argsMap["y"] = args[1]
				}
				if len(args) > 2 {
					argsMap["width"] = args[2]
				}
				if len(args) > 3 {
					argsMap["height"] = args[3]
				}
				if len(args) > 4 {
					argsMap["filename"] = args[4]
				}
			case "ScreenFullCapture":
				if len(args) > 0 {
					argsMap["filename"] = args[0]
				}
			case "GetPixelColor":
				if len(args) > 0 {
					argsMap["x"] = args[0]
				}
				if len(args) > 1 {
					argsMap["y"] = args[1]
				}
			case "LaunchApplication":
				if len(args) > 0 {
					argsMap["appName"] = args[0]
				}
			case "FindWindow", "ActivateWindow", "MinimizeWindow", "MaximizeWindow":
				if len(args) > 0 {
					argsMap["title"] = args[0]
				}
			case "ClipboardCopy":
				if len(args) > 0 {
					argsMap["text"] = args[0]
				}
			case "DragDrop":
				if len(args) > 0 {
					argsMap["fromX"] = args[0]
				}
				if len(args) > 1 {
					argsMap["fromY"] = args[1]
				}
				if len(args) > 2 {
					argsMap["toX"] = args[2]
				}
				if len(args) > 3 {
					argsMap["toY"] = args[3]
				}
			case "Wait":
				if len(args) > 0 {
					argsMap["seconds"] = args[0]
				}
			case "FindImage", "ClickImage":
				if len(args) > 0 {
					argsMap["imagePath"] = args[0]
				}
			case "GetRegionContext":
				if len(args) > 0 {
					argsMap["x"] = args[0]
				}
				if len(args) > 1 {
					argsMap["y"] = args[1]
				}
				if len(args) > 2 {
					argsMap["width"] = args[2]
				}
				if len(args) > 3 {
					argsMap["height"] = args[3]
				}
			case "InteractWithApp":
				if len(args) > 0 {
					argsMap["appName"] = args[0]
				}
				if len(args) > 1 {
					argsMap["action"] = args[1]
				}
			case "SmartClick":
				if len(args) > 0 {
					argsMap["targetDescription"] = args[0]
				}
			case "TypeInActiveApp":
				if len(args) > 0 {
					argsMap["text"] = args[0]
				}
			case "OpenUrlInBrowser":
				if len(args) > 0 {
					argsMap["url"] = args[0]
				}
			case "LaunchDesktopApp":
				if len(args) > 0 {
					argsMap["appName"] = args[0]
				}
			case "AnalyzeAndPlanNextStep":
				if len(args) > 0 {
					argsMap["currentGoal"] = args[0]
				}
			case "ExecuteSequentialStep":
				if len(args) > 0 {
					argsMap["stepDescription"] = args[0]
				}
				if len(args) > 1 {
					argsMap["actionType"] = args[1]
				}
				if len(args) > 2 {
					argsMap["target"] = args[2]
				}
			case "MessageContact":
				if len(args) > 0 {
					argsMap["appName"] = args[0]
				}
				if len(args) > 1 {
					argsMap["contactName"] = args[1]
				}
				if len(args) > 2 {
					argsMap["message"] = args[2]
				}
			case "VisualTaskExecutor":
				if len(args) > 0 {
					argsMap["taskDescription"] = args[0]
				}
			}
		}

		output, err := executeWithRetry(toolName, argsMap, retryConfig)
		if err != nil {
			output = fmt.Sprintf("❌ Error: %v", err)
		}

		// Replace the original tool call with the result
		replacement := fmt.Sprintf("<tool_result>%s</tool_result>", output)
		result = strings.Replace(result, match[0], replacement, 1)
	}

	return result
}

// ExtractToolName extracts the tool name from a response string.
func ExtractToolName(response string) string {
	if strings.TrimSpace(response) == "" {
		return ""
	}

	// Try with the simplified pattern first (most common case)
	toolCallPattern := regexp.MustCompile(`<tool>\s*(\w+)`)
	match := toolCallPattern.FindStringSubmatch(response)
	if len(match) > 1 {
		return match[1]
	}

	// If no match, try with the more complex pattern
	toolCallPattern = regexp.MustCompile(`<tool>\s*(\w+)\s*\([^)]*\)\s*</tool>`)
	match = toolCallPattern.FindStringSubmatch(response)
	if len(match) > 1 {
		return match[1]
	}

	return ""
}

// truncateString is a helper to limit string length for logging
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// truncateForTracing truncates content for tracing to avoid large spans
func truncateForTracing(content string, maxLen int) string {
	if len(content) <= maxLen {
		return content
	}
	return content[:maxLen] + "... [truncated]"
}

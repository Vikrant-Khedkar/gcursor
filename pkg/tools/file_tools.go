package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ToolCall represents a function call that Claude can request
type ToolCall struct {
	Name      string            `json:"name"`
	Arguments map[string]string `json:"arguments"`
}

// FileCreateTool creates a new file with the given content
func FileCreateTool(path, content string) (string, error) {
	// Create any necessary directories
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %v", err)
	}

	// Check if file already exists
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("file already exists at %s", path)
	}

	// Write the content to the file
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %v", err)
	}

	return fmt.Sprintf("File created successfully at %s", path), nil
}

// FileEditTool edits an existing file
func FileEditTool(path string, content string) (string, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist at %s", path)
	}

	// Write the content to the file
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %v", err)
	}

	return fmt.Sprintf("File edited successfully at %s", path), nil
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

// FileListTool lists files in a directory
func FileListTool(dir string) (string, error) {
	// Check if directory exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return "", fmt.Errorf("directory does not exist at %s", dir)
	}

	// List files in the directory
	files, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("failed to read directory: %v", err)
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Files in %s:\n", dir))
	for _, file := range files {
		result.WriteString(file.Name())
		result.WriteString("\n")
	}

	return result.String(), nil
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
func executeWithRetry(toolName string, args []string, config RetryConfig) (string, error) {
	var lastErr error
	waitTime := config.InitialWait

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		var output string
		var err error

		switch toolName {
		case "FileCreate":
			if len(args) >= 2 {
				output, err = FileCreateTool(args[0], args[1])
			} else {
				return "Error: FileCreate requires path and content arguments", nil
			}
		case "FileEdit":
			if len(args) >= 2 {
				output, err = FileEditTool(args[0], args[1])
			} else {
				return "Error: FileEdit requires path and content arguments", nil
			}
		case "FileRead":
			if len(args) >= 1 {
				output, err = FileReadTool(args[0])
			} else {
				return "Error: FileRead requires path argument", nil
			}
		case "FileDelete":
			if len(args) >= 1 {
				output, err = FileDeleteTool(args[0])
			} else {
				return "Error: FileDelete requires path argument", nil
			}
		case "FileList":
			if len(args) >= 1 {
				output, err = FileListTool(args[0])
			} else {
				return "Error: FileList requires directory path argument", nil
			}
		default:
			return fmt.Sprintf("Error: Unknown tool '%s'", toolName), nil
		}

		if err == nil {
			return output, nil
		}

		lastErr = err
		if attempt < config.MaxRetries {
			// Sleep with exponential backoff
			time.Sleep(waitTime)
			waitTime = time.Duration(float64(waitTime) * 1.5)
			if waitTime > config.MaxWait {
				waitTime = config.MaxWait
			}
		}
	}

	return "", fmt.Errorf("failed after %d retries: %v", config.MaxRetries, lastErr)
}

// DetectAndExecuteToolCalls parses Claude's response for tool calls and executes them
func DetectAndExecuteToolCalls(response string) string {
	// Define regex patterns for tool calls
	toolCallPattern := regexp.MustCompile(`<tool>(\w+)\(([\s\S]*?)\)</tool>`)
	// Define pattern for structured XML-like output format
	structuredOutputPattern := regexp.MustCompile(`<response>[\s\S]*?</response>`)

	// Initialize retry configuration
	retryConfig := DefaultRetryConfig()

	// Check if the response is in the new structured format
	if structuredOutputPattern.MatchString(response) {
		// Extract tool calls from the structured format
		toolCallRegex := regexp.MustCompile(`<toolcall>[\s\S]*?<toolid>(\w+)</toolid>[\s\S]*?<toolargs>([\s\S]*?)</toolargs>[\s\S]*?</toolcall>`)
		matches := toolCallRegex.FindAllStringSubmatch(response, -1)

		if len(matches) == 0 {
			// No tool calls found, return the original response
			return response
		}

		// Process each tool call
		replacements := make(map[string]string)
		for _, match := range matches {
			toolName := match[1]
			args := ParseToolCallArgs(match[2])

			// Execute the tool function with retry mechanism
			output, err := executeWithRetry(toolName, args, retryConfig)
			if err != nil {
				output = fmt.Sprintf("Error executing %s: %v", toolName, err)
			}

			replacements[match[0]] = fmt.Sprintf("<tool_result>%s</tool_result>", output)
		}

		result := response
		for original, replacement := range replacements {
			result = strings.Replace(result, original, replacement, -1)
		}

		return result
	}

	// Handle old format tool calls
	matches := toolCallPattern.FindAllStringSubmatch(response, -1)
	if len(matches) == 0 {
		// No tool calls found, return the original response
		return response
	}

	// Process each tool call
	replacements := make(map[string]string)
	for _, match := range matches {
		toolName := match[1]
		args := ParseToolCallArgs(match[2])

		// Execute the tool function with retry mechanism
		output, err := executeWithRetry(toolName, args, retryConfig)
		if err != nil {
			output = fmt.Sprintf("Error executing %s: %v", toolName, err)
		}

		replacements[match[0]] = fmt.Sprintf("<tool_result>%s</tool_result>", output)
	}

	result := response
	for original, replacement := range replacements {
		result = strings.Replace(result, original, replacement, -1)
	}

	return result
}

// ExtractToolName extracts the tool name from a response string.
func ExtractToolName(response string) string {
	toolCallPattern := regexp.MustCompile(`<tool>(\w+)\((?:[\s\S]*?)\)</tool>`)
	match := toolCallPattern.FindStringSubmatch(response)
	if len(match) > 1 {
		return match[1]
	}
	return ""
}

package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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

func FileEditCodeTool(path string, content string, lineNumber int) (string, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist at %s", path)
	}

	// Read the file content
	fileContent, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	// Split the content into lines
	lines := strings.Split(string(fileContent), "\n")

	// Insert the new content at the specified line number
	lines = append(lines[:lineNumber-1], append([]string{content}, lines[lineNumber-1:]...)...)

	// Join the lines back into a single string
	newContent := strings.Join(lines, "\n")

	// Write the new content to the file
	if err := os.WriteFile(path, []byte(newContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %v", err)
	}

	return fmt.Sprintf("File edited successfully at %s with new code at line %d", path, lineNumber), nil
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

	// Special handling for file operations - first comma separates path from content
	if len(args) >= 1 && strings.Contains(argString, ",") {
		// Split at first comma only
		parts := strings.SplitN(argString, ",", 2)
		if len(parts) == 2 {
			// For file content, keep everything after first comma as-is
			return []string{strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])}
		}
	}

	// Return parsed args
	return args
}

// ExtractToolCallsAndResponses extracts tool calls and responses from Claude's output
func ExtractToolCallsAndResponses(response string) (string, string, bool) {
	// Define regex patterns for tool calls and tool results
	toolCallPattern := regexp.MustCompile(`<tool>(\w+)\((([\s\S]*?))\)</tool>`)
	toolResultPattern := regexp.MustCompile(`<tool_result>([\s\S]*?)</tool_result>`)

	// Find all tool calls and results
	toolCallMatches := toolCallPattern.FindAllString(response, -1)
	toolResultMatches := toolResultPattern.FindAllString(response, -1)

	// Check if any tool calls were found
	if len(toolCallMatches) == 0 {
		return "", "", false
	}

	// Join all tool calls into a single string
	toolCalls := strings.Join(toolCallMatches, "\n")

	// Join all tool results into a single string
	toolResponses := strings.Join(toolResultMatches, "\n")

	return toolCalls, toolResponses, true
}

// DetectAndExecuteToolCalls parses Claude's response for tool calls and executes them
func DetectAndExecuteToolCalls(response string) string {
	// Define regex patterns for tool calls - use a more robust pattern that can handle nested content
	toolCallPattern := regexp.MustCompile(`<tool>(\w+)\(([\s\S]*?)\)</tool>`)

	// Find all tool calls in the response
	matches := toolCallPattern.FindAllStringSubmatch(response, -1)
	if len(matches) == 0 {
		// No tool calls found, return the original response
		return response
	}

	// Process each tool call
	result := response
	for _, match := range matches {
		toolName := match[1]
		args := ParseToolCallArgs(match[2])

		// Execute the appropriate tool function
		var output string
		var err error

		switch toolName {
		case "FileCreate":
			if len(args) >= 2 {
				// Extract the exact file path and content from args
				filePath := args[0]
				fileContent := args[1]

				// For quoted paths, remove the quotes
				if strings.HasPrefix(filePath, "\"") && strings.HasSuffix(filePath, "\"") {
					filePath = filePath[1 : len(filePath)-1]
				}

				output, err = FileCreateTool(filePath, fileContent)
			} else {
				output = "Error: FileCreate requires path and content arguments"
			}
		case "FileEdit":
			if len(args) >= 2 {
				// Extract the exact file path and content from args
				filePath := args[0]
				fileContent := args[1]

				// For quoted paths, remove the quotes
				if strings.HasPrefix(filePath, "\"") && strings.HasSuffix(filePath, "\"") {
					filePath = filePath[1 : len(filePath)-1]
				}

				output, err = FileEditTool(filePath, fileContent)
			} else {
				output = "Error: FileEdit requires path and content arguments"
			}
		case "FileRead":
			if len(args) >= 1 {
				output, err = FileReadTool(args[0])
			} else {
				output = "Error: FileRead requires path argument"
			}
		case "FileDelete":
			if len(args) >= 1 {
				output, err = FileDeleteTool(args[0])
			} else {
				output = "Error: FileDelete requires path argument"
			}
		case "FileList":
			if len(args) >= 1 {
				output, err = FileListTool(args[0])
			} else {
				output = "Error: FileList requires directory path argument"
			}
		default:
			output = fmt.Sprintf("Error: Unknown tool '%s'", toolName)
		}

		if err != nil {
			output = fmt.Sprintf("Error executing %s: %v", toolName, err)
		}

		// Replace the tool call with the output
		result = strings.Replace(result, match[0], fmt.Sprintf("<tool_result>%s</tool_result>", output), 1)
	}

	return result
}

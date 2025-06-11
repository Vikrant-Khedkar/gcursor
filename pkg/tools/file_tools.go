package tools

import (
	"encoding/json"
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

// Memory represents a single memory entry
type Memory struct {
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	CreatedAt   time.Time `json:"created_at"`
	LastUpdated time.Time `json:"last_updated"`
}

// MemoryStore represents the structure of the memory storage file
type MemoryStore struct {
	Memories []Memory `json:"memories"`
}

// MemoryStoreTool stores or updates information in the long-term memory file
func MemoryStoreTool(key, value string) (string, error) {
	// Define the path for the memory file
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %v", err)
	}
	configDir := filepath.Join(homeDir, ".gcursor")
	memoryFilePath := filepath.Join(configDir, "longtermmemory.json")

	// Ensure the config directory exists
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %v", err)
	}

	// Initialize or load the memory store
	memoryStore := MemoryStore{
		Memories: []Memory{},
	}

	// Check if the memory file exists
	if _, err := os.Stat(memoryFilePath); err == nil {
		// File exists, read its content
		content, err := os.ReadFile(memoryFilePath)
		if err != nil {
			return "", fmt.Errorf("failed to read memory file: %v", err)
		}

		// Unmarshal the content
		if len(content) > 0 {
			if err := json.Unmarshal(content, &memoryStore); err != nil {
				return "", fmt.Errorf("failed to parse memory file: %v", err)
			}
		}
	}

	// Check if the key already exists
	found := false
	for i, memory := range memoryStore.Memories {
		if memory.Key == key {
			// Update the existing memory
			memoryStore.Memories[i].Value = value
			memoryStore.Memories[i].LastUpdated = time.Now()
			found = true
			break
		}
	}

	// If the key doesn't exist, add a new memory
	if !found {
		now := time.Now()
		memoryStore.Memories = append(memoryStore.Memories, Memory{
			Key:         key,
			Value:       value,
			CreatedAt:   now,
			LastUpdated: now,
		})
	}

	// Add debug output to help diagnose issues
	fmt.Printf("DEBUG: Memory operation - Key: '%s', Value: '%s', Found: %v\n", key, value, found)
	fmt.Printf("DEBUG: Current memory store contents: %+v\n", memoryStore)

	// Marshal the memory store
	content, err := json.MarshalIndent(memoryStore, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal memory store: %v", err)
	}

	// Write the content to the file - use sync.WriteFile for reliability
	if err := os.WriteFile(memoryFilePath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write memory file: %v", err)
	}
	
	// Debug output after write
	fmt.Printf("DEBUG: Memory file written to: %s\n", memoryFilePath)

	if found {
		return fmt.Sprintf("Memory updated: %s = %s", key, value), nil
	}
	return fmt.Sprintf("Memory stored: %s = %s", key, value), nil
}

// MemoryRetrieveTool retrieves information from the long-term memory file
func MemoryRetrieveTool(key string) (string, error) {
	// Define the path for the memory file
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %v", err)
	}
	configDir := filepath.Join(homeDir, ".gcursor")
	memoryFilePath := filepath.Join(configDir, "longtermmemory.json")

	// Check if the memory file exists
	if _, err := os.Stat(memoryFilePath); os.IsNotExist(err) {
		return "", fmt.Errorf("memory file does not exist")
	}

	// Read the memory file
	content, err := os.ReadFile(memoryFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to read memory file: %v", err)
	}

	// Unmarshal the content
	var memoryStore MemoryStore
	if err := json.Unmarshal(content, &memoryStore); err != nil {
		return "", fmt.Errorf("failed to parse memory file: %v", err)
	}

	// Look for the key
	for _, memory := range memoryStore.Memories {
		if memory.Key == key {
			return memory.Value, nil
		}
	}

	return "", fmt.Errorf("memory with key '%s' not found", key)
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
	toolCallPattern := regexp.MustCompile(`<tool>(\w+)\((([\s\S]*?))\)</tool>`)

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
		case "MemoryStore":
			// Direct approach - grab the full input string from match[2]
			fullInput := match[2]
			
			// Check if it might have multiple entries
			if strings.Contains(fullInput, "=") {
				// For debugging
				fmt.Printf("DEBUG: Processing MemoryStore with full input: %s\n", fullInput)
				
				// Parse for entries in format "key = value"
				lines := strings.Split(fullInput, "\n")
				var successResults []string
				
				// Process each line that might contain a key=value pair
				for _, line := range lines {
					line = strings.TrimSpace(line)
					if line == "" || !strings.Contains(line, "=") {
						continue
					}
					
					// Try to extract key and value
					parts := strings.SplitN(line, "=", 2)
					if len(parts) == 2 {
						k := strings.TrimSpace(parts[0])
						v := strings.TrimSpace(parts[1])
						
						// Remove quotes if present
						if strings.HasPrefix(v, "\"") && strings.HasSuffix(v, "\"") {
							v = v[1 : len(v)-1]
						}
						
						// Store this key-value pair directly
						fmt.Printf("DEBUG: Storing memory pair: %s = %s\n", k, v)
						result, err := MemoryStoreTool(k, v)
						if err != nil {
							successResults = append(successResults, fmt.Sprintf("Error storing %s: %v", k, err))
						} else {
							successResults = append(successResults, result)
						}
					}
				}
				
				if len(successResults) > 0 {
					output = "Memory updated:\n" + strings.Join(successResults, "\n")
				} else {
					output = "Error: Failed to parse memory key-value pairs"
				}
			} else if len(args) >= 2 {
				// Simple key-value case
				key := args[0]
				value := args[1]
				
				// Clean up inputs
				key = strings.TrimSpace(key)
				value = strings.TrimSpace(value)
				
				// Remove quotes if present
				if strings.HasPrefix(key, "\"") && strings.HasSuffix(key, "\"") {
					key = key[1 : len(key)-1]
				}
				if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
					value = value[1 : len(value)-1]
				}
				
				fmt.Printf("DEBUG: Storing single memory: %s = %s\n", key, value)
				output, err = MemoryStoreTool(key, value)
			} else {
				output = "Error: MemoryStore requires key and value arguments"
			}
		case "MemoryRetrieve":
			if len(args) >= 1 {
				// Extract the key
				key := args[0]
				
				// Remove quotes if present
				if strings.HasPrefix(key, "\"") && strings.HasSuffix(key, "\"") {
					key = key[1 : len(key)-1]
				}
				
				output, err = MemoryRetrieveTool(key)
			} else {
				output = "Error: MemoryRetrieve requires key argument"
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

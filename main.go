package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	configDirName       = ".gcursor"
	apiKeyFile          = "apikey.txt"
	systemPromptFile    = "system_prompt.txt"
	anthropicAPI        = "https://api.anthropic.com/v1/messages"
	model               = "claude-3-haiku-20240307"
	defaultSystemPrompt = `Reply to best help the user. You have access to the following file manipulation tools that you can use:  

1. <tool>FileCreate(path, content)</tool> - Creates a new file at the specified path with the given content. 
2. <tool>FileEdit(path, content)</tool> - Edits an existing file at the specified path with the given content. 
3. <tool>FileRead(path)</tool> - Reads the content of a file at the specified path. 
4. <tool>FileDelete(path)</tool> - Deletes a file at the specified path. 
5. <tool>FileList(directory)</tool> - Lists all files in the specified directory. 

To use these tools, include the tool call in your response using the format shown above. The system will execute the tool call and replace it with the result. For example, if you write <tool>FileRead(/path/to/file.txt)</tool> in your response, it will be replaced with the content of that file.`
)

// Request structure for Anthropic API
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

// Response structure for Anthropic API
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

// ToolCall represents a function call that Claude can request
type ToolCall struct {
	Name      string            `json:"name"`
	Arguments map[string]string `json:"arguments"`
}

// Root command
var rootCmd = &cobra.Command{
	Use:   "gcursor",
	Short: "A global CLI for Gcursor",
	Long:  `gcursor is a command line tool that allows you to interact with Gcursor from anywhere in your terminal.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) > 0 {
			// If arguments are provided directly to gcursor, treat them as a prompt
			prompt := strings.Join(args, " ")
			apiKey := getAPIKey()
			if apiKey == "" {
				fmt.Println("API key not found. Please set your API key first with 'gcursor config'.")
				os.Exit(1)
			}
			sendPromptToClaude(prompt, apiKey)
		} else {
			// If no arguments, show help
			cmd.Help()
		}
	},
}

// Start command
var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the gcursor session",
	Long:  `Start a new session to interact with Gcursor using the 'gg' prefix.`,
	Run: func(cmd *cobra.Command, args []string) {
		apiKey := getAPIKey()
		if apiKey == "" {
			fmt.Println("API key not found. Please set your API key first.")
			os.Exit(1)
		}

		fmt.Println("🚀 gcursor started! Use 'gg <prompt>' to interact with Gcursor.")
		fmt.Println("Type 'exit' to quit.")

		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("> ")
			if !scanner.Scan() {
				break
			}

			input := scanner.Text()
			if input == "exit" {
				fmt.Println("Goodbye! 👋")
				break
			}

			if strings.HasPrefix(input, "gg ") {
				prompt := strings.TrimPrefix(input, "gg ")
				if prompt == "" {
					fmt.Println("Please provide a prompt after 'gg'")
					continue
				}
				sendPromptToClaude(prompt, apiKey)
			}
		}
	},
}

// Set API key command
var setAPIKeyCmd = &cobra.Command{
	Use:   "config",
	Short: "Configure gcursor settings",
	Long:  `Configure gcursor settings, such as API key.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Print("Enter your Anthropic API key: ")
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		apiKey := scanner.Text()

		if apiKey == "" {
			fmt.Println("API key cannot be empty.")
			return
		}

		saveAPIKey(apiKey)
		fmt.Println("API key saved successfully!")
	},
}

// Set system prompt command
var setSystemPromptCmd = &cobra.Command{
	Use:   "system",
	Short: "Set the system prompt for Claude",
	Long:  `Set the system prompt that will be sent with every request to Claude.`,
	Run: func(cmd *cobra.Command, args []string) {
		currentPrompt := getSystemPrompt()
		if currentPrompt != "" {
			fmt.Printf("Current system prompt: %s\n\n", currentPrompt)
		}

		fmt.Println("Enter new system prompt (or press Enter to use the default):\nType on multiple lines. When done, press Ctrl+D (Unix) or Ctrl+Z followed by Enter (Windows)")

		var promptBuilder strings.Builder
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			promptBuilder.WriteString(scanner.Text())
			promptBuilder.WriteString("\n")
		}

		systemPrompt := strings.TrimSpace(promptBuilder.String())
		if systemPrompt == "" {
			systemPrompt = defaultSystemPrompt
			fmt.Println("Using default system prompt.")
		}

		saveSystemPrompt(systemPrompt)
		fmt.Println("System prompt saved successfully!")
	},
}

// Command for the 'gg' alias to process a single prompt
var ggCmd = &cobra.Command{
	Use:   "gg [prompt]",
	Short: "Process a single prompt with Claude",
	Long:  `Process a single prompt with Claude and return the response.`,
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		apiKey := getAPIKey()
		if apiKey == "" {
			fmt.Println("API key not found. Please set your API key first with 'gcursor config'.")
			os.Exit(1)
		}
		prompt := strings.Join(args, " ")
		sendPromptToClaude(prompt, apiKey)
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(setAPIKeyCmd)
	rootCmd.AddCommand(setSystemPromptCmd)
	rootCmd.AddCommand(ggCmd)

	// Add an install command for creating the gg symlink
	var installCmd = &cobra.Command{
		Use:   "install",
		Short: "Install gcursor globally",
		Long:  `Install gcursor globally and create the 'gg' alias for direct access.`,
		Run: func(cmd *cobra.Command, args []string) {
			err := installGlobal()
			if err != nil {
				fmt.Printf("Error installing globally: %s\n", err)
				os.Exit(1)
			}
			fmt.Println("Installed globally! You can now use 'gcursor' and 'gg' commands.")
		},
	}
	rootCmd.AddCommand(installCmd)
}

func main() {
	// Check if the program is being called as 'gg'
	execPath, _ := os.Executable()
	execName := filepath.Base(execPath)

	// Also check the first argument which is the program name
	progName := filepath.Base(os.Args[0])

	if execName == "gg" || progName == "gg" {
		// Being called as 'gg', handle arguments as prompt
		if len(os.Args) < 2 {
			fmt.Println("Usage: gg <prompt>")
			os.Exit(1)
		}

		// Join all arguments as the prompt
		prompt := strings.Join(os.Args[1:], " ")

		// Get API key
		apiKey := getAPIKey()
		if apiKey == "" {
			fmt.Println("API key not found. Please set your API key first with 'gcursor config'.")
			os.Exit(1)
		}

		// Send prompt to Claude
		sendPromptToClaude(prompt, apiKey)
	} else {
		// Called as gcursor, use normal command structure
		if err := rootCmd.Execute(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}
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

// parseToolCallArgs parses arguments from a tool call string with better handling for quoted content
func parseToolCallArgs(argString string) []string {
	// This is a simplified parser for demonstration
	// In a real implementation, you might want to use a more robust parser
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

// detectAndExecuteToolCalls parses Claude's response for tool calls and executes them
func detectAndExecuteToolCalls(response string) string {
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
		args := parseToolCallArgs(match[2])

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

// Send prompt to Claude API
func sendPromptToClaude(prompt string, apiKey string) {
	systemPrompt := getSystemPrompt()
	if systemPrompt == "" {
		systemPrompt = defaultSystemPrompt
	}

	request := AnthropicRequest{
		Model:     model,
		MaxTokens: 4096,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.7,
		System:      systemPrompt,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		fmt.Printf("Error marshalling request: %s\n", err)
		return
	}

	req, err := http.NewRequest("POST", anthropicAPI, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error creating request: %s\n", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error sending request: %s\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %s\n", err)
		return
	}

	if resp.StatusCode != 200 {
		fmt.Printf("Error from API (status %d): %s\n", resp.StatusCode, string(body))
		return
	}

	var response AnthropicResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Printf("Error unmarshalling response: %s\n", err)
		return
	}

	// Print Claude's response
	fmt.Println()
	fmt.Println("🤖 Claude:")
	for _, block := range response.Content {
		if block.Type == "text" {
			// Process the response for tool calls
			processedResponse := detectAndExecuteToolCalls(block.Text)
			fmt.Println(processedResponse)
		}
	}
	fmt.Println()
	fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n",
		response.Usage.InputTokens,
		response.Usage.OutputTokens)
}

// Get the API key from the local configuration
func getAPIKey() string {
	configDir, err := getConfigDir()
	if err != nil {
		return ""
	}

	apiKeyPath := filepath.Join(configDir, apiKeyFile)
	data, err := os.ReadFile(apiKeyPath)
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(data))
}

// Save the API key to the local configuration
func saveAPIKey(apiKey string) {
	configDir, err := getConfigDir()
	if err != nil {
		fmt.Printf("Error creating config directory: %s\n", err)
		return
	}

	apiKeyPath := filepath.Join(configDir, apiKeyFile)
	err = os.WriteFile(apiKeyPath, []byte(apiKey), 0600)
	if err != nil {
		fmt.Printf("Error saving API key: %s\n", err)
	}
}

// Get the system prompt from the local configuration
func getSystemPrompt() string {
	configDir, err := getConfigDir()
	if err != nil {
		return ""
	}

	systemPromptPath := filepath.Join(configDir, systemPromptFile)
	data, err := os.ReadFile(systemPromptPath)
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(data))
}

// Save the system prompt to the local configuration
func saveSystemPrompt(systemPrompt string) {
	configDir, err := getConfigDir()
	if err != nil {
		fmt.Printf("Error creating config directory: %s\n", err)
		return
	}

	systemPromptPath := filepath.Join(configDir, systemPromptFile)
	err = os.WriteFile(systemPromptPath, []byte(systemPrompt), 0600)
	if err != nil {
		fmt.Printf("Error saving system prompt: %s\n", err)
	}
}

// Get or create the configuration directory
func getConfigDir() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(usr.HomeDir, configDirName)
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		err = os.MkdirAll(configDir, 0755)
		if err != nil {
			return "", err
		}
	}

	return configDir, nil
}

// Install global binary
func installGlobal() error {
	// Get the current executable path
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	// Create symbolic link in /usr/local/bin for gcursor using sudo
	fmt.Println("Creating symlinks in /usr/local/bin (requires admin privileges)...")

	// Use sudo for both commands
	cmdGcursor := exec.Command("sudo", "ln", "-sf", exePath, "/usr/local/bin/gcursor")
	cmdGcursor.Stdout = os.Stdout
	cmdGcursor.Stderr = os.Stderr
	cmdGcursor.Stdin = os.Stdin // Allow password prompt
	if err := cmdGcursor.Run(); err != nil {
		return err
	}

	// Create symbolic link in /usr/local/bin for gg
	cmdGg := exec.Command("sudo", "ln", "-sf", exePath, "/usr/local/bin/gg")
	cmdGg.Stdout = os.Stdout
	cmdGg.Stderr = os.Stderr
	cmdGg.Stdin = os.Stdin // Allow password prompt
	return cmdGg.Run()
}

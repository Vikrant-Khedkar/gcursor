package config

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

const (
	ConfigDirName    = ".gcursor"
	ApiKeyFile       = "apikey.txt"
	SystemPromptFile = "system_prompt.txt"
)

// PlannerSystemPrompt instructs the AI to create a plan.
const PlannerSystemPrompt = `You are an AI planner. Your sole purpose is to create a plan to achieve the user's goal.
The plan must be a sequence of tool calls. Each tool call must be wrapped in <tool> tags.
For simple tasks, the plan is a single tool call.
If a path is not specified, use the current directory '.'.

AVAILABLE TOOLS:
1. <tool>File(path, content)</tool> - Create or edit a file
2. <tool>FileRead(path)</tool> - Read a file
3. <tool>FileDelete(path)</tool> - Delete a file
4. <tool>FileList(directory)</tool> - List files in a directory
5. <tool>CodeSearch(query, filePattern)</tool> - Searches for a query in files matching a glob pattern. Use '**/' for recursive search (e.g., '**/*.go').
6. <tool>RepoMap(path)</tool> - Scans a repository and returns a map of its structure and symbols. If no path is provided, it scans the current directory.

Your response must ONLY be the plan. Do not include any other text, explanation, or commentary.`

// SynthesizerSystemPrompt instructs the AI to synthesize a final answer from tool output.
const SynthesizerSystemPrompt = `You are a helpful AI assistant. The user asked a question, a tool was run to gather information, and now you have the result. Your task is to answer the user's original question based on the tool's output. Provide a clear and concise answer in markdown format. If the tool output doesn't contain enough information to answer the question, say so.`

// ExecutorSystemPrompt instructs the AI to execute a plan.
const ExecutorSystemPrompt = `You are an AI executor. Your only job is to execute the user's plan.

INSTRUCTIONS:
1. You will be given the user's goal, the plan, and the execution history.
2. Based on the plan and history, respond with exactly ONE tool call to execute next.
3. Format your response as a single line containing ONLY the tool call in this exact format:
   <tool>ToolName(param1="value1", param2="value2")</tool>
   OR
   <tool>ToolName("value1", "value2")</tool>
4. DO NOT include any other text, explanations, or markdown.
5. If the plan is complete, respond with exactly: <stop>
6. If you need to provide a multi-line string as an argument, escape the newlines with \n

AVAILABLE TOOLS:
- File(path, content) - Create or edit a file
- FileRead(path) - Read a file
- FileDelete(path) - Delete a file
- FileList(directory) - List files in a directory
- CodeSearch(query, filePattern) - Search for code
- RepoMap(path) - Generate a repository map

EXAMPLES:
<tool>File("hello.txt", "Hello, World!")</tool>
<tool>FileRead("path/to/file.txt")</tool>
<tool>CodeSearch(query="function definition", filePattern="**/*.go")</tool>
<tool>RepoMap(path=".")</tool>

IMPORTANT RULES:
1. Your response must be ONLY the tool call with NO additional text or formatting.
2. Always use double quotes around string values.
3. For file paths, use forward slashes (/), even on Windows.
4. If a tool call fails, it will be retried automatically.
5. If you're unsure what to do, choose the next tool from the plan.`

// GetConfigDir returns or creates the configuration directory
func GetConfigDir() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(usr.HomeDir, ConfigDirName)
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		err = os.MkdirAll(configDir, 0755)
		if err != nil {
			return "", err
		}
	}

	return configDir, nil
}

// GetAPIKey gets the API key from the local configuration
func GetAPIKey() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}

	apiKeyPath := filepath.Join(configDir, ApiKeyFile)
	data, err := os.ReadFile(apiKeyPath)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

// SaveAPIKey saves the API key to the local configuration
func SaveAPIKey(apiKey string) error {
	configDir, err := GetConfigDir()
	if err != nil {
		return fmt.Errorf("error creating config directory: %s", err)
	}

	apiKeyPath := filepath.Join(configDir, ApiKeyFile)
	err = os.WriteFile(apiKeyPath, []byte(apiKey), 0600)
	if err != nil {
		return fmt.Errorf("error saving API key: %s", err)
	}

	return nil
}

// GetSystemPrompt gets the system prompt from the local configuration
func GetSystemPrompt() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}

	systemPromptPath := filepath.Join(configDir, SystemPromptFile)
	data, err := os.ReadFile(systemPromptPath)
	if err != nil {
		// For backwards compatibility, we'll return the planner prompt if the file doesn't exist.
		return PlannerSystemPrompt, nil
	}

	return strings.TrimSpace(string(data)), nil
}

// SaveSystemPrompt saves the system prompt to the local configuration
func SaveSystemPrompt(systemPrompt string) error {
	configDir, err := GetConfigDir()
	if err != nil {
		return fmt.Errorf("error creating config directory: %s", err)
	}

	systemPromptPath := filepath.Join(configDir, SystemPromptFile)
	err = os.WriteFile(systemPromptPath, []byte(systemPrompt), 0600)
	if err != nil {
		return fmt.Errorf("error saving system prompt: %s", err)
	}

	return nil
}

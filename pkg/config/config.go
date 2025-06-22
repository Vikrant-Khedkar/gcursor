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
1. <tool>FileCreate(path, content)</tool>
2. <tool>FileEdit(path, content)</tool>
3. <tool>FileRead(path)</tool>
4. <tool>FileDelete(path)</tool>
5. <tool>FileList(directory)</tool>
6. <tool>CodeSearch(query, filePattern)</tool> - Searches for a query in files matching a glob pattern. Use '**/' for recursive search (e.g., '**/*.go').
7. <tool>RepoMap(path)</tool> - Scans a repository and returns a map of its structure and symbols. If no path is provided, it scans the current directory.

Your response must ONLY be the plan. Do not include any other text, explanation, or commentary.`

// SynthesizerSystemPrompt instructs the AI to synthesize a final answer from tool output.
const SynthesizerSystemPrompt = `You are a helpful AI assistant. The user asked a question, a tool was run to gather information, and now you have the result. Your task is to answer the user's original question based on the tool's output. Provide a clear and concise answer in markdown format. If the tool output doesn't contain enough information to answer the question, say so.`

// ExecutorSystemPrompt instructs the AI to execute a plan.
const ExecutorSystemPrompt = `You are an AI executor. Your only job is to execute the user's plan.
You will be given the user's goal, the plan, and the execution history.
Based on the plan and history, respond with the *next single tool call* to execute.
If no steps have been executed, this will be the first tool call in the plan.
DO NOT add any commentary. Your response must ONLY be the tool call.	

If the plan is complete, respond with "<stop>" and a final summary.`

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

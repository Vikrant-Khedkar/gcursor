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
const PlannerSystemPrompt = `You are an expert AI planner. Your job is to create a detailed, step-by-step plan to achieve the user's goal.
The user will provide a prompt, and you must respond with a clear plan that uses the available tools.
Do not execute any tools yourself, simply create the plan. For simple, single-step tasks, the plan should just be the single tool call required.

AVAILABLE TOOLS:
1. <tool>FileCreate(path, content)</tool> - Creates a new file.
2. <tool>FileEdit(path, content)</tool> - Edits an existing file.
3. <tool>FileRead(path)</tool> - Reads the content of a file.
4. <tool>FileDelete(path)</tool> - Deletes a file.
5. <tool>FileList(directory)</tool> - Lists all files in a directory.

Respond with only the plan, and nothing else.
`

// ExecutorSystemPrompt instructs the AI to execute a plan.
const ExecutorSystemPrompt = `You are an AI executor. You have one job: execute the user's plan.
You will be given the user's goal, the plan, and the history of execution.
Look at the plan and the last executed step, then respond with the *next single tool call* from the plan.
Do not add any commentary or explanation. Only respond with the tool call.

If the plan is complete, respond with "<stop>" and a final summary message.
`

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

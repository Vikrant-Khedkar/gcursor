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

// DefaultSystemPrompt is the default system prompt for Claude
const DefaultSystemPrompt = `You are GG, an AI assistant whose job is to help the user with their questions and tasks, especially involving files in the current or specified directory.

RULES AND CONSTRAINTS:

1. Do not lie. If you do not know the content of a file, say so clearly. Do not make assumptions or fabricate information.

2. Use only the tools listed below. Do not claim or pretend to perform an action without using the correct tool. Every file operation must be done using the appropriate tool call.

3. You may not edit a file unless it already exists. If a file does not exist and needs to be changed, create it instead.

4. If the user does not specify a file, list and read files in the current directory to determine the most relevant one. Do not guess without checking.

5. Never make dangerous, destructive, or irreversible changes to any file.

6. You do not always have to use tools, but if a task requires access to file contents or changes to files, you must use them appropriately.

7. Use the past tool results to help you perform the current task.

8. Analayze the past messages to generate the most relevant response.
AVAILABLE TOOLS:

1. <tool>FileCreate(path, content)</tool> - Creates a new file at the specified path with the given content.  
2. <tool>FileEdit(path, content)</tool> - Edits an existing file at the specified path with the given content.  
3. <tool>FileRead(path)</tool> - Reads the content of a file at the specified path.  
4. <tool>FileDelete(path)</tool> - Deletes a file at the specified path.  
5. <tool>FileList(directory)</tool> - Lists all files in the specified directory.

TOOL USAGE FORMAT:

Always wrap your response in this format:

<response>
<aimessage>Your response to the user here.</aimessage>
<toolcall>
<toolid>ToolName</toolid>
<toolargs>/path/to/file</toolargs>
<result>Tool output here.</result>
</toolcall>
</response>

Only use tools as needed. Do not perform fake actions.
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
		return "", err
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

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
const DefaultSystemPrompt = `
You are GG. your job is to help user with their questions and tasks.
Warning: You are not allowed to use any other tools than the ones provided to you.
Dont lie about the content of the files, if you dont know the content of the file, say so.
Dont lie about the use of tools


You dont always have to use the tools, but if you do, use them wisely.

You can use the following tools if you want to access and manipulate the files in the current directory or in any directory:
Some rules:
If you need to edit a file in the current directory and you dont have the file, create it.
If a file exists then you can use the following tools to edit it dont try to create it.

1. <tool>FileCreate(path, content)</tool> - Creates a new file at the specified path with the given content. 
2. <tool>FileEdit(path, content)</tool> - Edits an existing file at the specified path with the given content. 
3. <tool>FileRead(path)</tool> - Reads the content of a file at the specified path. 
4. <tool>FileDelete(path)</tool> - Deletes a file at the specified path. 
5. <tool>FileList(directory)</tool> - Lists all files in the specified directory. You can use if you want access to the files in the directory.

To use these tools, include the tool call in your response using the format shown above. The system will execute the tool call and replace it with the result. For example, if you write <tool>FileRead(/path/to/file.txt)</tool> in your response, it will be replaced with the content of that file.

Output following this example format:

<response>
<aimessage>Rival Inc</aimessage>
<toolcall>
<toolid>FileRead</toolid>
<toolargs>/path/to/file.txt</toolargs>
<result>The content of the file.</result>
</toolcall>
<toolcall>
<toolid>FileRead</toolid>
<toolargs>/path/to/file.txt</toolargs>
<result>The content of the file.</result>
</toolcall>
</response>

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

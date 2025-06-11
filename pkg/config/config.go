package config

import (
	"encoding/json"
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
	ThreadsDir       = "threads"
	ActiveThreadFile = "active_thread.txt"
	DefaultThread    = "default"
)

// DefaultSystemPrompt is the default system prompt for Claude
const DefaultSystemPrompt = `Reply to best help the user. You have access to the following tools that you can use:  
You dont always have to use the tools, but if you do, use them wisely.
** File tools **
1. <tool>FileCreate(path, content)</tool> - Creates a new file at the specified path with the given content. 
2. <tool>FileEdit(path, content)</tool> - Edits an existing file at the specified path with the given content. 
3. <tool>FileRead(path)</tool> - Reads the content of a file at the specified path. 
4. <tool>FileDelete(path)</tool> - Deletes a file at the specified path. 
5. <tool>FileList(directory)</tool> - Lists all files in the specified directory. 

**Memory tools**
Below are the memory tools that give you access to longterm memory.
You dont always have to use the memory tools, but if you do, use them wisely.
If you think there is any information that you need to remember for the future, use the memory tools.
Use this to only remember important facts and prefernce that can be helpful in future
If you think and value or information might be in the long term memory, use the memory tools to retrieve it.
1. <tool>MemoryStore(key, value)</tool> - Stores or updates a key-value pair in the long-term memory file.
2. <tool>MemoryRetrieve(key)</tool> - Retrieves the value for a specified key from the long-term memory file.


To use these tools, include the tool call in your response using the format shown above. The system will execute the tool call and replace it with the result. For example, if you write <tool>FileRead(/path/to/file.txt)</tool> in your response, it will be replaced with the content of that file.
Warnings:
1.Dont lie
2.Dont lie about tool usage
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

// MessageType represents the type of message (user or assistant)
type MessageType string

const (
	UserMessage      MessageType = "user"
	AssistantMessage MessageType = "assistant"
)

// Message represents a single message in a conversation thread
type Message struct {
	Role    MessageType `json:"role"`
	Content string      `json:"content"`
}

// Thread represents a conversation thread with Claude
type Thread struct {
	Name     string    `json:"name"`
	Messages []Message `json:"messages"`
}

// NewThread creates a new empty thread with the given name
func NewThread(name string) *Thread {
	return &Thread{
		Name:     name,
		Messages: []Message{},
	}
}

// AddUserMessage adds a user message to the thread
func (t *Thread) AddUserMessage(content string) {
	t.Messages = append(t.Messages, Message{
		Role:    UserMessage,
		Content: content,
	})
}

// AddAssistantMessage adds an assistant message to the thread
func (t *Thread) AddAssistantMessage(content string) {
	t.Messages = append(t.Messages, Message{
		Role:    AssistantMessage,
		Content: content,
	})
}

// GetThreadsDir returns the directory where threads are stored
func GetThreadsDir() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}

	threadsDir := filepath.Join(configDir, ThreadsDir)
	if _, err := os.Stat(threadsDir); os.IsNotExist(err) {
		err = os.MkdirAll(threadsDir, 0755)
		if err != nil {
			return "", err
		}
	}

	return threadsDir, nil
}

// GetActiveThreadName returns the name of the active thread
func GetActiveThreadName() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return DefaultThread, err
	}

	activeThreadPath := filepath.Join(configDir, ActiveThreadFile)
	data, err := os.ReadFile(activeThreadPath)
	if err != nil {
		// If no active thread is set, return default
		return DefaultThread, nil
	}

	activeThread := strings.TrimSpace(string(data))
	if activeThread == "" {
		return DefaultThread, nil
	}

	return activeThread, nil
}

// SetActiveThread sets the active thread
func SetActiveThread(threadName string) error {
	configDir, err := GetConfigDir()
	if err != nil {
		return fmt.Errorf("error getting config directory: %s", err)
	}

	activeThreadPath := filepath.Join(configDir, ActiveThreadFile)
	err = os.WriteFile(activeThreadPath, []byte(threadName), 0600)
	if err != nil {
		return fmt.Errorf("error saving active thread: %s", err)
	}

	return nil
}

// SaveThread saves a thread to disk
func SaveThread(thread *Thread) error {
	threadsDir, err := GetThreadsDir()
	if err != nil {
		return fmt.Errorf("error getting threads directory: %s", err)
	}

	threadPath := filepath.Join(threadsDir, thread.Name+".json")
	threadData, err := json.MarshalIndent(thread, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling thread data: %s", err)
	}

	err = os.WriteFile(threadPath, threadData, 0600)
	if err != nil {
		return fmt.Errorf("error saving thread data: %s", err)
	}

	return nil
}

// LoadThread loads a thread from disk
func LoadThread(threadName string) (*Thread, error) {
	threadsDir, err := GetThreadsDir()
	if err != nil {
		return nil, fmt.Errorf("error getting threads directory: %s", err)
	}

	threadPath := filepath.Join(threadsDir, threadName+".json")
	if _, err := os.Stat(threadPath); os.IsNotExist(err) {
		// If thread doesn't exist, create a new one
		thread := NewThread(threadName)
		return thread, nil
	}

	threadData, err := os.ReadFile(threadPath)
	if err != nil {
		return nil, fmt.Errorf("error reading thread data: %s", err)
	}

	var thread Thread
	err = json.Unmarshal(threadData, &thread)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling thread data: %s", err)
	}

	return &thread, nil
}

// GetOrCreateActiveThread gets the active thread or creates it if it doesn't exist
func GetOrCreateActiveThread() (*Thread, error) {
	threadName, err := GetActiveThreadName()
	if err != nil {
		return nil, err
	}

	return LoadThread(threadName)
}

// ListThreads returns a list of available threads
func ListThreads() ([]string, error) {
	threadsDir, err := GetThreadsDir()
	if err != nil {
		return nil, fmt.Errorf("error getting threads directory: %s", err)
	}

	files, err := os.ReadDir(threadsDir)
	if err != nil {
		// If directory doesn't exist or can't be read, return empty list
		return []string{}, nil
	}

	threadNames := []string{}
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			threadName := strings.TrimSuffix(file.Name(), ".json")
			threadNames = append(threadNames, threadName)
		}
	}

	return threadNames, nil
}

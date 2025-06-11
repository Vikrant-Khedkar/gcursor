package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/vikrant/gcursor/pkg/api"
	"github.com/vikrant/gcursor/pkg/config"
	"github.com/vikrant/gcursor/pkg/tools"
)

// NewRootCommand returns the root cobra command for gcursor.
func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "gcursor",
		Short: "CLI tool to interact with Claude AI",
		Long:  "gcursor - A CLI tool to interact with Claude AI",
	}
	
	// Register all subcommands
	rootCmd.AddCommand(
		newPromptCommand(),
		newSetAPIKeyCommand(),
		newSetSystemPromptCommand(),
		newInteractiveCommand(),
		newThreadCommand(),
	)
	
	return rootCmd
}

// newPromptCommand creates a command to process a single prompt
func newPromptCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "prompt [prompt]",
		Short: "Process a single prompt with Claude",
		Long:  "Process a single prompt with Claude and return the response.",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			apiKey, err := config.GetAPIKey()
			if err != nil || apiKey == "" {
				fmt.Println("API key not found. Please set your API key first with 'gcursor config'.")
				os.Exit(1)
			}
			prompt := strings.Join(args, " ")
			handlePrompt(prompt, apiKey)
		},
	}
}

// newSetAPIKeyCommand creates a command to set the API key
func newSetAPIKeyCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Configure gcursor settings",
		Long:  "Configure gcursor settings, such as API key.",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Print("Enter your Anthropic API key: ")
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			apiKey := scanner.Text()

			if apiKey == "" {
				fmt.Println("API key cannot be empty.")
				return
			}

			if err := config.SaveAPIKey(apiKey); err != nil {
				fmt.Printf("Error saving API key: %s\n", err)
				return
			}
			fmt.Println("API key saved successfully!")
		},
	}
}

// newSetSystemPromptCommand creates a command to set the system prompt
func newSetSystemPromptCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "system",
		Short: "Set the system prompt for Claude",
		Long:  "Set the system prompt that will be sent with every request to Claude.",
		Run: func(cmd *cobra.Command, args []string) {
			currentPrompt, err := config.GetSystemPrompt()
			if err == nil && currentPrompt != "" {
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
				systemPrompt = config.DefaultSystemPrompt
				fmt.Println("Using default system prompt.")
			}

			if err := config.SaveSystemPrompt(systemPrompt); err != nil {
				fmt.Printf("Error saving system prompt: %s\n", err)
				return
			}
			fmt.Println("System prompt saved successfully!")
		},
	}
}

// newInteractiveCommand creates a command to start an interactive session
func newInteractiveCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the gcursor session",
		Long:  "Start a new session to interact with Gcursor using the 'gg' prefix.",
		Run: func(cmd *cobra.Command, args []string) {
			apiKey, err := config.GetAPIKey()
			if err != nil || apiKey == "" {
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
					handlePrompt(prompt, apiKey)
				}
			}
		},
	}
}

// newThreadCommand creates a command for managing threads
func newThreadCommand() *cobra.Command {
	threadCmd := &cobra.Command{
		Use:   "thread",
		Short: "Manage conversation threads",
		Long:  "Manage conversation threads with Claude AI",
	}
	
	// Add subcommands
	threadCmd.AddCommand(
		newThreadListCommand(),
		newThreadCreateCommand(),
		newThreadSwitchCommand(),
	)
	
	return threadCmd
}

// newThreadListCommand creates a command to list all threads
func newThreadListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all conversation threads",
		Long:  "List all available conversation threads",
		Run: func(cmd *cobra.Command, args []string) {
			activeThread, err := config.GetActiveThreadName()
			if err != nil {
				fmt.Printf("Error getting active thread: %s\n", err)
				return
			}
			
			threads, err := config.ListThreads()
			if err != nil {
				fmt.Printf("Error listing threads: %s\n", err)
				return
			}
			
			if len(threads) == 0 {
				fmt.Println("No threads found. Current active thread is '", activeThread, "' (empty)")
				return
			}
			
			fmt.Println("Available threads:")
			for _, name := range threads {
				if name == activeThread {
					fmt.Printf("* %s (active)\n", name)
				} else {
					fmt.Printf("  %s\n", name)
				}
			}
		},
	}
}

// newThreadCreateCommand creates a command to create a new thread
func newThreadCreateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "create [name]",
		Short: "Create a new conversation thread",
		Long:  "Create a new conversation thread and switch to it",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			threadName := args[0]
			
			// Create a new thread
			thread := config.NewThread(threadName)
			
			// Save it
			if err := config.SaveThread(thread); err != nil {
				fmt.Printf("Error creating thread: %s\n", err)
				return
			}
			
			// Set as active
			if err := config.SetActiveThread(threadName); err != nil {
				fmt.Printf("Error setting thread as active: %s\n", err)
				return
			}
			
			fmt.Printf("Created and switched to thread: %s\n", threadName)
		},
	}
}

// newThreadSwitchCommand creates a command to switch between threads
func newThreadSwitchCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "switch [name]",
		Short: "Switch to a different conversation thread",
		Long:  "Switch to a different conversation thread",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			threadName := args[0]
			
			// Check if thread exists
			threads, err := config.ListThreads()
			if err != nil {
				fmt.Printf("Error listing threads: %s\n", err)
				return
			}
			
			threadExists := false
			for _, name := range threads {
				if name == threadName {
					threadExists = true
					break
				}
			}
			
			if !threadExists {
				// If thread doesn't exist, create it
				thread := config.NewThread(threadName)
				if err := config.SaveThread(thread); err != nil {
					fmt.Printf("Error creating thread: %s\n", err)
					return
				}
				fmt.Printf("Created new thread: %s\n", threadName)
			}
			
			// Set as active thread
			if err := config.SetActiveThread(threadName); err != nil {
				fmt.Printf("Error switching thread: %s\n", err)
				return
			}
			
			fmt.Printf("Switched to thread: %s\n", threadName)
		},
	}
}

func handlePrompt(prompt string, apiKey string) {
	// Get system prompt
	systemPrompt, err := config.GetSystemPrompt()
	if err != nil || systemPrompt == "" {
		systemPrompt = config.DefaultSystemPrompt
	}

	// Get or create the active thread
	thread, err := config.GetOrCreateActiveThread()
	if err != nil {
		fmt.Printf("Error getting active thread: %s\n", err)
		return
	}
	
	// Add user message to thread
	thread.AddUserMessage(prompt)

	// Send prompt to Claude
	response, usage, err := api.SendPromptToClaude(prompt, apiKey, systemPrompt, thread)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		return
	}

	// Process the response for tool calls
	processedResponse := tools.DetectAndExecuteToolCalls(response)

	// Store the assistant's response in the thread
	thread.AddAssistantMessage(processedResponse)
	
	// Save the updated thread
	if err := config.SaveThread(thread); err != nil {
		fmt.Printf("Warning: Failed to save thread: %s\n", err)
	}

	// Print Claude's response with token usage
	fmt.Println("\n🤖 Claude:")
	fmt.Print(processedResponse)
	fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n", 
		usage.InputTokens, 
		usage.OutputTokens)
}

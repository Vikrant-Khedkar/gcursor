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
	"github.com/vikrant/gcursor/pkg/ui"
)

// NewRootCommand returns the root cobra command for gcursor.
func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "gcursor",
		Short: "CLI tool to interact with GG AI",
		Long:  "gcursor - A CLI tool to interact with GG AI",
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
		Short: "Process a single prompt with GG",
		Long:  "Process a single prompt with GG and return the response.",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			apiKey, err := config.GetAPIKey()
			if err != nil || apiKey == "" {
				ui.PrintError("API key not found. Please set your API key first with 'gcursor config'.")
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
			ui.PrintSection("API Key Configuration")
			fmt.Print(ui.Prompt("Enter your Anthropic API key: "))
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			apiKey := scanner.Text()

			if apiKey == "" {
				ui.PrintError("API key cannot be empty.")
				return
			}

			if err := config.SaveAPIKey(apiKey); err != nil {
				ui.PrintError(fmt.Sprintf("Error saving API key: %s", err))
				return
			}
			ui.PrintSuccess("API key saved successfully!")
		},
	}
}

// newSetSystemPromptCommand creates a command to set the system prompt
func newSetSystemPromptCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "system",
		Short: "Set the system prompt for GG",
		Long:  "Set the system prompt that will be sent with every request to GG.",
		Run: func(cmd *cobra.Command, args []string) {
			currentPrompt, err := config.GetSystemPrompt()
			if err == nil && currentPrompt != "" {
				ui.PrintSection("Current System Prompt")
				fmt.Printf("%s\n", ui.Info(currentPrompt))
			}

			ui.PrintSection("Set New System Prompt")
			fmt.Println(ui.Info("Enter new system prompt (or press Enter to use the default):"))
			fmt.Println(ui.Info("Type on multiple lines. When done, press Ctrl+D (Unix) or Ctrl+Z followed by Enter (Windows)"))

			var promptBuilder strings.Builder
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				promptBuilder.WriteString(scanner.Text())
				promptBuilder.WriteString("\n")
			}

			systemPrompt := strings.TrimSpace(promptBuilder.String())
			if systemPrompt == "" {
				systemPrompt = config.DefaultSystemPrompt
				ui.PrintInfo("Using default system prompt.")
			}

			if err := config.SaveSystemPrompt(systemPrompt); err != nil {
				ui.PrintError(fmt.Sprintf("Error saving system prompt: %s", err))
				return
			}
			ui.PrintSuccess("System prompt saved successfully!")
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
				ui.PrintError("API key not found. Please set your API key first.")
				os.Exit(1)
			}

			ui.PrintHeader("gcursor CLI")
			ui.PrintInfo("🚀 gcursor started! Use 'gg <prompt>' to interact with Gcursor.")
			ui.PrintInfo("Type 'exit' to quit.")

			scanner := bufio.NewScanner(os.Stdin)
			for {
				ui.PrintDivider()
				fmt.Print(ui.Prompt("> "))
				if !scanner.Scan() {
					break
				}

				input := scanner.Text()
				if input == "exit" {
					ui.PrintSuccess("Goodbye! 👋")
					break
				}

				if strings.HasPrefix(input, "gg ") {
					prompt := strings.TrimPrefix(input, "gg ")
					if prompt == "" {
						ui.PrintError("Please provide a prompt after 'gg'")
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
		Long:  "Manage conversation threads with GG AI",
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
				ui.PrintError(fmt.Sprintf("Error getting active thread: %s", err))
				return
			}
			
			threads, err := config.ListThreads()
			if err != nil {
				fmt.Printf("Error listing threads: %s\n", err)
				return
			}
			
			ui.PrintSection("Conversation Threads")
			if len(threads) == 0 {
				ui.PrintInfo(fmt.Sprintf("No threads found. Current active thread is '%s' (empty)", activeThread))
				return
			}
			
			ui.PrintInfo("Available threads:")
			for _, name := range threads {
				if name == activeThread {
					fmt.Printf("%s %s %s\n", ui.Info("✓"), ui.Highlight(name), ui.Info("(active)"))
				} else {
					fmt.Printf("%s %s\n", ui.Info("·"), name)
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
				ui.PrintError(fmt.Sprintf("Error creating thread: %s", err))
				return
			}
			
			// Set as active
			if err := config.SetActiveThread(threadName); err != nil {
				ui.PrintError(fmt.Sprintf("Error setting thread as active: %s", err))
				return
			}
			
			ui.PrintSuccess(fmt.Sprintf("Created and switched to thread: %s", threadName))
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
					ui.PrintError(fmt.Sprintf("Error creating thread: %s", err))
					return
				}
				ui.PrintSuccess(fmt.Sprintf("Created new thread: %s", threadName))
			}
			
			// Set as active thread
			if err := config.SetActiveThread(threadName); err != nil {
				ui.PrintError(fmt.Sprintf("Error switching thread: %s", err))
				return
			}
			
			ui.PrintSuccess(fmt.Sprintf("Switched to thread: %s", threadName))
		},
	}
}

func handlePrompt(prompt string, apiKey string) {
	// Get system prompt
	systemPrompt, err := config.GetSystemPrompt()
	if err != nil || systemPrompt == "" {
		systemPrompt = config.DefaultSystemPrompt
	}
	
	// Show we're working on the prompt
	ui.PrintDivider()

	// Get or create the active thread
	thread, err := config.GetOrCreateActiveThread()
	if err != nil {
		ui.PrintError(fmt.Sprintf("Error getting active thread: %s", err))
		return
	}
	
	// Add user message to thread
	thread.AddUserMessage(prompt)

	// Show spinner while waiting for GG's response
	spinner := ui.StartSpinner("Waiting for GG's response...")
	
	// Send prompt to GG
	response, usage, err := api.SendPromptToClaude(prompt, apiKey, systemPrompt, thread)
	// Stop spinner
	spinner.Stop()
	
	if err != nil {
		ui.PrintError(fmt.Sprintf("Error: %s", err))
		return
	}

	// Process the response for tool calls
	processedResponse := tools.DetectAndExecuteToolCalls(response)

	// Store the assistant's response in the thread
	thread.AddAssistantMessage(processedResponse)
	
	// Save the updated thread
	if err := config.SaveThread(thread); err != nil {
		ui.PrintError(fmt.Sprintf("Warning: Failed to save thread: %s", err))
	}

	// Print GG's response with formatting
	ui.PrintAssistantPrefix()
	fmt.Println(ui.FormatResponse(processedResponse))
	ui.PrintTokenUsage(usage.InputTokens, usage.OutputTokens)
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vikrant/gcursor/pkg/api"
	"github.com/vikrant/gcursor/pkg/config"
	"github.com/vikrant/gcursor/pkg/tools"
)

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
		apiKey, err := config.GetAPIKey()
		if err != nil || apiKey == "" {
			fmt.Println("API key not found. Please set your API key first with 'gcursor config'.")
			os.Exit(1)
		}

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
		
		// Send prompt to Claude and get response
		response, usage, err := api.SendPromptToClaude(prompt, apiKey, systemPrompt, thread)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			os.Exit(1)
		}

		// Process the response for tool calls
		processedResponse := tools.DetectAndExecuteToolCalls(response)

		// Print Claude's response
		fmt.Println()
		fmt.Println("🤖 Claude:")
		fmt.Println(processedResponse)
		fmt.Println()
		fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n",
			usage.InputTokens,
			usage.OutputTokens)
	} else {
		// Called as gcursor, use normal command structure
		rootCmd := NewRootCommand()
		if err := rootCmd.Execute(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}
}

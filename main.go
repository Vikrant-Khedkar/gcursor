// Package main provides the entry point for gcursor CLI application
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vikrant/gcursor/pkg/api"
	"github.com/vikrant/gcursor/pkg/config"
	"github.com/vikrant/gcursor/pkg/tools"
	"github.com/vikrant/gcursor/pkg/utils"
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

		// Send prompt to Claude and get response
		response, usage, err := api.SendPromptToClaude(prompt, apiKey, systemPrompt)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			os.Exit(1)
		}

		// Process the response for tool calls
		processedResponse := tools.DetectAndExecuteToolCalls(response)

		// Print Claude's response
		fmt.Println()
		fmt.Println("🤖 GG:")
		fmt.Println(processedResponse)
		fmt.Println()
		fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n",
			usage.InputTokens,
			usage.OutputTokens)
	} else {
		// Called as gcursor, use normal command structure
		rootCmd := setupCommands()
		if err := rootCmd.Execute(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}
}

// setupCommands sets up and returns the root cobra command
func setupCommands() *cobra.Command {
	// Root command
	rootCmd := &cobra.Command{
		Use:   "gcursor",
		Short: "A global CLI for Gcursor",
		Long:  "Gcursor is a global CLI for interacting with Claude",
	}

	// Start command
	startCmd := &cobra.Command{
		Use:   "start",
		Short: "Start a new gcursor session with Claude",
		Run: func(cmd *cobra.Command, args []string) {
			// Get API key
			apiKey, err := config.GetAPIKey()
			if err != nil || apiKey == "" {
				fmt.Println("API key not found. Please set your API key first with 'gcursor config'.")
				cmd.Help()
				return
			}

			// Get system prompt
			systemPrompt, err := config.GetSystemPrompt()
			if err != nil || systemPrompt == "" {
				systemPrompt = config.DefaultSystemPrompt
			}

			// Start interactive loop
			fmt.Println("Starting gcursor session with Claude. Type 'exit' to quit.")
			scanner := bufio.NewScanner(os.Stdin)

			for {
				fmt.Print("\nYou: ")
				if !scanner.Scan() {
					break
				}
				prompt := scanner.Text()

				if strings.ToLower(prompt) == "exit" {
					break
				}

				// Send prompt to Claude
				response, usage, err := api.SendPromptToClaude(prompt, apiKey, systemPrompt)
				if err != nil {
					fmt.Printf("Error: %s\n", err)
					continue
				}

				// Process the response for tool calls
				processedResponse := tools.DetectAndExecuteToolCalls(response)

				// Print Claude's response
				fmt.Println()
				fmt.Println("🤖 Claude:")
				fmt.Println(processedResponse)
				fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n",
					usage.InputTokens,
					usage.OutputTokens)
			}
		},
	}

	// Config command
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Set your API key for Claude",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Print("Enter your Claude API key: ")
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			apiKey := scanner.Text()

			if apiKey == "" {
				fmt.Println("API key cannot be empty.")
				return
			}

			config.SaveAPIKey(apiKey)
			fmt.Println("API key saved successfully.")
		},
	}

	// System command
	systemCmd := &cobra.Command{
		Use:   "system",
		Short: "Set or view system prompt for Claude",
		Run: func(cmd *cobra.Command, args []string) {
			// Check if we should display current system prompt
			if len(args) == 0 {
				systemPrompt, err := config.GetSystemPrompt()
				if err != nil || systemPrompt == "" {
					fmt.Println("Current system prompt (default):\n")
					fmt.Println(config.DefaultSystemPrompt)
				} else {
					fmt.Println("Current system prompt:\n")
					fmt.Println(systemPrompt)
				}
				return
			}

			// Set new system prompt
			fmt.Println("Enter new system prompt (or 'default' to reset):\n")
			scanner := bufio.NewScanner(os.Stdin)
			var newPrompt strings.Builder

			for scanner.Scan() {
				line := scanner.Text()
				if line == "EOF" || line == "default" {
					break
				}
				newPrompt.WriteString(line)
				newPrompt.WriteString("\n")
			}

			promptText := newPrompt.String()
			if promptText == "" || promptText == "default\n" {
				// Reset to default by saving empty string
				config.SaveSystemPrompt("")
				fmt.Println("System prompt reset to default.")
			} else {
				config.SaveSystemPrompt(promptText)
				fmt.Println("System prompt updated successfully.")
			}
		},
	}

	// Install command
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install gcursor globally",
		Run: func(cmd *cobra.Command, args []string) {
			err := utils.InstallGlobal()
			if err != nil {
				fmt.Printf("Error installing globally: %s\n", err)
				return
			}
			fmt.Println("Installed globally! You can now use 'gcursor' or 'gg' from anywhere.")
		},
	}

	// Add all commands to root
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(systemCmd)
	rootCmd.AddCommand(installCmd)

	return rootCmd
}

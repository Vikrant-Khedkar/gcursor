package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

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

		// --- Planner Step ---
		fmt.Println("🤔 Thinking and planning...")
		plannerMessages := []api.Message{
			{Role: "user", Content: prompt},
		}
		plan, _, err := api.SendMessagesToClaude(plannerMessages, apiKey, config.PlannerSystemPrompt)
		if err != nil {
			fmt.Printf("Error getting plan from Claude: %s\n", err)
			os.Exit(1)
		}
		fmt.Printf("DEBUG: Plan received: %q\n", plan)

		// For single-step plans, execute directly.
		if strings.Count(plan, "<tool>") == 1 {
			fmt.Println("🏃 Running tool...")
			toolResult := tools.DetectAndExecuteToolCalls(plan)

			// --- Synthesis Step ---
			fmt.Println("🤔 Synthesizing answer...")
			synthesisMessages := []api.Message{
				{Role: "user", Content: prompt},
				{Role: "assistant", Content: plan}, // The tool call is the assistant's action
				{Role: "user", Content: toolResult}, // The tool result is like a user response to the tool call
			}

			finalAnswer, _, err := api.SendMessagesToClaude(synthesisMessages, apiKey, config.SynthesizerSystemPrompt)
			if err != nil {
				fmt.Printf("Error getting final answer from Claude: %s\n", err)
				os.Exit(1)
			}

			fmt.Println("🤖 Claude:")
			fmt.Println(finalAnswer)
			return
		}

		if strings.TrimSpace(plan) == "" {
			fmt.Println("🤖 Claude returned an empty plan. Cannot proceed.")
			os.Exit(1)
		}

		// --- Executor Step ---
		messages := []api.Message{
			{Role: "user", Content: prompt},
			{Role: "assistant", Content: plan},
		}

		const maxTurns = 10 // Increased for more complex plans
		for i := 0; i < maxTurns; i++ {
			// Get next step from Executor
			response, usage, err := api.SendMessagesToClaude(messages, apiKey, config.ExecutorSystemPrompt)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				os.Exit(1)
			}

			toolName := tools.ExtractToolName(response)
			if toolName != "" {
				fmt.Printf("🏃 Running %s", toolName)
				for i := 0; i < 3; i++ {
					time.Sleep(150 * time.Millisecond)
					fmt.Print(".")
				}
				fmt.Println()
			} else {
				fmt.Println("🤔 Thinking...")
			}

			// Add assistant's response (the tool call) to messages
			messages = append(messages, api.Message{Role: "assistant", Content: response})

			// If response contains <stop>, we are done
			if strings.Contains(response, "<stop>") {
				fmt.Println("🤖 Claude:")
				fmt.Println(strings.Replace(response, "<stop>", "", -1))
				fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n", usage.InputTokens, usage.OutputTokens)
				return
			}

			// Process the response for tool calls
			toolResult := tools.DetectAndExecuteToolCalls(response)

			// Add tool result to messages
			messages = append(messages, api.Message{Role: "user", Content: toolResult})

			// If no tool was called, we are done (or something went wrong)
			if toolResult == response {
				fmt.Println("🤖 Claude:")
				fmt.Println(response)
				fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n", usage.InputTokens, usage.OutputTokens)
				return
			}
		}
	} else {
		// Called as gcursor, use normal command structure
		rootCmd := SetupCommands()
		if err := rootCmd.Execute(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}
}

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

// truncateString shortens a string to a maximum length, adding "..." if needed
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen > 3 {
		return s[:maxLen-3] + "..."
	}
	return s[:maxLen]
}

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
		fmt.Println("\n🧠 Planning your request...")
		plannerMessages := []api.Message{
			{Role: "user", Content: prompt},
		}
		plan, _, err := api.SendMessagesToClaude(plannerMessages, apiKey, config.PlannerSystemPrompt)
		if err != nil {
			fmt.Printf("❌ Error: %s\n", err)
			os.Exit(1)
		}

		// Check if this is a conversation
		if strings.Contains(plan, "<conversation>Let's chat!</conversation>") {
			// For conversations, go straight to synthesis
			fmt.Println("\n✨ Preparing response...")
			synthesisMessages := []api.Message{
				{Role: "user", Content: prompt},
				{Role: "assistant", Content: plan},
			}

			finalAnswer, _, err := api.SendMessagesToClaude(synthesisMessages, apiKey, config.SynthesizerSystemPrompt)
			if err != nil {
				fmt.Printf("❌ Error: %s\n", err)
				os.Exit(1)
			}

			fmt.Println("\n🤖 Response:")
			fmt.Println(finalAnswer)
			return
		}

		// For single-step plans, execute directly.
		if strings.Count(plan, "<tool>") == 1 {
			fmt.Println("\n⚡️ Executing your request...")
			toolResult := tools.DetectAndExecuteToolCalls(plan)

			// --- Synthesis Step ---
			fmt.Println("\n✨ Preparing response...")
			synthesisMessages := []api.Message{
				{Role: "user", Content: prompt},
				{Role: "assistant", Content: plan},  // The tool call is the assistant's action
				{Role: "user", Content: toolResult}, // The tool result is like a user response to the tool call
			}

			finalAnswer, _, err := api.SendMessagesToClaude(synthesisMessages, apiKey, config.SynthesizerSystemPrompt)
			if err != nil {
				fmt.Printf("❌ Error: %s\n", err)
				os.Exit(1)
			}

			fmt.Println("\n🤖 Response:")
			fmt.Println(finalAnswer)
			return
		}

		if strings.TrimSpace(plan) == "" {
			fmt.Println("\n❌ Failed to create a plan. Please try rephrasing your request.")
			os.Exit(1)
		}

		// --- Executor Step ---
		messages := []api.Message{
			{Role: "user", Content: prompt},
			{Role: "assistant", Content: plan},
		}

		const maxTurns = 10 // Increased for more complex plans
		turnCount := 0

		for turnCount < maxTurns {
			turnCount++
			fmt.Printf("\n🔄 Step %d/%d\n", turnCount, maxTurns)

			// Get next step from Executor
			fmt.Print("⚡️ Processing")
			for i := 0; i < 3; i++ {
				time.Sleep(150 * time.Millisecond)
				fmt.Print(".")
			}
			fmt.Println()

			response, _, err := api.SendMessagesToClaude(messages, apiKey, config.ExecutorSystemPrompt)
			if err != nil {
				fmt.Printf("❌ Error: %v\n", err)
				os.Exit(1)
			}

			// Check for stop condition
			if strings.TrimSpace(response) == "<stop>" {
				fmt.Println("\n✅ Task completed successfully!")
				return
			}

			// Extract and log tool calls
			toolName := tools.ExtractToolName(response)
			if toolName != "" {
				fmt.Printf("\n🛠️  Executing: %s\n", toolName)
			} else {
				fmt.Println("\n🤖 Response:")
				fmt.Println(strings.TrimSpace(strings.Replace(response, "<stop>", "", -1)))
				return
			}

			// Process tool calls
			toolResult := tools.DetectAndExecuteToolCalls(response)

			// Handle tool execution result
			if toolResult != response {
				// Log tool result with truncation if needed
				displayResult := toolResult
				if len(displayResult) > 500 {
					displayResult = displayResult[:500] + "... [truncated]"
				}
				fmt.Println("✅ Done!")
			} else {
				fmt.Println("⚠️  No actions were executed")
			}

			// Add tool result to messages for context
			messages = append(messages, api.Message{
				Role:    "user",
				Content: toolResult,
			})

			// Add a small delay between turns
			time.Sleep(300 * time.Millisecond)
		}

		// If we get here, we've reached max turns
		fmt.Println("\n⚠️  Maximum steps reached. Here's what was completed:")
		for _, msg := range messages {
			if msg.Role == "assistant" {
				fmt.Printf("🤖 %s\n", truncateString(msg.Content, 100))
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

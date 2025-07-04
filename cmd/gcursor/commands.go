package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/vikrant/gcursor/pkg/api"
	"github.com/vikrant/gcursor/pkg/config"
	"github.com/vikrant/gcursor/pkg/context"
	"github.com/vikrant/gcursor/pkg/tools"
	"github.com/vikrant/gcursor/pkg/utils"
	"github.com/vikrant/gcursor/pkg/mapper"
	"github.com/vikrant/gcursor/pkg/search"
)

// SetupCommands initializes all commands for the application
func SetupCommands() *cobra.Command {
	// Root command
	rootCmd := &cobra.Command{
		Use:   "gcursor",
		Short: "A global CLI for Gcursor",
		Long:  `gcursor is a command line tool that allows you to interact with Gcursor from anywhere in your terminal.`,
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) > 0 {
				// If arguments are provided directly to gcursor, treat them as a prompt
				prompt := strings.Join(args, " ")
				apiKey, err := config.GetAPIKey()
				if err != nil || apiKey == "" {
					fmt.Println("API key not found. Please set your API key first with 'gcursor config'.")
					os.Exit(1)
				}
				handlePrompt(prompt, apiKey)
			} else {
				// If no arguments, show help
				cmd.Help()
			}
		},
	}

	// Start command
	startCmd := &cobra.Command{
		Use:   "start",
		Short: "Start the gcursor session",
		Long:  `Start a new session to interact with Gcursor using the 'gg' prefix.`,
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

	// Set API key command
	setAPIKeyCmd := &cobra.Command{
		Use:   "config",
		Short: "Configure gcursor settings",
		Long:  `Configure gcursor settings, such as API key.`,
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

	// Set system prompt command
	setSystemPromptCmd := &cobra.Command{
		Use:   "system",
		Short: "Set the system prompt for Claude",
		Long:  `Set the system prompt that will be sent with every request to Claude.`,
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
				systemPrompt = config.PlannerSystemPrompt
				fmt.Println("Using default system prompt.")
			}

			if err := config.SaveSystemPrompt(systemPrompt); err != nil {
				fmt.Printf("Error saving system prompt: %s\n", err)
				return
			}
			fmt.Println("System prompt saved successfully!")
		},
	}

	// Command for the 'gg' alias to process a single prompt
	ggCmd := &cobra.Command{
		Use:   "gg [prompt]",
		Short: "Process a single prompt with Claude",
		Long:  `Process a single prompt with Claude and return the response.`,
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

	// Install command for creating the gg symlink
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install gcursor globally",
		Long:  `Install gcursor globally and create the 'gg' alias for direct access.`,
		Run: func(cmd *cobra.Command, args []string) {
			err := utils.InstallGlobal()
			if err != nil {
				fmt.Printf("Error installing globally: %s\n", err)
				os.Exit(1)
			}
			fmt.Println("Installed globally! You can now use 'gcursor' and 'gg' commands.")
		},
	}

	// Map command for scanning a repository
	mapCmd := &cobra.Command{
		Use:   "map [path]",
		Short: "Map the symbols of a repository",
		Long:  `Scans a repository, extracts symbols from supported files, and prints a JSON representation of the repo map.`,
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			repoPath := "."
			if len(args) > 0 {
				repoPath = args[0]
			}

			absPath, err := filepath.Abs(repoPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting absolute path: %v\n", err)
				os.Exit(1)
			}

			fmt.Fprintf(os.Stderr, "Scanning repository at: %s\n", absPath)

			repoMapper, err := mapper.NewRepoMapper(absPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating repo mapper: %v\n", err)
				os.Exit(1)
			}

			repoMap := repoMapper.GetRepoMap()

			jsonOutput, err := json.MarshalIndent(repoMap, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error marshalling repo map to JSON: %v\n", err)
				os.Exit(1)
			}

			fmt.Println(string(jsonOutput))
		},
	}

	// Search command
	var searchOpts search.SearchOptions
	var filePattern string
	searchCmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search for text in the repository",
		Long:  `Performs a text or regex search across files in the repository.`,
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			repoPath := "."
			query := args[0]

			absPath, err := filepath.Abs(repoPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting absolute path: %v\n", err)
				os.Exit(1)
			}

			codeSearcher, err := search.NewCodeSearcher(absPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating code searcher: %v\n", err)
				os.Exit(1)
			}

			matches, err := codeSearcher.Search(query, filePattern, &searchOpts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error during search: %v\n", err)
				os.Exit(1)
			}

			if len(matches) == 0 {
				fmt.Println("No matches found.")
				return
			}

			jsonOutput, err := json.MarshalIndent(matches, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error marshalling results to JSON: %v\n", err)
				os.Exit(1)
			}

			fmt.Println(string(jsonOutput))
		},
	}

	searchCmd.Flags().BoolVarP(&searchOpts.CaseSensitive, "case-sensitive", "s", true, "Perform a case-sensitive search.")
	searchCmd.Flags().IntVarP(&searchOpts.ContextLinesBefore, "before", "B", 0, "Lines of context to show before each match.")
	searchCmd.Flags().IntVarP(&searchOpts.ContextLinesAfter, "after", "A", 0, "Lines of context to show after each match.")
	searchCmd.Flags().BoolVar(&searchOpts.UseGitignore, "no-gitignore", true, "Set to false to disable using .gitignore.")
	searchCmd.Flags().StringVarP(&filePattern, "files", "f", "**/*", "File pattern to search in (e.g., '**/*.go', 'internal/*').")

	// Context command
	contextCmd := &cobra.Command{
		Use:   "context",
		Short: "Extract contextual information from code",
		Long:  `Provides tools for chunking files and extracting the context around a specific line number.`,
	}

	// context lines
	var maxLines int
	linesCmd := &cobra.Command{
		Use:   "lines [file]",
		Short: "Chunk a file by a max number of lines",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			extractor := context.NewContextExtractor(".")
			chunks, err := extractor.ChunkFileByLines(args[0], maxLines)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			for i, chunk := range chunks {
				fmt.Printf("--- Chunk %d ---\n", i+1)
				fmt.Println(chunk)
			}
		},
	}
	linesCmd.Flags().IntVar(&maxLines, "max-lines", 50, "Maximum number of lines per chunk.")
	contextCmd.AddCommand(linesCmd)

	// context symbols
	symbolsCmd := &cobra.Command{
		Use:   "symbols [file]",
		Short: "Chunk a file by its top-level symbols",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			extractor := context.NewContextExtractor(".")
			symbols, err := extractor.ChunkFileBySymbols(args[0])
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			jsonOutput, _ := json.MarshalIndent(symbols, "", "  ")
			fmt.Println(string(jsonOutput))
		},
	}
	contextCmd.AddCommand(symbolsCmd)

	// context around
	aroundCmd := &cobra.Command{
		Use:   "around [file:line]",
		Short: "Extract the context (function, class) around a line",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			parts := strings.Split(args[0], ":")
			if len(parts) != 2 {
				fmt.Fprintf(os.Stderr, "Error: argument must be in the format file:line\n")
				os.Exit(1)
			}
			line, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: invalid line number: %v\n", err)
				os.Exit(1)
			}
			extractor := context.NewContextExtractor(".")
			result, err := extractor.ExtractContextAroundLine(parts[0], line)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if result == nil {
				fmt.Println("Could not find context for the specified line.")
				return
			}
			jsonOutput, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(jsonOutput))
		},
	}
	contextCmd.AddCommand(aroundCmd)

	// Add all commands to root
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(setAPIKeyCmd)
	rootCmd.AddCommand(setSystemPromptCmd)
	rootCmd.AddCommand(ggCmd)
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(mapCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(contextCmd)

	return rootCmd
}

// handlePrompt processes a user prompt and sends it to Claude
func handlePrompt(prompt string, apiKey string) {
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
		result := tools.DetectAndExecuteToolCalls(plan)
		// Clean up the result for display
		result = strings.TrimPrefix(result, "<tool_result>")
		result = strings.TrimSuffix(result, "</tool_result>")
		fmt.Println("🤖 Claude:")
		fmt.Println(result)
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

		// Add tool result to messages (with visual context support)
		messages = append(messages, tools.CreateVisualContextMessage("user", toolResult))

		// If no tool was called, we are done (or something went wrong)
		if toolResult == response {
			fmt.Println("🤖 Claude:")
			fmt.Println(response)
			fmt.Printf("\n[Input tokens: %d, Output tokens: %d]\n", usage.InputTokens, usage.OutputTokens)
			return
		}
	}
}

func Execute() {
	rootCmd := SetupCommands()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Whoops. There was an error while executing your CLI '%s'", err)
		os.Exit(1)
	}
}

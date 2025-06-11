// Package ui provides user interface components and styling for the gcursor CLI
package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
)

var (
	// Colors for different types of output
	Info      = color.New(color.FgCyan).SprintFunc()
	Success   = color.New(color.FgGreen).SprintFunc()
	Error     = color.New(color.FgRed).SprintFunc()
	Highlight = color.New(color.FgYellow, color.Bold).SprintFunc()
	Prompt    = color.New(color.FgMagenta, color.Bold).SprintFunc()
	Header    = color.New(color.FgBlue, color.Bold).SprintFunc()
	Subtle    = color.New(color.FgWhite).SprintFunc()
	TokenInfo = color.New(color.FgHiBlack).SprintFunc()

	// Terminal width for formatting
	termWidth = 80
)

// Initialize UI components
func init() {
	// Detect terminal width if possible
	if width, _, err := GetTerminalDimensions(); err == nil && width > 0 {
		termWidth = width
	}
}

// PrintHeader prints a header with formatting
func PrintHeader(text string) {
	fmt.Println(Header("┌" + strings.Repeat("─", termWidth-2) + "┐"))
	fmt.Printf("%s %s %s\n", 
		Header("│"), 
		Header(text + strings.Repeat(" ", termWidth-len(text)-4)), 
		Header("│"))
	fmt.Println(Header("└" + strings.Repeat("─", termWidth-2) + "┘"))
}

// PrintSection prints a section header
func PrintSection(text string) {
	fmt.Println()
	fmt.Println(Header(text))
	fmt.Println(Header(strings.Repeat("─", len(text))))
}

// PrintDivider prints a divider line
func PrintDivider() {
	fmt.Println(Subtle(strings.Repeat("─", termWidth)))
}

// PrintUserPrompt prints the user prompt indicator
func PrintUserPrompt() {
	fmt.Print(Prompt("You > "))
}

// PrintAssistantPrefix prints the assistant response prefix
func PrintAssistantPrefix() {
	fmt.Print("\n" + Info("🤖 GG > "))
}

// PrintError prints an error message
func PrintError(message string) {
	fmt.Println(Error("Error: " + message))
}

// PrintSuccess prints a success message
func PrintSuccess(message string) {
	fmt.Println(Success("✓ " + message))
}

// PrintInfo prints an informational message
func PrintInfo(message string) {
	fmt.Println(Info(message))
}

// PrintThreadInfo prints information about the current thread
func PrintThreadInfo(threadName string, messageCount int) {
	fmt.Printf("%s Thread: %s (%d messages)\n", 
		Info("📂"),
		Highlight(threadName),
		messageCount)
}

// PrintTokenUsage prints token usage information
func PrintTokenUsage(inputTokens, outputTokens int) {
	fmt.Printf("%s\n", TokenInfo(fmt.Sprintf("[Input tokens: %d, Output tokens: %d]", 
		inputTokens, 
		outputTokens)))
}

// StartSpinner starts a loading spinner with the given message
func StartSpinner(message string) *spinner.Spinner {
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = " " + message
	s.Color("cyan")
	s.Start()
	return s
}

// GetTerminalDimensions gets the dimensions of the terminal
func GetTerminalDimensions() (width, height int, err error) {
	width = 80  // Default width
	height = 24 // Default height
	
	// This is a simple implementation - in a real app you might use a more robust
	// approach like golang.org/x/term or github.com/nsf/termbox-go
	if fileInfo, err := os.Stdout.Stat(); err == nil {
		if (fileInfo.Mode() & os.ModeCharDevice) != 0 {
			// This is a terminal
			if w := os.Getenv("COLUMNS"); w != "" {
				if width, err = fmt.Sscanf(w, "%d", &width); err != nil {
					width = 80
				}
			}
			if h := os.Getenv("LINES"); h != "" {
				if height, err = fmt.Sscanf(h, "%d", &height); err != nil {
					height = 24
				}
			}
		}
	}
	
	return
}

// FormatResponse formats the AI response for better readability
func FormatResponse(response string) string {
	// This is where we could add additional formatting to the response
	// such as syntax highlighting for code blocks, etc.
	return response
}

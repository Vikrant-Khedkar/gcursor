package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"text/tabwriter"
	"time"
)

// TestEvent represents a single event from `go test -json`
type TestEvent struct {
	Time    time.Time
	Action  string
	Package string
	Test    string
	Elapsed float64 // in seconds
	Output  string
}

// PackageResult stores the summary for a single package
type PackageResult struct {
	Name    string
	Result  string
	Elapsed float64
}

func main() {
	fmt.Println("Running all tests...")
	fmt.Println()
	// Command to run all tests with JSON output
	cmd := exec.Command("go", "test", "./...", "-json")

	// Get a pipe to the command's stdout
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatalf("Error getting stdout pipe: %v", err)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		log.Fatalf("Error starting command: %v", err)
	}

	// Map to store results by package name
	results := make(map[string]*PackageResult)
	// Keep track of package order to print results in order of execution
	var packageOrder []string

	// Read and parse the JSON output line by line
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		var event TestEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			// Not a JSON line, probably a build error or other message, just print it
			fmt.Println(line)
			continue
		}

		// Print the raw test output as it happens
		if event.Output != "" {
			fmt.Print(event.Output)
		}

		// If this is the first time we see a package, add it to our tracking
		if _, ok := results[event.Package]; !ok && event.Package != "" {
			results[event.Package] = &PackageResult{Name: event.Package, Result: "⏳ Running..."}
			packageOrder = append(packageOrder, event.Package)
		}

		// Update the final status of a package.
		// The final event for a package has no "Test" name associated with it.
		if event.Package != "" && event.Test == "" {
			res := results[event.Package]
			switch event.Action {
			case "pass":
				res.Result = "✅ Pass"
				res.Elapsed = event.Elapsed
			case "fail":
				res.Result = "❌ Fail"
				res.Elapsed = event.Elapsed
			case "skip":
				// Mark as skipped and record time
				res.Result = "⏭️ Skip"
				res.Elapsed = event.Elapsed
			}
		}
	}

	// Wait for the command to finish.
	err = cmd.Wait()

	fmt.Println("\n---")
	fmt.Println("Test Summary:")
	fmt.Println()

	// Print results in a beautiful, aligned table
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "Package\tStatus\tTime")
	fmt.Fprintln(w, "-------\t------\t----")

	for _, pkgName := range packageOrder {
		res := results[pkgName]
		// Format elapsed time to two decimal places
		elapsedStr := fmt.Sprintf("%.2fs", res.Elapsed)
		fmt.Fprintf(w, "%s\t%s\t%s\n", res.Name, res.Result, elapsedStr)
	}

	w.Flush()

	fmt.Println()

	// The `go test` command exits with a non-zero status if any test fails.
	// We check the error from cmd.Wait() to determine the final exit code.
	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			// This is expected if tests fail.
			fmt.Println("❌ Some tests failed.")
			os.Exit(1)
		} else {
			// This is an unexpected error (e.g., Go tool not found).
			log.Fatalf("Error running tests: %v", err)
		}
	}

	fmt.Println("✅ All tests passed!")
} 
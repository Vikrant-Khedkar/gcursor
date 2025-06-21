package search

import (
	"os"
	"path/filepath"
	"testing"
)

// createTestRepoWithSearchableFiles creates a temp directory with various files for testing search.
func createTestRepoWithSearchableFiles(t *testing.T) (string, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "searcher-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create Go file
	goContent := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!") // A comment
}
`
	err = os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(goContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	// Create another directory with a Python file
	subDir := filepath.Join(tmpDir, "scripts")
	err = os.Mkdir(subDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}
	pyContent := `import os

def helper_function():
    # A simple helper
    print("Hello from Python")

helper_function()
`
	err = os.WriteFile(filepath.Join(subDir, "helper.py"), []byte(pyContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	// Create a .gitignore file
	err = os.WriteFile(filepath.Join(tmpDir, ".gitignore"), []byte("*.log\n/secrets/"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}
	// Create an ignored log file
	err = os.WriteFile(filepath.Join(tmpDir, "app.log"), []byte("this is a log"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
} 
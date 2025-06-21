package context

import (
	"os"
	"path/filepath"
	"testing"
)

// createTestRepoWithContextFiles creates a temp directory with a Go file for testing context extraction.
func createTestRepoWithContextFiles(t *testing.T) (string, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "context-extractor-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	goContent := `package main

import "fmt" // line 3

func OuterFunc() { // line 5
	fmt.Println("Outer")

	// A nested function
	var InnerFunc = func() { // line 9
		fmt.Println("Inner")
	}

	InnerFunc() // line 13
}

type MyStruct struct { // line 16
	Field string
}
`
	err = os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(goContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
} 
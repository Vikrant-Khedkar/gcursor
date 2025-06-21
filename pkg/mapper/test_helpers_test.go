package mapper

import (
	"os"
	"path/filepath"
	"testing"
)

// createTestRepo creates a temporary directory with a few sample files for testing.
func createTestRepo(t *testing.T) (string, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "repo-mapper-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create some files
	err = os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte("package main\n\nfunc main() {}"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}
	err = os.Mkdir(filepath.Join(tmpDir, "internal"), 0755)
	if err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}
	err = os.WriteFile(filepath.Join(tmpDir, "internal", "utils.go"), []byte("package internal\n\nfunc UtilFunc() {}"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}
	err = os.WriteFile(filepath.Join(tmpDir, "README.md"), []byte("# My Project"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	// Create a .gitignore file
	err = os.WriteFile(filepath.Join(tmpDir, ".gitignore"), []byte("*.md\n.secrets"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}
	// Create a file that should be ignored
	err = os.WriteFile(filepath.Join(tmpDir, ".secrets"), []byte("SECRET_KEY=12345"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
} 
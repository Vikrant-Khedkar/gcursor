package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/vikrant/gcursor/pkg/mapper"
)

// RepoMapTool scans a repository and returns its symbol map.
// The path parameter is optional and defaults to the current directory if empty.
func RepoMapTool(path string) (string, error) {
	if path == "" {
		path = "."
	}

	// Get absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Check if path exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return "", fmt.Errorf("path does not exist: %s", absPath)
	}

	// Create a new repo mapper
	repoMapper, err := mapper.NewRepoMapper(absPath)
	if err != nil {
		return "", fmt.Errorf("failed to create repo mapper: %w", err)
	}

	// Get the repository map
	repoMap := repoMapper.GetRepoMap()

	// Convert to JSON
	jsonData, err := json.MarshalIndent(repoMap, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal repo map: %w", err)
	}

	return string(jsonData), nil
}

package tools

import (
	"encoding/json"
	"fmt"
	"github.com/vikrant/gcursor/pkg/search"
	"os"
)

// CodeSearchTool performs a search for a query in files matching a pattern.
func CodeSearchTool(query, filePattern string) (string, error) {
	repoPath, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %w", err)
	}

	searcher, err := search.NewCodeSearcher(repoPath)
	if err != nil {
		return "", fmt.Errorf("failed to create code searcher: %w", err)
	}

	options := &search.SearchOptions{
		UseGitignore:       true,
		CaseSensitive:      false,
		ContextLinesBefore: 2,
		ContextLinesAfter:  2,
	}

	matches, err := searcher.Search(query, filePattern, options)
	if err != nil {
		return "", fmt.Errorf("failed to perform search: %w", err)
	}

	if len(matches) == 0 {
		return "No matches found.", nil
	}

	resultBytes, err := json.MarshalIndent(matches, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to format search results: %w", err)
	}

	return string(resultBytes), nil
} 
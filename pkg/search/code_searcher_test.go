package search

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCodeSearcher_Search(t *testing.T) {
	repoPath, cleanup := createTestRepoWithSearchableFiles(t)
	defer cleanup()

	searcher, err := NewCodeSearcher(repoPath)
	assert.NoError(t, err)

	testCases := []struct {
		name               string
		query              string
		filePattern        string
		options            *SearchOptions
		expectedMatches    int
		expectedFile       string
		expectedLineNum    int
		expectedLine       string
		expectedCtxBefore  []string
		expectedCtxAfter   []string
		assertMatchDetails func(*testing.T, []Match)
	}{
		{
			name:            "Simple search, finds match in Go file",
			query:           "Hello, World!",
			filePattern:     "main.go",
			options:         &SearchOptions{UseGitignore: true},
			expectedMatches: 1,
			expectedFile:    "main.go",
			expectedLineNum: 6,
			expectedLine:    `	fmt.Println("Hello, World!") // A comment`,
		},
		{
			name:            "Case-insensitive search",
			query:           "hello, world!",
			filePattern:     "main.go",
			options:         &SearchOptions{CaseSensitive: false, UseGitignore: true},
			expectedMatches: 1,
			expectedFile:    "main.go",
			expectedLineNum: 6,
		},
		{
			name:            "File pattern search, finds match in Python file",
			query:           "helper_function",
			filePattern:     "**/*.py",
			options:         &SearchOptions{UseGitignore: true},
			expectedMatches: 2,
		},
		{
			name:            "Search with context",
			query:           "A simple helper",
			filePattern:     "**/*.py",
			options:         &SearchOptions{ContextLinesBefore: 1, ContextLinesAfter: 1, UseGitignore: true},
			expectedMatches: 1,
			expectedFile:    "scripts/helper.py",
			expectedLineNum: 4,
			expectedLine:    `    # A simple helper`,
			expectedCtxBefore: []string{`def helper_function():`},
			expectedCtxAfter:  []string{`    print("Hello from Python")`},
		},
		{
			name:            "Search respects .gitignore",
			query:           "this is a log",
			filePattern:     "*.log",
			options:         &SearchOptions{UseGitignore: true},
			expectedMatches: 0,
		},
		{
			name:            "Search does NOT respect .gitignore when disabled",
			query:           "this is a log",
			filePattern:     "*.log",
			options:         &SearchOptions{UseGitignore: false},
			expectedMatches: 1,
			expectedFile:    "app.log",
			expectedLineNum: 1,
		},
		{
			name:            "Search for content in all files",
			query:           "Hello",
			filePattern:     "**/*",
			options:         &SearchOptions{CaseSensitive: false, UseGitignore: true},
			expectedMatches: 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			matches, err := searcher.Search(tc.query, tc.filePattern, tc.options)
			assert.NoError(t, err)
			assert.Len(t, matches, tc.expectedMatches)

			if tc.expectedMatches > 0 && tc.expectedFile != "" {
				found := false
				for _, match := range matches {
					if match.File == tc.expectedFile && (tc.expectedLineNum == 0 || match.LineNumber == tc.expectedLineNum) {
						found = true
						if tc.expectedLine != "" {
							assert.Equal(t, tc.expectedLine, match.Line)
						}
						if tc.expectedCtxBefore != nil {
							assert.Equal(t, tc.expectedCtxBefore, match.ContextBefore)
						}
						if tc.expectedCtxAfter != nil {
							assert.Equal(t, tc.expectedCtxAfter, match.ContextAfter)
						}
						break
					}
				}
				assert.True(t, found, "Expected match not found in results")
			}
			if tc.assertMatchDetails != nil {
				tc.assertMatchDetails(t, matches)
			}
		})
	}
}
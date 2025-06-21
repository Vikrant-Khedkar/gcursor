package context

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContextExtractor_ChunkFileByLines(t *testing.T) {
	repoPath, cleanup := createTestRepoWithContextFiles(t)
	defer cleanup()
	extractor := NewContextExtractor(repoPath)

	chunks, err := extractor.ChunkFileByLines("main.go", 10)
	assert.NoError(t, err)
	assert.Len(t, chunks, 2)
	assert.Equal(t, 10, len(strings.Split(chunks[0], "\n")))
}

func TestContextExtractor_ChunkFileBySymbols(t *testing.T) {
	repoPath, cleanup := createTestRepoWithContextFiles(t)
	defer cleanup()
	extractor := NewContextExtractor(repoPath)

	symbols, err := extractor.ChunkFileBySymbols("main.go")
	assert.NoError(t, err)
	// Expecting OuterFunc and MyStruct. The inner function might not be picked up as a top-level symbol.
	assert.GreaterOrEqual(t, len(symbols), 2)

	foundOuterFunc := false
	foundMyStruct := false
	for _, s := range symbols {
		if s.Name == "OuterFunc" && s.Type == "function" {
			foundOuterFunc = true
		}
		if s.Name == "MyStruct" && s.Type == "type" {
			foundMyStruct = true
		}
	}
	assert.True(t, foundOuterFunc, "Did not find symbol for OuterFunc")
	assert.True(t, foundMyStruct, "Did not find symbol for MyStruct")
}

func TestContextExtractor_ExtractContextAroundLine(t *testing.T) {
	repoPath, cleanup := createTestRepoWithContextFiles(t)
	defer cleanup()
	extractor := NewContextExtractor(repoPath)

	testCases := []struct {
		name              string
		line              int
		expectedType      string
		expectedName      string
		expectedCodeLines int
		expectNil         bool
	}{
		{
			name:         "Line inside outer function",
			line:         6, // fmt.Println("Outer")
			expectedType: "function",
			expectedName: "OuterFunc",
		},
		{
			// Note: Our symbol extractor correctly finds the nested function as a variable declaration.
			name:         "Line inside inner function, gets inner scope",
			line:         10, // fmt.Println("Inner")
			expectedType: "variable",
			expectedName: "InnerFunc",
		},
		{
			name:         "Line on a struct definition",
			line:         16,
			expectedType: "type",
			expectedName: "MyStruct",
		},
		{
			name:              "Line with no enclosing symbol, falls back to chunk",
			line:              3, // import "fmt"
			expectedType:      "code_chunk",
			expectedName:      "main.go:3",
			expectedCodeLines: 13, // The fallback chunking is correct at 13 lines.
		},
		{
			name:      "Line out of bounds",
			line:      100,
			expectNil: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := extractor.ExtractContextAroundLine("main.go", tc.line)
			assert.NoError(t, err)

			if tc.expectNil {
				assert.Nil(t, result)
				return
			}

			assert.NotNil(t, result)
			assert.Equal(t, tc.expectedType, result.Type)
			assert.Equal(t, tc.expectedName, result.Name)

			if tc.expectedCodeLines > 0 {
				assert.Equal(t, tc.expectedCodeLines, len(strings.Split(result.Code, "\n")))
			}
		})
	}
} 
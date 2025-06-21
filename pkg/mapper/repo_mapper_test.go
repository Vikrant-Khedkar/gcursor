package mapper

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRepoMapper_GetRepoMap(t *testing.T) {
	repoPath, cleanup := createTestRepo(t)
	defer cleanup()

	mapper, err := NewRepoMapper(repoPath)
	assert.NoError(t, err)

	repoMap := mapper.GetRepoMap()
	assert.NotNil(t, repoMap)

	// Check that ignored files are not in the symbol map
	_, mainGoOk := repoMap.Symbols[filepath.Join("main.go")]
	assert.True(t, mainGoOk, "main.go should be in the symbol map")

	_, readmeOk := repoMap.Symbols[filepath.Join("README.md")]
	assert.False(t, readmeOk, "README.md should be ignored and not in the symbol map")

	_, secretsOk := repoMap.Symbols[filepath.Join(".secrets")]
	assert.False(t, secretsOk, ".secrets should be ignored and not in the symbol map")

	// Check file tree for ignored files
	foundReadme := false
	for _, entry := range repoMap.FileTree {
		if entry.Path == "README.md" {
			foundReadme = true
			break
		}
	}
	assert.False(t, foundReadme, "README.md should not be in the file tree")

	// Check for extracted symbols
	mainGoSymbols, mainGoOk := repoMap.Symbols[filepath.Join("main.go")]
	assert.True(t, mainGoOk, "main.go should be in symbol map")
	if !assert.Len(t, mainGoSymbols, 1, "Should find one symbol in main.go") {
		// Log symbols for debugging if assertion fails
		t.Logf("Found symbols in main.go: %+v", mainGoSymbols)
	} else {
		assert.Equal(t, "main", mainGoSymbols[0].Name)
		assert.Equal(t, "function", mainGoSymbols[0].Type)
	}

	internalGoSymbols, internalGoOk := repoMap.Symbols[filepath.Join("internal", "utils.go")]
	assert.True(t, internalGoOk, "internal/utils.go should be in symbol map")
	if !assert.Len(t, internalGoSymbols, 1, "Should find one symbol in utils.go") {
		t.Logf("Found symbols in utils.go: %+v", internalGoSymbols)
	} else {
		assert.Equal(t, "UtilFunc", internalGoSymbols[0].Name)
		assert.Equal(t, "function", internalGoSymbols[0].Type)
	}
} 
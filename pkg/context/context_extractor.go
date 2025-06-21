package context

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/vikrant/gcursor/pkg/mapper"
)

// ContextResult represents a block of extracted context.
type ContextResult struct {
	Type string `json:"type"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// ContextExtractor provides methods for extracting contextual information from code.
type ContextExtractor struct {
	repoPath string
}

// NewContextExtractor creates a new extractor for the given repository path.
func NewContextExtractor(repoPath string) *ContextExtractor {
	return &ContextExtractor{repoPath: repoPath}
}

// ChunkFileByLines splits a file into chunks of a specified number of lines.
func (ce *ContextExtractor) ChunkFileByLines(filePath string, maxLines int) ([]string, error) {
	fullPath := filepath.Join(ce.repoPath, filePath)
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var chunks []string
	var currentChunk []string
	scanner := bufio.NewScanner(file)
	lineCount := 0

	for scanner.Scan() {
		currentChunk = append(currentChunk, scanner.Text())
		lineCount++
		if lineCount >= maxLines {
			chunks = append(chunks, strings.Join(currentChunk, "\n"))
			currentChunk = nil
			lineCount = 0
		}
	}

	if len(currentChunk) > 0 {
		chunks = append(chunks, strings.Join(currentChunk, "\n"))
	}

	return chunks, scanner.Err()
}

// ChunkFileBySymbols extracts all top-level symbols (functions, classes, etc.) from a file.
func (ce *ContextExtractor) ChunkFileBySymbols(filePath string) ([]mapper.SymbolInfo, error) {
	ext := filepath.Ext(filePath)
	fullPath := filepath.Join(ce.repoPath, filePath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, err
	}
	return mapper.ExtractSymbols(ext, content)
}

// ExtractContextAroundLine finds the smallest code block (like a function or class) surrounding a given line.
func (ce *ContextExtractor) ExtractContextAroundLine(filePath string, lineNum int) (*ContextResult, error) {
	fullPath := filepath.Join(ce.repoPath, filePath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(content), "\n")

	// Use tree-sitter to find the most specific enclosing block
	symbols, err := ce.ChunkFileBySymbols(filePath)
	if err == nil && len(symbols) > 0 {
		var bestSymbol *mapper.SymbolInfo
		minLen := -1

		for i := range symbols {
			s := &symbols[i]
			// lineNum is 1-indexed, StartLine/EndLine are 1-indexed
			if s.StartLine <= uint32(lineNum) && s.EndLine >= uint32(lineNum) {
				length := s.EndLine - s.StartLine
				if minLen == -1 || length < uint32(minLen) {
					minLen = int(length)
					bestSymbol = s
				}
			}
		}

		if bestSymbol != nil {
			return &ContextResult{
				Type: bestSymbol.Type,
				Name: bestSymbol.Name,
				Code: bestSymbol.Code,
			}, nil
		}
	}

	// Fallback for languages without symbol support or if no symbol is found
	contextDelta := 10
	targetLine0Indexed := lineNum - 1

	if !(0 <= targetLine0Indexed && targetLine0Indexed < len(lines)) {
		return nil, nil // Line number out of bounds
	}

	startChunk := targetLine0Indexed - contextDelta
	if startChunk < 0 {
		startChunk = 0
	}
	endChunk := targetLine0Indexed + contextDelta + 1
	if endChunk > len(lines) {
		endChunk = len(lines)
	}

	codeBlock := strings.Join(lines[startChunk:endChunk], "\n")
	return &ContextResult{
		Type: "code_chunk",
		Name: filepath.Base(filePath) + ":" + strconv.Itoa(lineNum),
		Code: codeBlock,
	}, nil
} 
package mapper

import (
	"context"
	"embed"
	"fmt"
	"log"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/python"
)

//go:embed queries/**
var queries embed.FS

// SymbolInfo contains information about a single extracted symbol.
type SymbolInfo struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	StartLine uint32 `json:"start_line"`
	EndLine   uint32 `json:"end_line"`
	Code      string `json:"code"`
	File      string `json:"file"`
}

// langMap maps file extensions to their corresponding tree-sitter language and language name
var langMap = map[string]struct {
	lang *sitter.Language
	name string
}{
	".go":  {golang.GetLanguage(), "go"},
	".py":  {python.GetLanguage(), "python"},
	".js":  {javascript.GetLanguage(), "javascript"},
	".jsx": {javascript.GetLanguage(), "javascript"},
}

// IsSupported checks if a file extension is supported for symbol extraction.
func IsSupported(ext string) bool {
	langInfo, ok := langMap[ext]
	return ok && langInfo.lang != nil
}

// ExtractSymbols parses code and extracts symbols based on tree-sitter queries.
func ExtractSymbols(fileExt string, content []byte) ([]SymbolInfo, error) {
	// Debug: Log the file extension being processed
	log.Printf("Processing file with extension: %s", fileExt)

	langInfo, supported := langMap[fileExt]
	if !supported || langInfo.lang == nil {
		return nil, fmt.Errorf("unsupported file type: %s", fileExt)
	}

	// Debug: Log the language found
	log.Printf("Language for extension %s: %s", fileExt, langInfo.name)

	queryFile := getLanguageQueryFile(fileExt)
	if queryFile == "" {
		return nil, fmt.Errorf("no query file found for language: %s", langInfo.name)
	}

	// Debug: Log the query file being used
	log.Printf("Using query file: %s", queryFile)

	queryBytes, err := queries.ReadFile(queryFile)
	if err != nil {
		return nil, fmt.Errorf("could not read embedded query file %s: %w", queryFile, err)
	}

	// Debug: Log the query content
	log.Printf("Query content for %s:\n%s", queryFile, string(queryBytes))

	parser := sitter.NewParser()
	parser.SetLanguage(langInfo.lang)
	defer parser.Close()

	tree, err := parser.ParseCtx(context.Background(), nil, content)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	defer tree.Close()

	// Debug: Print the AST for the root node
	log.Printf("AST for %s: %s", fileExt, tree.RootNode().String())

	query, err := sitter.NewQuery(queryBytes, langInfo.lang)
	if err != nil {
		return nil, fmt.Errorf("query compilation error: %w\nQuery: %s", err, string(queryBytes))
	}
	defer query.Close()

	// Debug: Log query patterns and captures
	patternCount := int(query.PatternCount())
	captureCount := int(query.CaptureCount())
	log.Printf("Query patterns: %d", patternCount)
	log.Printf("Query captures: %d", captureCount)
	for i := 0; i < captureCount; i++ {
		log.Printf("  Capture %d: %s", i, query.CaptureNameForId(uint32(i)))
	}

	return executeQuery(tree, content, query), nil
}

func getLanguageQueryFile(fileExt string) string {
	langInfo, supported := langMap[fileExt]
	if !supported || langInfo.name == "" {
		log.Printf("No language info for extension: %s", fileExt)
		return ""
	}

	// Map language names to query files
	queryMap := map[string]string{
		"go":         "queries/go/tags.scm",
		"python":     "queries/python/tags.scm",
		"javascript": "queries/javascript/tags.scm",
		"typescript": "queries/typescript/tags.scm",
		"ruby":       "queries/ruby/tags.scm",
		"rust":       "queries/rust/tags.scm",
	}

	queryFile, ok := queryMap[langInfo.name]
	if !ok {
		log.Printf("No query file found for language: %s", langInfo.name)
		return ""
	}

	// Debug: Log the query file being used
	log.Printf("Query file for language %s: %s", langInfo.name, queryFile)
	return queryFile
}

func executeQuery(tree *sitter.Tree, content []byte, query *sitter.Query) []SymbolInfo {
	qc := sitter.NewQueryCursor()
	qc.Exec(query, tree.RootNode())
	defer qc.Close()

	var symbols []SymbolInfo
	for {
		match, ok := qc.NextMatch()
		if !ok {
			break
		}
		match = qc.FilterPredicates(match, content)
		if len(match.Captures) == 0 {
			continue
		}

		var nameNode, bodyNode *sitter.Node
		var definitionType string

		for _, cap := range match.Captures {
			captureName := query.CaptureNameForId(cap.Index)
			if captureName == "name" {
				nameNode = cap.Node
			}
			if strings.HasPrefix(captureName, "definition.") {
				bodyNode = cap.Node
				definitionType = strings.Split(captureName, ".")[1]
			}
		}

		if nameNode == nil {
			continue // A symbol must have a name
		}
		if bodyNode == nil {
			bodyNode = nameNode // Fallback to name node if no body
		}

		symbols = append(symbols, SymbolInfo{
			Name:      nameNode.Content(content),
			Type:      definitionType,
			StartLine: bodyNode.StartPoint().Row + 1,
			EndLine:   bodyNode.EndPoint().Row + 1,
			Code:      bodyNode.Content(content),
		})
	}

	return symbols
}
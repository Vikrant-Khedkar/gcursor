package mapper

import (
	"context"
	"embed"
	"fmt"
	"path/filepath"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/ruby"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

//go:embed queries/*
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

var langMap = map[string]*sitter.Language{
	".go":   golang.GetLanguage(),
	".py":   python.GetLanguage(),
	".js":   javascript.GetLanguage(),
	".ts":   typescript.GetLanguage(),
	".jsx":  javascript.GetLanguage(),
	".tsx":  typescript.GetLanguage(),
	".rb":   ruby.GetLanguage(),
	".rs":   rust.GetLanguage(),
	".java": nil, // Placeholder for future support
	".c":    nil, // Placeholder for future support
	".cpp":  nil, // Placeholder for future support
	".h":    nil, // Placeholder for future support
}

// IsSupported checks if a file extension is supported for symbol extraction.
func IsSupported(ext string) bool {
	lang, ok := langMap[ext]
	return ok && lang != nil
}

// ExtractSymbols parses code and extracts symbols based on tree-sitter queries.
func ExtractSymbols(fileExt string, content []byte) ([]SymbolInfo, error) {
	lang, supported := langMap[fileExt]
	if !supported {
		return nil, fmt.Errorf("unsupported file type: %s", fileExt)
	}

	queryFile := getLanguageQueryFile(lang)
	if queryFile == "" {
		return nil, fmt.Errorf("no query file found for language: %s", lang)
	}

	queryBytes, err := queries.ReadFile(queryFile)
	if err != nil {
		return nil, fmt.Errorf("could not read embedded query file %s: %w", queryFile, err)
	}

	parser := sitter.NewParser()
	parser.SetLanguage(lang)
	defer parser.Close()

	tree, err := parser.ParseCtx(context.Background(), nil, content)
	if err != nil {
		return nil, err
	}
	defer tree.Close()

	query, err := sitter.NewQuery(queryBytes, lang)
	if err != nil {
		return nil, fmt.Errorf("query compilation error: %w", err)
	}
	defer query.Close()

	return executeQuery(tree, content, query), nil
}

func getLanguageQueryFile(lang *sitter.Language) string {
	var queryFileName string
	switch lang {
	case golang.GetLanguage():
		queryFileName = "go/tags.scm"
	case python.GetLanguage():
		queryFileName = "python/tags.scm"
	case javascript.GetLanguage():
		queryFileName = "javascript/tags.scm"
	case typescript.GetLanguage():
		queryFileName = "typescript/tags.scm"
	case ruby.GetLanguage():
		queryFileName = "ruby/tags.scm"
	case rust.GetLanguage():
		queryFileName = "rust/tags.scm"
	default:
		return ""
	}
	return filepath.Join("queries", queryFileName)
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
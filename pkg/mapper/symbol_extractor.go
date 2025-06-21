package mapper

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"path/filepath"
	"strings"
	"sync"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/c"
	"github.com/smacker/go-tree-sitter/cpp"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/java"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/ruby"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

//go:embed queries/*
var queryFS embed.FS

// SymbolInfo contains information about a single extracted symbol.
type SymbolInfo struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Subtype   string `json:"subtype,omitempty"`
	StartLine uint32 `json:"start_line"`
	EndLine   uint32 `json:"end_line"`
	Code      string `json:"code"`
	File      string `json:"file"`
}

var (
	// languageConfig maps file extensions to their tree-sitter language and query directory.
	languageConfig = map[string]struct {
		lang       *sitter.Language
		queryDir   string
		langString string
	}{
		".py":  {python.GetLanguage(), "python", "python"},
		".js":  {javascript.GetLanguage(), "javascript", "javascript"},
		".go":  {golang.GetLanguage(), "go", "go"},
		".rs":  {rust.GetLanguage(), "rust", "rust"},
		".ts":  {typescript.GetLanguage(), "typescript", "typescript"},
		".tsx": {typescript.GetLanguage(), "tsx", "tsx"}, // tsx uses typescript parser and queries
		".c":   {c.GetLanguage(), "c", "c"},
		".rb":  {ruby.GetLanguage(), "ruby", "ruby"},
		".java":{java.GetLanguage(), "java", "java"},
		".cpp": {cpp.GetLanguage(), "cpp", "cpp"},
		".cc":  {cpp.GetLanguage(), "cpp", "cpp"},
		".cxx": {cpp.GetLanguage(), "cpp", "cpp"},
		".hpp": {cpp.GetLanguage(), "cpp", "cpp"},
		".hxx": {cpp.GetLanguage(), "cpp", "cpp"},
	}

	// Caches for queries to avoid redundant work.
	// Parsers are NOT cached because they are stateful and not safe for concurrent use.
	queries = make(map[string]*sitter.Query)
	cacheMu sync.RWMutex
)

// IsSupported returns true if the file extension is supported for symbol extraction.
func IsSupported(ext string) bool {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	_, ok := languageConfig[ext]
	return ok
}

// getParser creates a new parser for a given language.
// It is important to create a new parser for each concurrent task,
// as parsers are not safe for concurrent use.
func getParser(lang *sitter.Language) *sitter.Parser {
	parser := sitter.NewParser()
	parser.SetLanguage(lang)
	return parser
}

func getQuery(ext string) (*sitter.Query, error) {
	cacheMu.RLock()
	config, ok := languageConfig[ext]
	if !ok {
		cacheMu.RUnlock()
		return nil, fmt.Errorf("unsupported extension: %s", ext)
	}

	query, ok := queries[ext]
	if ok {
		cacheMu.RUnlock()
		return query, nil
	}
	cacheMu.RUnlock() // Allow concurrent query loading

	// Lock for writing to the cache
	cacheMu.Lock()
	defer cacheMu.Unlock()
	// Double check if another goroutine loaded it while we were waiting for the lock
	query, ok = queries[ext]
	if ok {
		return query, nil
	}

	queryPath := filepath.Join("queries", config.queryDir)
	dirEntries, err := fs.ReadDir(queryFS, queryPath)
	if err != nil {
		return nil, fmt.Errorf("could not read query directory for %s: %w", config.langString, err)
	}

	var queryContent []byte
	for _, entry := range dirEntries {
		if strings.HasSuffix(entry.Name(), ".scm") {
			content, err := fs.ReadFile(queryFS, filepath.Join(queryPath, entry.Name()))
			if err != nil {
				log.Printf("Warning: could not read query file %s: %v", entry.Name(), err)
				continue
			}
			if len(queryContent) > 0 {
				queryContent = append(queryContent, '\n')
			}
			queryContent = append(queryContent, content...)
		}
	}

	if len(queryContent) == 0 {
		return nil, fmt.Errorf("no query files found for %s", config.langString)
	}

	newQuery, err := sitter.NewQuery(queryContent, config.lang)
	if err != nil {
		return nil, fmt.Errorf("could not compile query for %s: %w", config.langString, err)
	}

	queries[ext] = newQuery
	return newQuery, nil
}

// ExtractSymbols extracts all symbols from a given source code file.
func ExtractSymbols(ext string, sourceCode []byte) ([]SymbolInfo, error) {
	config, ok := languageConfig[ext]
	if !ok {
		return nil, fmt.Errorf("unsupported language extension: %s", ext)
	}

	parser := getParser(config.lang)
	tree, err := parser.ParseCtx(context.Background(), nil, sourceCode)
	if err != nil {
		return nil, fmt.Errorf("could not parse source code: %w", err)
	}
	defer tree.Close()

	query, err := getQuery(ext)
	if err != nil {
		return nil, err
	}

	qc := sitter.NewQueryCursor()
	qc.Exec(query, tree.RootNode())
	defer qc.Close()

	var symbols []SymbolInfo
	for {
		match, ok := qc.NextMatch()
		if !ok {
			break
		}
		match = qc.FilterPredicates(match, sourceCode)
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
			Name:      nameNode.Content(sourceCode),
			Type:      definitionType,
			StartLine: bodyNode.StartPoint().Row + 1,
			EndLine:   bodyNode.EndPoint().Row + 1,
			Code:      bodyNode.Content(sourceCode),
		})
	}

	return symbols, nil
} 
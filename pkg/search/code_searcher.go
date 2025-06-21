package search

import (
	"bufio"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"

	"github.com/bmatcuk/doublestar/v4"
	gitignore "github.com/sabhiram/go-gitignore"
)

// SearchOptions defines configuration for a search operation.
type SearchOptions struct {
	CaseSensitive      bool
	ContextLinesBefore int
	ContextLinesAfter  int
	UseGitignore       bool
}

// Match represents a single search result.
type Match struct {
	File          string   `json:"file"`
	LineNumber    int      `json:"line_number"`
	Line          string   `json:"line"`
	ContextBefore []string `json:"context_before"`
	ContextAfter  []string `json:"context_after"`
}

// CodeSearcher provides text search functionality across a repository.
type CodeSearcher struct {
	repoPath  string
	gitignore *gitignore.GitIgnore
}

// NewCodeSearcher creates a new CodeSearcher for the given repository path.
func NewCodeSearcher(repoPath string) (*CodeSearcher, error) {
	ignoreFile := filepath.Join(repoPath, ".gitignore")
	var ignorer *gitignore.GitIgnore
	if _, err := os.Stat(ignoreFile); err == nil {
		ignorer, err = gitignore.CompileIgnoreFile(ignoreFile)
		if err != nil {
			log.Printf("Warning: could not compile .gitignore file: %v", err)
		}
	}

	return &CodeSearcher{
		repoPath:  repoPath,
		gitignore: ignorer,
	}, nil
}

func (cs *CodeSearcher) shouldIgnore(path string) bool {
	if cs.gitignore != nil {
		// Use the path relative to the repo root for gitignore matching
		relPath, err := filepath.Rel(cs.repoPath, path)
		if err != nil {
			return false
		}
		// Convert to forward slashes for consistency, as gitignore patterns use them
		return cs.gitignore.MatchesPath(filepath.ToSlash(relPath))
	}
	return false
}

// isBinary checks if the file at the given path is likely a binary file.
// It does this by checking for null bytes in the first chunk of the file.
func isBinary(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()

	buffer := make([]byte, 1024)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return false, err
	}

	for i := 0; i < n; i++ {
		if buffer[i] == 0 {
			return true, nil // Found a null byte, likely binary
		}
	}

	return false, nil // No null bytes found, likely text
}

// Search performs a text search based on the query and options.
func (cs *CodeSearcher) Search(query, filePattern string, options *SearchOptions) ([]Match, error) {
	if options == nil {
		options = &SearchOptions{UseGitignore: true}
	}

	if !options.CaseSensitive {
		query = "(?i)" + query
	}
	regex, err := regexp.Compile(query)
	if err != nil {
		return nil, err
	}

	var matches []Match
	fsys := os.DirFS(cs.repoPath)

	err = fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		fullPath := filepath.Join(cs.repoPath, path)

		// Important: Check if the directory itself should be ignored
		if d.IsDir() {
			if options.UseGitignore && cs.shouldIgnore(fullPath) {
				return fs.SkipDir
			}
			return nil
		}

		// Now we only have files. Check if the file path should be ignored.
		if options.UseGitignore && cs.shouldIgnore(fullPath) {
			return nil
		}

		// Match pattern against the relative path. doublestar handles this correctly.
		matched, err := doublestar.Match(filePattern, path)
		if err != nil {
			log.Printf("Warning: invalid glob pattern: %v", err)
			return nil
		}

		if matched {
			// Skip binary files
			binary, err := isBinary(fullPath)
			if err != nil {
				log.Printf("Error checking file type %s: %v", fullPath, err)
				return nil
			}
			if binary {
				return nil
			}

			fileMatches, err := cs.searchInFile(fullPath, regex, options)
			if err != nil {
				log.Printf("Error searching in file %s: %v", fullPath, err)
			} else {
				matches = append(matches, fileMatches...)
			}
		}
		return nil
	})

	return matches, err
}

func (cs *CodeSearcher) searchInFile(path string, regex *regexp.Regexp, options *SearchOptions) ([]Match, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	var matches []Match
	for i, line := range lines {
		if regex.MatchString(line) {
			startCtxBefore := i - options.ContextLinesBefore
			if startCtxBefore < 0 {
				startCtxBefore = 0
			}
			contextBefore := lines[startCtxBefore:i]

			startCtxAfter := i + 1
			endCtxAfter := startCtxAfter + options.ContextLinesAfter
			if endCtxAfter > len(lines) {
				endCtxAfter = len(lines)
			}
			var contextAfter []string
			if startCtxAfter < len(lines) {
				contextAfter = lines[startCtxAfter:endCtxAfter]
			}

			// Use forward slashes for consistent output
			relPath, _ := filepath.Rel(cs.repoPath, path)
			matches = append(matches, Match{
				File:          filepath.ToSlash(relPath),
				LineNumber:    i + 1,
				Line:          line,
				ContextBefore: contextBefore,
				ContextAfter:  contextAfter,
			})
		}
	}
	return matches, nil
}

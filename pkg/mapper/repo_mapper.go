package mapper

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	gitignore "github.com/sabhiram/go-gitignore"
)

// RepoMap contains the complete symbol and file structure of a repository.
type RepoMap struct {
	FileTree []FileTreeEntry         `json:"file_tree"`
	Symbols  map[string][]SymbolInfo `json:"symbols"`
}

// FileTreeEntry represents a single file or directory in the repository file tree.
type FileTreeEntry struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

type symbolMapEntry struct {
	mtime   time.Time
	symbols []SymbolInfo
}

// RepoMapper scans a repository and builds a map of its symbols.
type RepoMapper struct {
	repoPath      string
	symbolMap     map[string]symbolMapEntry
	mapMutex      sync.RWMutex
	gitignore     *gitignore.GitIgnore
	isScanning    bool
	scanMutex     sync.Mutex
	lastScanTime  time.Time
	scanWaitGroup sync.WaitGroup
}

// NewRepoMapper creates a new mapper for the given repository path.
func NewRepoMapper(repoPath string) (*RepoMapper, error) {
	ignoreFile := filepath.Join(repoPath, ".gitignore")
	var ignorer *gitignore.GitIgnore
	if _, err := os.Stat(ignoreFile); err == nil {
		ignorer, err = gitignore.CompileIgnoreFile(ignoreFile)
		if err != nil {
			log.Printf("Warning: could not compile .gitignore file: %v", err)
		}
	}

	return &RepoMapper{
		repoPath:  repoPath,
		symbolMap: make(map[string]symbolMapEntry),
		gitignore: ignorer,
	}, nil
}

func (rm *RepoMapper) shouldIgnore(path string) bool {
	if strings.Contains(path, ".git") {
		return true
	}
	if rm.gitignore != nil {
		relPath, err := filepath.Rel(rm.repoPath, path)
		if err != nil {
			return false
		}
		return rm.gitignore.MatchesPath(relPath)
	}
	return false
}

// GetRepoMap performs an incremental scan and returns the full repository map.
func (rm *RepoMapper) GetRepoMap() *RepoMap {
	rm.scanRepo()

	rm.mapMutex.RLock()
	defer rm.mapMutex.RUnlock()

	// Flatten symbol map for the response
	symbols := make(map[string][]SymbolInfo)
	for path, entry := range rm.symbolMap {
		symbols[path] = entry.symbols
	}

	return &RepoMap{
		FileTree: rm.getFileTree(),
		Symbols:  symbols,
	}
}

func (rm *RepoMapper) getFileTree() []FileTreeEntry {
	var tree []FileTreeEntry
	trackedDirs := make(map[string]struct{})

	filepath.WalkDir(rm.repoPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if rm.shouldIgnore(path) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if path == rm.repoPath {
			return nil
		}

		relPath, _ := filepath.Rel(rm.repoPath, path)

		// Add parent directories
		parent := filepath.Dir(relPath)
		if parent != "." {
			current := ""
			for _, part := range strings.Split(parent, string(filepath.Separator)) {
				current = filepath.Join(current, part)
				if _, ok := trackedDirs[current]; !ok {
					tree = append(tree, FileTreeEntry{
						Path:  current,
						Name:  filepath.Base(current),
						IsDir: true,
					})
					trackedDirs[current] = struct{}{}
				}
			}
		}

		if d.IsDir() {
			if _, ok := trackedDirs[relPath]; !ok {
				tree = append(tree, FileTreeEntry{Path: relPath, Name: d.Name(), IsDir: true})
				trackedDirs[relPath] = struct{}{}
			}
		} else {
			info, _ := d.Info()
			tree = append(tree, FileTreeEntry{
				Path:  relPath,
				Name:  d.Name(),
				IsDir: false,
				Size:  info.Size(),
			})
		}
		return nil
	})
	return tree
}

func (rm *RepoMapper) scanRepo() {
	rm.scanMutex.Lock()
	if rm.isScanning {
		rm.scanMutex.Unlock()
		rm.scanWaitGroup.Wait()
		return
	}
	rm.isScanning = true
	rm.scanWaitGroup.Add(1)
	rm.scanMutex.Unlock()

	defer func() {
		rm.scanMutex.Lock()
		rm.isScanning = false
		rm.lastScanTime = time.Now()
		rm.scanMutex.Unlock()
		rm.scanWaitGroup.Done()
	}()

	var wg sync.WaitGroup
	filepath.WalkDir(rm.repoPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			log.Printf("Error walking path %s: %v", path, err)
			return nil
		}

		if rm.shouldIgnore(path) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !d.IsDir() && IsSupported(filepath.Ext(path)) {
			wg.Add(1)
			go func(filePath string) {
				defer wg.Done()
				rm.scanFile(filePath)
			}(path)
		}
		return nil
	})
	wg.Wait()
}

func (rm *RepoMapper) scanFile(path string) {
	info, err := os.Stat(path)
	if err != nil {
		return
	}

	relPath, _ := filepath.Rel(rm.repoPath, path)
	mtime := info.ModTime()

	rm.mapMutex.RLock()
	entry, ok := rm.symbolMap[relPath]
	rm.mapMutex.RUnlock()

	if ok && !mtime.After(entry.mtime) {
		return // File hasn't changed, skip.
	}

	content, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Error reading file %s: %v", path, err)
		return
	}

	symbols, err := ExtractSymbols(filepath.Ext(path), content)
	if err != nil {
		log.Printf("Error extracting symbols from %s: %v", path, err)
		return
	}

	for i := range symbols {
		symbols[i].File = relPath
	}

	rm.mapMutex.Lock()
	rm.symbolMap[relPath] = symbolMapEntry{
		mtime:   mtime,
		symbols: symbols,
	}
	rm.mapMutex.Unlock()
} 
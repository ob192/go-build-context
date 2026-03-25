package builder

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

type GitIgnorer struct {
	patterns []gitignore.Pattern
	rootDir  string
}

func NewGitIgnorer(rootDir, customFile string) *GitIgnorer {
	gi := &GitIgnorer{
		rootDir:  rootDir,
		patterns: make([]gitignore.Pattern, 0),
	}

	// Load custom gitignore file if specified
	if customFile != "" {
		gi.loadPatterns(customFile)
	} else {
		// Load .gitignore from root directory
		gitignorePath := filepath.Join(rootDir, ".gitignore")
		if _, err := os.Stat(gitignorePath); err == nil {
			gi.loadPatterns(gitignorePath)
		}
	}

	// Add default patterns
	gi.addDefaultPatterns()

	return gi
}

func (gi *GitIgnorer) loadPatterns(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	domain := []string{filepath.Dir(filePath)}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		pattern := gitignore.ParsePattern(line, domain)
		gi.patterns = append(gi.patterns, pattern)
	}

	return scanner.Err()
}

func (gi *GitIgnorer) addDefaultPatterns() {
	defaultPatterns := []string{
		".git/",
		".gitignore",
		"node_modules/",
		"vendor/",
		"*.pyc",
		"__pycache__/",
		".DS_Store",
		"Thumbs.db",
	}

	domain := []string{gi.rootDir}
	for _, pattern := range defaultPatterns {
		gi.patterns = append(gi.patterns, gitignore.ParsePattern(pattern, domain))
	}
}

func (gi *GitIgnorer) ShouldIgnore(path string, isDir bool) bool {
	relPath, err := filepath.Rel(gi.rootDir, path)
	if err != nil {
		return false
	}

	// Convert to forward slashes for gitignore matching
	relPath = filepath.ToSlash(relPath)

	// Split path into parts
	parts := strings.Split(relPath, "/")

	matcher := gitignore.NewMatcher(gi.patterns)
	return matcher.Match(parts, isDir)
}

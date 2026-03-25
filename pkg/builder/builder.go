package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yourusername/go-build-context/internal/utils"
	"github.com/yourusername/go-build-context/pkg/converter"
)

type Config struct {
	RootDir       string
	GitignoreFile string
	TokenBudget   int
	Verbose       bool
	AutoConvert   bool
}

type Builder struct {
	config  *Config
	ignorer *GitIgnorer
	stats   *Stats
}

type Stats struct {
	TotalFiles     int
	TotalDirs      int
	TotalBytes     int64
	TotalTokens    int
	ConvertedFiles int
	SkippedFiles   int
}

func NewBuilder(config *Config) *Builder {
	return &Builder{
		config:  config,
		ignorer: NewGitIgnorer(config.RootDir, config.GitignoreFile),
		stats:   &Stats{},
	}
}

func (b *Builder) Build() (string, error) {
	var result strings.Builder

	// Write header
	result.WriteString(fmt.Sprintf("# Context for: %s\n\n", b.config.RootDir))

	// Build directory tree
	tree, err := b.buildTree(b.config.RootDir, "")
	if err != nil {
		return "", err
	}

	result.WriteString("## Directory Structure\n\n")
	result.WriteString("```\n")
	result.WriteString(tree)
	result.WriteString("```\n\n")

	// Build file contents
	result.WriteString("## File Contents\n\n")
	contents, err := b.buildContents(b.config.RootDir)
	if err != nil {
		return "", err
	}
	result.WriteString(contents)

	// Write stats
	result.WriteString(b.buildStats())

	// Check token budget
	if b.config.TokenBudget > 0 && b.stats.TotalTokens > b.config.TokenBudget {
		fmt.Fprintf(os.Stderr, "⚠️  Warning: Token count (%d) exceeds budget (%d)\n",
			b.stats.TotalTokens, b.config.TokenBudget)
	}

	return result.String(), nil
}

func (b *Builder) buildTree(dir, prefix string) (string, error) {
	var result strings.Builder

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}

	// Filter and sort entries
	var filteredEntries []os.DirEntry
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if b.ignorer.ShouldIgnore(path, entry.IsDir()) {
			continue
		}
		filteredEntries = append(filteredEntries, entry)
	}

	sort.Slice(filteredEntries, func(i, j int) bool {
		if filteredEntries[i].IsDir() != filteredEntries[j].IsDir() {
			return filteredEntries[i].IsDir()
		}
		return filteredEntries[i].Name() < filteredEntries[j].Name()
	})

	for i, entry := range filteredEntries {
		isLast := i == len(filteredEntries)-1
		connector := "├── "
		if isLast {
			connector = "└── "
		}

		name := entry.Name()
		if entry.IsDir() {
			name += "/"
			b.stats.TotalDirs++
		} else {
			b.stats.TotalFiles++
		}

		result.WriteString(prefix + connector + name + "\n")

		if entry.IsDir() {
			subPrefix := prefix
			if isLast {
				subPrefix += "    "
			} else {
				subPrefix += "│   "
			}

			subTree, err := b.buildTree(filepath.Join(dir, entry.Name()), subPrefix)
			if err != nil {
				return "", err
			}
			result.WriteString(subTree)
		}
	}

	return result.String(), nil
}

func (b *Builder) buildContents(dir string) (string, error) {
	var result strings.Builder

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if b.ignorer.ShouldIgnore(path, false) {
			b.stats.SkippedFiles++
			return nil
		}

		relPath, _ := filepath.Rel(b.config.RootDir, path)

		// Check if it's an Office file that should be converted
		ext := strings.ToLower(filepath.Ext(path))
		if b.config.AutoConvert && (ext == ".docx" || ext == ".pptx" || ext == ".xlsx") {
			content, err := b.convertOfficeFile(path)
			if err != nil {
				if b.config.Verbose {
					fmt.Fprintf(os.Stderr, "Warning: failed to convert %s: %v\n", relPath, err)
				}
				// Fall through to treat as binary
			} else {
				result.WriteString(fmt.Sprintf("--- %s [converted] ---\n", relPath))
				result.WriteString(content)
				result.WriteString("\n\n")
				b.stats.ConvertedFiles++
				b.stats.TotalBytes += int64(len(content))
				b.stats.TotalTokens += EstimateTokens(content)
				return nil
			}
		}

		// Check if file is binary
		if utils.IsBinaryFile(path) {
			if b.config.Verbose {
				fmt.Fprintf(os.Stderr, "Skipping binary file: %s\n", relPath)
			}
			b.stats.SkippedFiles++
			return nil
		}

		// Read and add text file
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		result.WriteString(fmt.Sprintf("--- %s ---\n", relPath))
		result.WriteString(string(content))
		result.WriteString("\n\n")

		b.stats.TotalBytes += int64(len(content))
		b.stats.TotalTokens += EstimateTokens(string(content))

		return nil
	})

	return result.String(), err
}

func (b *Builder) convertOfficeFile(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".docx":
		return converter.ConvertDOCX(path)
	case ".pptx":
		return converter.ConvertPPTX(path)
	case ".xlsx":
		return converter.ConvertXLSX(path)
	default:
		return "", fmt.Errorf("unsupported format: %s", ext)
	}
}

func (b *Builder) buildStats() string {
	var result strings.Builder

	result.WriteString("## Statistics\n\n")
	result.WriteString(fmt.Sprintf("- **Total Files**: %d\n", b.stats.TotalFiles))
	result.WriteString(fmt.Sprintf("- **Total Directories**: %d\n", b.stats.TotalDirs))
	result.WriteString(fmt.Sprintf("- **Converted Files**: %d\n", b.stats.ConvertedFiles))
	result.WriteString(fmt.Sprintf("- **Skipped Files**: %d\n", b.stats.SkippedFiles))
	result.WriteString(fmt.Sprintf("- **Total Size**: %.2f KB\n", float64(b.stats.TotalBytes)/1024))
	result.WriteString(fmt.Sprintf("- **Estimated Tokens**: %d\n", b.stats.TotalTokens))

	if b.config.TokenBudget > 0 {
		percentage := float64(b.stats.TotalTokens) / float64(b.config.TokenBudget) * 100
		result.WriteString(fmt.Sprintf("- **Budget Usage**: %.1f%% (%d / %d)\n",
			percentage, b.stats.TotalTokens, b.config.TokenBudget))
	}

	return result.String()
}

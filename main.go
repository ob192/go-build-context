package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// ContextBuilder traverses a directory tree and produces LLM-ready context output.
type ContextBuilder struct {
	rootDir          string
	ignoredDirs      map[string]bool
	ignoredFiles     map[string]bool
	includePatterns  []string
	maxFileSizeBytes int64
	includeTree      bool
	includeContent   bool
	skipBinary       bool
}

// FileConfig maps to the JSON configuration file schema.
type FileConfig struct {
	RootDir          string   `json:"root_dir"`
	OutputFile       string   `json:"output"`
	IgnoreDirs       []string `json:"ignore_dirs"`
	IgnoreFiles      []string `json:"ignore_files"`
	IncludePatterns  []string `json:"include_patterns"`
	MaxFileSizeBytes int64    `json:"max_file_size"`
	IncludeTree      *bool    `json:"include_tree"`
	IncludeContent   *bool    `json:"include_content"`
	SkipBinary       *bool    `json:"skip_binary"`
}

// dirEntry holds metadata for a single directory entry during tree building.
type dirEntry struct {
	name  string
	path  string
	isDir bool
}

var defaultIgnoredDirs = []string{
	"__pycache__", ".git", ".svn", ".hg", "node_modules",
	".venv", "venv", "env", ".env", "dist", "build",
	".idea", ".vscode", ".pytest_cache", ".mypy_cache",
	"htmlcov", ".coverage", "coverage", ".tox",
	"target", "out", "bin", "obj",
}

var defaultIgnoredFiles = []string{
	".DS_Store", "Thumbs.db", ".gitignore", ".dockerignore",
	"*.pyc", "*.pyo", "*.pyd", "*.so", "*.dll", "*.dylib",
	"*.egg-info", "*.lock", "package-lock.json",
}

var knownBinaryExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".bmp": true, ".ico": true, ".pdf": true, ".zip": true,
	".tar": true, ".gz": true, ".bz2": true, ".xz": true,
	".rar": true, ".exe": true, ".bin": true, ".dat": true,
	".db": true, ".sqlite": true, ".mp3": true, ".mp4": true,
	".avi": true, ".mov": true, ".woff": true, ".woff2": true,
	".ttf": true, ".eot": true, ".svg": true,
}

// NewContextBuilder constructs a ContextBuilder with merged default and user-provided settings.
func NewContextBuilder(
	rootDir string,
	extraIgnoredDirs []string,
	extraIgnoredFiles []string,
	includePatterns []string,
	maxFileSizeBytes int64,
	includeTree bool,
	includeContent bool,
	skipBinary bool,
) (*ContextBuilder, error) {

	absRootDir, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("invalid root directory %q: %w", rootDir, err)
	}

	ignoredDirs := toSet(append(defaultIgnoredDirs, extraIgnoredDirs...))
	ignoredFiles := toSet(append(defaultIgnoredFiles, extraIgnoredFiles...))

	if len(includePatterns) == 0 {
		includePatterns = []string{"*"}
	}

	return &ContextBuilder{
		rootDir:          absRootDir,
		ignoredDirs:      ignoredDirs,
		ignoredFiles:     ignoredFiles,
		includePatterns:  includePatterns,
		maxFileSizeBytes: maxFileSizeBytes,
		includeTree:      includeTree,
		includeContent:   includeContent,
		skipBinary:       skipBinary,
	}, nil
}

// toSet converts a string slice into a set (map[string]bool).
func toSet(items []string) map[string]bool {

	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}

// matchesAnyPattern returns true if name matches any pattern or equals it literally.
func matchesAnyPattern(name string, patterns map[string]bool) bool {

	for pattern := range patterns {
		if pattern == name {
			return true
		}
		if matched, err := filepath.Match(pattern, name); err == nil && matched {
			return true
		}
	}
	return false
}

// shouldSkipDir returns true if the directory should be excluded from traversal.
func (cb *ContextBuilder) shouldSkipDir(name string) bool {

	return matchesAnyPattern(name, cb.ignoredDirs)
}

// shouldSkipFile returns true if the file should be excluded from output.
func (cb *ContextBuilder) shouldSkipFile(name string) bool {

	if matchesAnyPattern(name, cb.ignoredFiles) {
		return true
	}

	if !cb.matchesIncludePatterns(name) {
		return true
	}

	if cb.skipBinary {
		ext := strings.ToLower(filepath.Ext(name))
		if knownBinaryExtensions[ext] {
			return true
		}
	}

	return false
}

// matchesIncludePatterns returns true if the filename matches at least one include pattern.
func (cb *ContextBuilder) matchesIncludePatterns(name string) bool {

	for _, pattern := range cb.includePatterns {
		if matched, err := filepath.Match(pattern, name); err == nil && matched {
			return true
		}
	}
	return false
}

// looksLikeBinaryFile reads the first 8 KB of a file and checks for null bytes.
func looksLikeBinaryFile(path string) bool {

	f, err := os.Open(path)
	if err != nil {
		return true
	}
	defer f.Close()

	sample := make([]byte, 8192)
	bytesRead, err := f.Read(sample)
	if err != nil && err != io.EOF {
		return true
	}

	for _, b := range sample[:bytesRead] {
		if b == 0 {
			return true
		}
	}
	return false
}

// readFileContent returns the file's text content, or a descriptive placeholder on failure.
func (cb *ContextBuilder) readFileContent(path string) string {

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("[Error stating file: %v]", err)
	}

	if info.Size() > cb.maxFileSizeBytes {
		return fmt.Sprintf("[File too large to include: %d bytes]", info.Size())
	}

	if cb.skipBinary && looksLikeBinaryFile(path) {
		return "[Binary file — content omitted]"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("[Error reading file: %v]", err)
	}

	return string(data)
}

// BuildTree returns a tree-style string representation of the directory structure.
func (cb *ContextBuilder) BuildTree() string {

	lines := []string{filepath.Base(cb.rootDir) + "/"}

	var walk func(dir, prefix string)
	walk = func(dir, prefix string) {
		rawEntries, err := os.ReadDir(dir)
		if err != nil {
			return
		}

		var entries []dirEntry
		for _, e := range rawEntries {
			if e.IsDir() && cb.shouldSkipDir(e.Name()) {
				continue
			}
			if !e.IsDir() && cb.shouldSkipFile(e.Name()) {
				continue
			}
			entries = append(entries, dirEntry{
				name:  e.Name(),
				path:  filepath.Join(dir, e.Name()),
				isDir: e.IsDir(),
			})
		}

		// Sort: directories first, then files; both alphabetically.
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].isDir != entries[j].isDir {
				return entries[i].isDir
			}
			return entries[i].name < entries[j].name
		})

		for i, entry := range entries {
			isLast := i == len(entries)-1

			connector := "├── "
			childPrefix := prefix + "│   "
			if isLast {
				connector = "└── "
				childPrefix = prefix + "    "
			}

			lines = append(lines, prefix+connector+entry.name)

			if entry.isDir {
				walk(entry.path, childPrefix)
			}
		}
	}

	walk(cb.rootDir, "")
	return strings.Join(lines, "\n")
}

// BuildContext assembles the full LLM context string.
func (cb *ContextBuilder) BuildContext() string {

	var sb strings.Builder

	projectName := filepath.Base(cb.rootDir)
	sb.WriteString(fmt.Sprintf("# Project Context: %s\n", projectName))
	sb.WriteString(fmt.Sprintf("\nRoot Directory: %s\n", cb.rootDir))

	if cb.includeTree {
		sb.WriteString("\n## Directory Structure\n\n```\n")
		sb.WriteString(cb.BuildTree())
		sb.WriteString("\n```\n")
	}

	if cb.includeContent {
		sb.WriteString("\n## File Contents\n")

		_ = filepath.WalkDir(cb.rootDir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil
			}

			if entry.IsDir() {
				if path != cb.rootDir && cb.shouldSkipDir(entry.Name()) {
					return filepath.SkipDir
				}
				return nil
			}

			if cb.shouldSkipFile(entry.Name()) {
				return nil
			}

			relPath, _ := filepath.Rel(cb.rootDir, path)
			ext := strings.TrimPrefix(filepath.Ext(entry.Name()), ".")

			sb.WriteString(fmt.Sprintf("\n### %s\n", relPath))
			sb.WriteString(fmt.Sprintf("```%s\n", ext))
			sb.WriteString(cb.readFileContent(path))
			sb.WriteString("\n```\n")

			return nil
		})
	}

	return sb.String()
}

// SaveContext writes the built context to the given output file path.
func (cb *ContextBuilder) SaveContext(outputPath string) error {

	context := cb.BuildContext()

	if dir := filepath.Dir(outputPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("failed to create output directory %q: %w", dir, err)
		}
	}

	if err := os.WriteFile(outputPath, []byte(context), 0o644); err != nil {
		return fmt.Errorf("failed to write output file %q: %w", outputPath, err)
	}

	fmt.Printf("Context saved to: %s\n", outputPath)
	fmt.Printf("Context size:     %d characters\n", len(context))
	return nil
}

// derefBoolOrDefault returns the value of a *bool, falling back to defaultVal if nil.
func derefBoolOrDefault(ptr *bool, defaultVal bool) bool {

	if ptr == nil {
		return defaultVal
	}
	return *ptr
}

// newBuilderFromFileConfig constructs a ContextBuilder from a parsed FileConfig.
func newBuilderFromFileConfig(cfg FileConfig) (*ContextBuilder, string, error) {

	if cfg.RootDir == "" {
		cfg.RootDir = "."
	}
	if cfg.OutputFile == "" {
		cfg.OutputFile = "llm_context.txt"
	}
	if cfg.MaxFileSizeBytes == 0 {
		cfg.MaxFileSizeBytes = 1_000_000
	}

	builder, err := NewContextBuilder(
		cfg.RootDir,
		cfg.IgnoreDirs,
		cfg.IgnoreFiles,
		cfg.IncludePatterns,
		cfg.MaxFileSizeBytes,
		derefBoolOrDefault(cfg.IncludeTree, true),
		derefBoolOrDefault(cfg.IncludeContent, true),
		derefBoolOrDefault(cfg.SkipBinary, true),
	)
	return builder, cfg.OutputFile, err
}

func main() {

	var (
		configPath         string
		rootDir            string
		outputFile         string
		ignoreDirsCSV      string
		ignoreFilesCSV     string
		includePatternsCSV string
		maxFileSizeBytes   int64
		treeOnly           bool
		noTree             bool
		includeBinary      bool
	)

	rootCmd := &cobra.Command{
		Use:   "go-build-context [root-dir]",
		Short: "Build LLM context from a directory tree",
		Long: `go-build-context traverses a directory and produces a structured text file
suitable for use as context when prompting large language models.

It can emit a directory tree, full file contents, or both.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  go-build-context --root ./myproject --output context.txt
  go-build-context --root . --include "*.go,*.md" --output context.txt
  go-build-context --root . --ignore-dir "data,notebooks" --output context.txt
  go-build-context --root . --tree-only --output tree.txt
  go-build-context --config config.json`,
		RunE: func(cmd *cobra.Command, args []string) error {

			// Allow positional argument as root directory.
			if len(args) == 1 && !cmd.Flags().Changed("root") {
				rootDir = args[0]
			}

			var builder *ContextBuilder
			var err error

			if configPath != "" {
				fmt.Printf("Loading configuration from: %s\n", configPath)

				data, readErr := os.ReadFile(configPath)
				if readErr != nil {
					return fmt.Errorf("cannot read config file: %w", readErr)
				}

				var cfg FileConfig
				if jsonErr := json.Unmarshal(data, &cfg); jsonErr != nil {
					return fmt.Errorf("cannot parse config file: %w", jsonErr)
				}

				builder, outputFile, err = newBuilderFromFileConfig(cfg)
			} else {
				ignoredDirs := splitCSV(ignoreDirsCSV)
				ignoredFiles := splitCSV(ignoreFilesCSV)
				includePatterns := splitCSV(includePatternsCSV)

				builder, err = NewContextBuilder(
					rootDir,
					ignoredDirs,
					ignoredFiles,
					includePatterns,
					maxFileSizeBytes,
					!noTree,
					!treeOnly,
					!includeBinary,
				)
			}

			if err != nil {
				return err
			}

			return builder.SaveContext(outputFile)
		},
	}

	flags := rootCmd.Flags()
	flags.StringVar(&configPath, "config", "", "Path to a JSON config file")
	flags.StringVar(&rootDir, "root", ".", "Root directory to traverse")
	flags.StringVar(&outputFile, "output", "llm_context.txt", "Output file path")
	flags.StringVar(&ignoreDirsCSV, "ignore-dir", "", "Comma-separated directory patterns to ignore")
	flags.StringVar(&ignoreFilesCSV, "ignore-file", "", "Comma-separated file patterns to ignore")
	flags.StringVar(&includePatternsCSV, "include", "", `Comma-separated file patterns to include (e.g. "*.go,*.md")`)
	flags.Int64Var(&maxFileSizeBytes, "max-size", 1_000_000, "Maximum file size to include, in bytes")
	flags.BoolVar(&treeOnly, "tree-only", false, "Include only the directory tree (no file contents)")
	flags.BoolVar(&noTree, "no-tree", false, "Omit the directory tree")
	flags.BoolVar(&includeBinary, "include-binary", false, "Attempt to include binary file contents")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// splitCSV splits a comma-separated string into a trimmed slice, ignoring empty values.
func splitCSV(s string) []string {

	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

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

const Version = "1.0.0"

// ===========================
// Office File Conversion
// ===========================

var knownOfficeExtensions = map[string]bool{
	".docx": true,
	".pptx": true,
	".xlsx": true,
}

// ConvertFile is a placeholder - you'll need to import your actual converter package
func ConvertFile(inputPath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(inputPath))

	// Import your converter package functions here
	switch ext {
	case ".docx":
		return convertDOCX(inputPath)
	case ".pptx":
		return convertPPTX(inputPath)
	case ".xlsx":
		return convertXLSX(inputPath)
	default:
		return "", fmt.Errorf("unsupported file format: %s", ext)
	}
}

// Placeholder converter functions - replace with actual implementations
func convertDOCX(path string) (string, error) {
	// TODO: Implement or import from converter package
	return fmt.Sprintf("[DOCX content from %s]", path), nil
}

func convertPPTX(path string) (string, error) {
	// TODO: Implement or import from converter package
	return fmt.Sprintf("[PPTX content from %s]", path), nil
}

func convertXLSX(path string) (string, error) {
	// TODO: Implement or import from converter package
	return fmt.Sprintf("[XLSX content from %s]", path), nil
}

// ===========================
// Context Builder (Original Logic)
// ===========================

type ContextBuilder struct {
	rootDir          string
	ignoredDirs      map[string]bool
	ignoredFiles     map[string]bool
	includePatterns  []string
	maxFileSizeBytes int64
	includeTree      bool
	includeContent   bool
	skipBinary       bool
	autoConvert      bool // NEW: Auto-convert Office files
	verbose          bool // NEW: Verbose output
}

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
	AutoConvert      *bool    `json:"auto_convert"`
}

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

func NewContextBuilder(
	rootDir string,
	extraIgnoredDirs []string,
	extraIgnoredFiles []string,
	includePatterns []string,
	maxFileSizeBytes int64,
	includeTree bool,
	includeContent bool,
	skipBinary bool,
	autoConvert bool,
	verbose bool,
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
		autoConvert:      autoConvert,
		verbose:          verbose,
	}, nil
}

func toSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}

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

func (cb *ContextBuilder) shouldSkipDir(name string) bool {
	return matchesAnyPattern(name, cb.ignoredDirs)
}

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

func (cb *ContextBuilder) matchesIncludePatterns(name string) bool {
	for _, pattern := range cb.includePatterns {
		if matched, err := filepath.Match(pattern, name); err == nil && matched {
			return true
		}
	}
	return false
}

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

func (cb *ContextBuilder) readFileContent(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("[Error stating file: %v]", err)
	}

	if info.Size() > cb.maxFileSizeBytes {
		return fmt.Sprintf("[File too large to include: %d bytes]", info.Size())
	}

	// NEW: Auto-convert Office files
	if cb.autoConvert {
		ext := strings.ToLower(filepath.Ext(path))
		if knownOfficeExtensions[ext] {
			content, err := ConvertFile(path)
			if err != nil {
				if cb.verbose {
					fmt.Fprintf(os.Stderr, "Warning: failed to convert %s: %v\n", path, err)
				}
				return fmt.Sprintf("[Failed to convert Office file: %v]", err)
			}
			return content
		}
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

			// Add [converted] marker for Office files
			if cb.autoConvert && knownOfficeExtensions["."+strings.ToLower(ext)] {
				sb.WriteString("[converted]\n")
			}

			sb.WriteString(fmt.Sprintf("```%s\n", ext))
			sb.WriteString(cb.readFileContent(path))
			sb.WriteString("\n```\n")

			return nil
		})
	}

	return sb.String()
}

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

func derefBoolOrDefault(ptr *bool, defaultVal bool) bool {
	if ptr == nil {
		return defaultVal
	}
	return *ptr
}

func newBuilderFromFileConfig(cfg FileConfig, verbose bool) (*ContextBuilder, string, error) {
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
		derefBoolOrDefault(cfg.AutoConvert, true),
		verbose,
	)
	return builder, cfg.OutputFile, err
}

// ===========================
// Convert Mode Functions
// ===========================

func handleConvertMode(inputFile, convertDir, convertOutput string, verbose bool) error {
	if convertDir != "" {
		// Batch conversion mode
		absDir, err := filepath.Abs(convertDir)
		if err != nil {
			return fmt.Errorf("error resolving directory: %w", err)
		}

		outputDir := absDir
		if convertOutput != "" {
			outputDir = convertOutput
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return fmt.Errorf("error creating output directory: %w", err)
			}
		}

		if verbose {
			fmt.Fprintf(os.Stderr, "Converting Office files in: %s\n", absDir)
			fmt.Fprintf(os.Stderr, "Output directory: %s\n", outputDir)
		}

		count, err := convertDirectory(absDir, outputDir, verbose)
		if err != nil {
			return fmt.Errorf("error during batch conversion: %w", err)
		}

		fmt.Printf("✅ Converted %d files\n", count)
		return nil
	}

	// Single file conversion mode
	if inputFile == "" {
		return fmt.Errorf("file argument required in convert mode")
	}

	absFile, err := filepath.Abs(inputFile)
	if err != nil {
		return fmt.Errorf("error resolving file path: %w", err)
	}

	if _, err := os.Stat(absFile); err != nil {
		return err
	}

	outputDir := filepath.Dir(absFile)
	if convertOutput != "" {
		outputDir = convertOutput
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("error creating output directory: %w", err)
		}
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Converting: %s\n", absFile)
	}

	outputPath, err := convertFile(absFile, outputDir)
	if err != nil {
		return fmt.Errorf("error converting file: %w", err)
	}

	fmt.Printf("✅ Converted: %s\n", outputPath)
	return nil
}

func convertDirectory(dir, outputDir string, verbose bool) (int, error) {
	count := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".pptx" || ext == ".xlsx" || ext == ".docx" {
			if verbose {
				fmt.Fprintf(os.Stderr, "Converting: %s\n", path)
			}

			_, err := convertFile(path, outputDir)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to convert %s: %v\n", path, err)
			} else {
				count++
			}
		}

		return nil
	})

	return count, err
}

func convertFile(inputPath, outputDir string) (string, error) {
	ext := strings.ToLower(filepath.Ext(inputPath))
	baseName := strings.TrimSuffix(filepath.Base(inputPath), ext)

	var outputPath string
	var content string
	var err error

	switch ext {
	case ".docx":
		content, err = convertDOCX(inputPath)
		outputPath = filepath.Join(outputDir, baseName+".txt")
	case ".pptx":
		content, err = convertPPTX(inputPath)
		outputPath = filepath.Join(outputDir, baseName+".txt")
	case ".xlsx":
		content, err = convertXLSX(inputPath)
		outputPath = filepath.Join(outputDir, baseName+".csv")
	default:
		return "", fmt.Errorf("unsupported file format: %s", ext)
	}

	if err != nil {
		return "", err
	}

	err = os.WriteFile(outputPath, []byte(content), 0644)
	if err != nil {
		return "", err
	}

	return outputPath, nil
}

// ===========================
// Main CLI
// ===========================

func main() {
	var (
		configPath       string
		rootDir          string
		outputFile       string
		ignoreDirs       []string
		ignoreFiles      []string
		includePatterns  []string
		maxFileSizeBytes int64
		treeOnly         bool
		noTree           bool
		includeBinary    bool
		autoConvert      bool
		noConvert        bool
		verbose          bool
		convertMode      bool
		convertDir       string
		convertOutput    string
		showVersion      bool
	)

	rootCmd := &cobra.Command{
		Use:   "go-build-context [root-dir]",
		Short: "Build LLM context from a directory tree with Office file conversion",
		Long: `go-build-context traverses a directory and produces a structured text file
suitable for use as context when prompting large language models.

It can emit a directory tree, full file contents, or both.
Office files (.docx, .pptx, .xlsx) can be auto-converted to plain text.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  # Build context with all features
  go-build-context --root ./myproject --output context.txt
  go-build-context --root . --include "*.go,*.md" --auto-convert
  
  # Convert Office files only
  go-build-context --convert --dir ./documents
  go-build-context --convert file.pptx`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if showVersion {
				fmt.Printf("go-build-context version %s\n", Version)
				return nil
			}

			// Handle no-convert flag
			if noConvert {
				autoConvert = false
			}

			// Convert mode
			if convertMode {
				inputFile := ""
				if len(args) == 1 {
					inputFile = args[0]
				}
				return handleConvertMode(inputFile, convertDir, convertOutput, verbose)
			}

			// Normal context building mode
			if len(args) == 1 && !cmd.Flags().Changed("root") {
				rootDir = args[0]
			}

			var builder *ContextBuilder
			var err error

			if configPath != "" {
				if verbose {
					fmt.Printf("Loading configuration from: %s\n", configPath)
				}

				data, readErr := os.ReadFile(configPath)
				if readErr != nil {
					return fmt.Errorf("cannot read config file: %w", readErr)
				}

				var cfg FileConfig
				if jsonErr := json.Unmarshal(data, &cfg); jsonErr != nil {
					return fmt.Errorf("cannot parse config file: %w", jsonErr)
				}

				builder, outputFile, err = newBuilderFromFileConfig(cfg, verbose)
			} else {
				builder, err = NewContextBuilder(
					rootDir,
					ignoreDirs,
					ignoreFiles,
					includePatterns,
					maxFileSizeBytes,
					!noTree,
					!treeOnly,
					!includeBinary,
					autoConvert,
					verbose,
				)
			}

			if err != nil {
				return err
			}

			if verbose {
				fmt.Fprintf(os.Stderr, "Building context from: %s\n", builder.rootDir)
				if autoConvert {
					fmt.Fprintf(os.Stderr, "Auto-convert Office files: enabled\n")
				}
			}

			return builder.SaveContext(outputFile)
		},
	}

	flags := rootCmd.Flags()

	// Original flags
	flags.StringVar(&configPath, "config", "", "Path to a JSON config file")
	flags.StringVar(&rootDir, "root", ".", "Root directory to traverse")
	flags.StringVar(&outputFile, "output", "llm_context.txt", "Output file path")
	flags.StringArrayVar(&ignoreDirs, "ignore-dir", nil, "Directory pattern to ignore (repeatable)")
	flags.StringArrayVar(&ignoreFiles, "ignore-file", nil, "File pattern to ignore (repeatable)")
	flags.StringArrayVar(&includePatterns, "include", nil, "File pattern to include (repeatable)")
	flags.Int64Var(&maxFileSizeBytes, "max-size", 1_000_000, "Maximum file size in bytes")
	flags.BoolVar(&treeOnly, "tree-only", false, "Include only the directory tree")
	flags.BoolVar(&noTree, "no-tree", false, "Omit the directory tree")
	flags.BoolVar(&includeBinary, "include-binary", false, "Include binary file contents")

	// NEW: Office conversion flags
	flags.BoolVar(&autoConvert, "auto-convert", true, "Auto-convert Office files during context building")
	flags.BoolVar(&noConvert, "no-convert", false, "Disable auto-conversion of Office files")
	flags.BoolVar(&convertMode, "convert", false, "Convert mode: only convert Office files")
	flags.StringVar(&convertDir, "dir", "", "Directory for batch conversion (convert mode)")
	flags.StringVar(&convertOutput, "convert-output", "", "Output directory for converted files")

	// Utility flags
	flags.BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	flags.BoolVar(&showVersion, "version", false, "Print version information")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

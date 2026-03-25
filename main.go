package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yourusername/go-build-context/pkg/builder"
	"github.com/yourusername/go-build-context/pkg/converter"
)

var (
	outputFile    = flag.String("o", "", "Output file path (default: stdout)")
	gitignoreFile = flag.String("gitignore", "", "Custom .gitignore file path")
	tokenBudget   = flag.Int("budget", 0, "Token budget limit (0 = unlimited)")
	verbose       = flag.Bool("v", false, "Verbose output")
	version       = flag.Bool("version", false, "Print version information")
	convertMode   = flag.Bool("convert", false, "Convert mode: only convert Office files to text")
	autoConvert   = flag.Bool("auto-convert", true, "Auto-convert Office files during context building")
	noConvert     = flag.Bool("no-convert", false, "Disable auto-conversion of Office files")
	convertDir    = flag.String("dir", "", "Directory for batch conversion (convert mode only)")
	convertOutput = flag.String("output", "", "Output directory for converted files")
)

const Version = "1.0.0"

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [OPTIONS] <directory|file>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Build LLM context from a directory tree with integrated Office file conversion.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  Build context:\n")
		fmt.Fprintf(os.Stderr, "    %s /path/to/project\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "    %s -o context.txt .\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "    %s -auto-convert -o full-context.txt .\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  Convert Office files:\n")
		fmt.Fprintf(os.Stderr, "    %s -convert file.pptx\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "    %s -convert -dir ./documents\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "    %s -convert -output ./converted file.docx\n", os.Args[0])
	}

	flag.Parse()

	if *version {
		fmt.Printf("go-build-context version %s\n", Version)
		os.Exit(0)
	}

	// Handle no-convert flag
	if *noConvert {
		*autoConvert = false
	}

	// Convert mode - only convert Office files
	if *convertMode {
		handleConvertMode()
		return
	}

	// Normal mode - build context
	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Error: directory argument required\n\n")
		flag.Usage()
		os.Exit(1)
	}

	targetDir := flag.Arg(0)

	// Resolve absolute path
	absPath, err := filepath.Abs(targetDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving path: %v\n", err)
		os.Exit(1)
	}

	// Check if directory exists
	info, err := os.Stat(absPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: %s is not a directory\n", absPath)
		os.Exit(1)
	}

	if *verbose {
		fmt.Fprintf(os.Stderr, "Building context from: %s\n", absPath)
		if *autoConvert {
			fmt.Fprintf(os.Stderr, "Auto-convert Office files: enabled\n")
		}
	}

	// Create builder configuration
	config := &builder.Config{
		RootDir:       absPath,
		GitignoreFile: *gitignoreFile,
		TokenBudget:   *tokenBudget,
		Verbose:       *verbose,
		AutoConvert:   *autoConvert,
	}

	// Build context
	b := builder.NewBuilder(config)
	context, err := b.Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building context: %v\n", err)
		os.Exit(1)
	}

	// Output result
	if *outputFile != "" {
		err = os.WriteFile(*outputFile, []byte(context), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}
		if *verbose {
			fmt.Fprintf(os.Stderr, "Context written to: %s\n", *outputFile)
		}
	} else {
		fmt.Print(context)
	}

	if *verbose {
		fmt.Fprintf(os.Stderr, "✅ Build complete\n")
	}
}

func handleConvertMode() {
	if *convertDir != "" {
		// Batch conversion mode
		absDir, err := filepath.Abs(*convertDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error resolving directory: %v\n", err)
			os.Exit(1)
		}

		outputDir := absDir
		if *convertOutput != "" {
			outputDir = *convertOutput
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
				os.Exit(1)
			}
		}

		if *verbose {
			fmt.Fprintf(os.Stderr, "Converting Office files in: %s\n", absDir)
			fmt.Fprintf(os.Stderr, "Output directory: %s\n", outputDir)
		}

		count, err := convertDirectory(absDir, outputDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error during batch conversion: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✅ Converted %d files\n", count)
		return
	}

	// Single file conversion mode
	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Error: file argument required in convert mode\n\n")
		flag.Usage()
		os.Exit(1)
	}

	inputFile := flag.Arg(0)
	absFile, err := filepath.Abs(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving file path: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stat(absFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	outputDir := filepath.Dir(absFile)
	if *convertOutput != "" {
		outputDir = *convertOutput
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
			os.Exit(1)
		}
	}

	if *verbose {
		fmt.Fprintf(os.Stderr, "Converting: %s\n", absFile)
	}

	outputPath, err := convertFile(absFile, outputDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Converted: %s\n", outputPath)
}

func convertDirectory(dir, outputDir string) (int, error) {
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
			if *verbose {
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
		content, err = converter.ConvertDOCX(inputPath)
		outputPath = filepath.Join(outputDir, baseName+".txt")
	case ".pptx":
		content, err = converter.ConvertPPTX(inputPath)
		outputPath = filepath.Join(outputDir, baseName+".txt")
	case ".xlsx":
		content, err = converter.ConvertXLSX(inputPath)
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

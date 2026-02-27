# go-build-context

Build LLM context from a directory tree — Go port of `build_llm_context.py`.

## Install on Ubuntu

```bash
chmod +x install.sh
./install.sh
```

This builds the binary and installs it to `/usr/local/bin/go-build-context`.

## Manual Build

```bash
go build -o go-build-context .
```

## Usage

```bash
# Basic — scan current directory
go-build-context --root . --output context.txt

# Only Go and Markdown files
go-build-context --root ./myproject --include "*.go,*.md" --output context.txt

# Ignore extra directories
go-build-context --root . --ignore-dir "data,notebooks,tmp" --output context.txt

# Tree only (no file contents)
go-build-context --root . --tree-only --output tree.txt
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--root` | `.` | Root directory |
| `--output` | `llm_context.txt` | Output file |
| `--include` | `*` | Comma-separated include patterns |
| `--ignore-dir` | | Comma-separated dir patterns to ignore |
| `--ignore-file` | | Comma-separated file patterns to ignore |
| `--max-size` | `1000000` | Max file size in bytes |
| `--tree-only` | false | Only directory tree |
| `--no-tree` | false | Skip tree, content only |
| `--include-binary` | false | Include binary files |
| `--config` | | Load from JSON config |

# go-build-context

Build LLM context from a directory tree — Go port of `build_llm_context.py` with integrated Office file conversion.

## Features

- **Build Context**: Generate a single structured text file from your codebase
- **Auto-Convert Office Files**: Automatically converts `.pptx`, `.xlsx`, and `.docx` to plain text during context building
- **Gitignore Support**: Respects `.gitignore` patterns
- **Token Counting**: Estimates LLM token usage
- **Binary Detection**: Automatically skips binary files

---

## 📦 Installation

### Ubuntu/Linux/macOS

```bash
chmod +x install.sh
./install.sh
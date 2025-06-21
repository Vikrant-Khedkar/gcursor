# gcursor: Your AI Coding Assistant in the Terminal

GCursor is a powerful command-line tool that brings the intelligence of Anthropic's Claude models directly to your terminal. It's designed to be a seamless part of your development workflow, helping you write, understand, and refactor code without ever leaving the command line.

## Features

- **Direct Command-Line Interaction**: Get instant help by passing a prompt directly to `gcursor`.
- **Global `gg` Alias**: Use the short and convenient `gg` command from anywhere in your terminal.
- **Interactive Sessions**: Start a persistent session for conversations with your AI assistant.
- **Customizable System Prompts**: Tailor the AI's personality, instructions, and context to fit your needs.
- **Code-Aware Context with Repository Mapping**: GCursor can scan your entire codebase to understand its structure and symbols, providing the AI with deep context for more accurate and intelligent responses.

## Installation

1.  **Build from Source**:
    First, build the application using the Go compiler.
    ```sh
    go build -o gcursor ./cmd/gcursor
    ```

2.  **Run the Installer**:
    The `install` command creates a symlink for `gcursor` and the `gg` alias in a common binary directory (`/usr/local/bin`).
    ```sh
    ./gcursor install
    ```
    You may be prompted for your password as this requires sudo privileges.

## Configuration

Before you can use GCursor, you need to configure your API key.

### 1. Set Your API Key

Run the `config` command and enter your Anthropic API key when prompted.
```sh
gcursor config
Enter your Anthropic API key: sk-ant-xxxxxxxx
API key saved successfully!
```

### 2. (Optional) Set a Custom System Prompt

You can customize the system prompt to guide the AI's behavior. Run the `system` command and enter your new prompt.
```sh
gcursor system
Enter new system prompt...
System prompt saved successfully!
```

## Usage

### One-Off Prompts

For quick questions or commands, you can pass a prompt directly to `gcursor` or `gg`.

```sh
gcursor "write a Go function that reverses a string"
```
or
```sh
gg "explain this regex: ^[a-zA-Z0-9_-]{3,16}$"
```

### Interactive Session

For a more conversational experience, start an interactive session.

```sh
gcursor start
```
You can now use `gg <prompt>` within the session. Type `exit` to end the session.

## Code Search

The `search` command allows you to perform fast text and regular expression searches across your repository. It respects `.gitignore` and provides options for controlling the search.

### How to Run a Search

To search for a simple text pattern:
```sh
gcursor search "myFunction"
```

### Search Options

You can customize the search with the following flags:

- `--files` or `-f`: Specify a file pattern to search within. (Default: `*`)
  ```sh
  gcursor search "import" --files "*.go"
  ```
- `--case-sensitive=false` or `-s=false`: Perform a case-insensitive search.
- `--before <num>` or `-B <num>`: Show `<num>` lines of context before each match.
- `--after <num>` or `-A <num>`: Show `<num>` lines of context after each match.
- `--no-gitignore=false`: Search all files, ignoring the `.gitignore` file.

### Example with Options

Search for "NewRepoMapper" in any file, ignoring case, and show 1 line of context before and after:
```sh
gcursor search "NewRepoMapper" -s=false -B 1 -A 1
```
The output will be a JSON array of all matches.

## Context Extraction

A key feature for providing an AI with relevant information is the ability to extract precise context. The `context` command provides several ways to do this.

### Extracting Context Around a Line (`around`)
This is one of the most powerful features for AI interaction. Given a file and a line number, it will find the smallest function, method, or class that encloses that line and return it.

To get the function surrounding line 40 of `code_searcher.go`:
```sh
gcursor context around pkg/search/code_searcher.go:40
```
This is invaluable for asking the AI to "refactor this function" or "explain what this method does."

### Listing All Symbols in a File (`symbols`)
To get a JSON list of all extractable symbols from a file:
```sh
gcursor context symbols cmd/gcursor/commands.go
```

### Chunking a File by Lines (`lines`)
For a simple, non-semantic chunking of a file:
```sh
gcursor context lines README.md --max-lines 40
```

## Repository Mapping

The `map` command is a powerful feature that scans your codebase and extracts a map of all its symbols (functions, types, variables, etc.). This provides deep context to the AI, enabling more sophisticated code analysis and generation.

### How it Works

The command walks your repository, respects `.gitignore` rules, and uses `tree-sitter` to parse supported languages and extract symbols based on query files located in `pkg/mapper/queries`.

### How to Run it

To map the current directory, run:
```sh
gcursor map .
```
This will output a JSON object containing two main keys:
- `file_tree`: A flat list of all files and directories in the repository.
- `symbols`: A map where keys are file paths and values are lists of symbols found in that file.

### Example Output Snippet
```json
{
  "file_tree": [
    {
      "path": "cmd",
      "name": "cmd",
      "is_dir": true,
      "size": 0
    },
    // ... more files and directories
  ],
  "symbols": {
    "cmd/gcursor/main.go": [
      {
        "name": "main",
        "type": "function",
        "start_line": 15,
        "end_line": 18,
        "code": "func main() {\n\tSetupCommands().Execute()\n}",
        "file": "cmd/gcursor/main.go"
      }
      // ... more symbols
    ]
  }
}
```

This functionality is the foundation for turning GCursor from a simple chatbot into a true, context-aware AI coding assistant.

## Testing

This project includes a suite of automated tests to ensure the core functionality is working correctly. The tests for the `mapper`, `search`, and `context` packages verify that:
- The symbol extractor correctly parses Go code.
- The code searcher finds matches with correct context and file filtering.
- The context extractor correctly identifies the scope around a line.
- The repository scanner correctly walks the file tree.
- `.gitignore` rules are respected by all features.

### Running the Tests

First, ensure you have the testing dependencies installed. The `go.mod` file should handle this, but you can run `go mod tidy` to be sure.

Then, you can run all the tests for the project using the following command:
```sh
go test ./...
```

To run the tests for only the `mapper` package, use:
```sh
go test ./pkg/mapper/...
```

You should see output indicating that the tests have passed.
```
ok      github.com/vikrant/gcursor/pkg/mapper   1.104s
``` 
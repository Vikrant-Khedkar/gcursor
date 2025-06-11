# gcursor

A global CLI tool for interacting with Gcursor from anywhere in your terminal.

## Features

- Global CLI tool accessible from any directory
- Uses Anthropic's Claude 3 Sonnet model
- Simple interface with `gg` prompt prefix
- Secure API key storage

## Prerequisites

- Go (version 1.18 or higher)
- macOS
- Anthropic API key (get one from [https://console.anthropic.com/](https://console.anthropic.com/))

## Installation

### Option 1: Using the built-in install command

1. Clone this repository:
```bash
git clone https://github.com/vikrant/gcursor.git
```

2. Navigate to the project directory:
```bash
cd gcursor
```

3. Build and install in one go:
```bash
go build && ./gcursor install
```

This will build the binary and create symlinks for both `gcursor` and `gg` in `/usr/local/bin/`, making them globally accessible.

### Option 2: Manual build and install

1. Clone this repository:
```bash
git clone https://github.com/vikrant/gcursor.git
```

2. Navigate to the project directory:
```bash
cd gcursor
```

3. Build the Go binary:
```bash
go build
```

4. Move the binary to a location in your PATH:
```bash
sudo mv gcursor /usr/local/bin/
sudo ln -s /usr/local/bin/gcursor /usr/local/bin/gg
sudo chmod +x /usr/local/bin/gcursor
```

## Usage

### Setup

1. Configure your API key:

```bash
gcursor config
```

You will be prompted to enter your Anthropic API key which will be securely stored.

2. (Optional) Set a custom system prompt:

```bash
gcursor system
```

This allows you to set a custom system prompt that will be sent with every request to Claude. You can type a multi-line prompt and press Ctrl+D (Unix) or Ctrl+Z followed by Enter (Windows) when done. If left empty, a default system prompt will be used.

### Starting a session

Start a gcursor session:

```bash
gcursor start
```

### Interacting with Claude

Once the session is started, use the `gg` prefix followed by your prompt:

```
> gg What's the capital of France?
```

Claude will respond with the answer.

To exit the session, type:

```
> exit
```

## Project Structure

The codebase is modularized into the following packages:

- `cmd/gcursor/`: Command handling code (main CLI entry points)
- `pkg/api/`: API client for Anthropic's Claude API
- `pkg/config/`: Configuration management for API keys and system prompts
- `pkg/tools/`: File manipulation tools and tool call execution logic
- `pkg/utils/`: Utility functions like global installation

## License

MIT

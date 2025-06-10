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

### Option 1: Using the install script

1. Clone or download this repository
2. Navigate to the project directory
3. Run the installation script:

```bash
chmod +x install.sh
./install.sh
```

### Option 2: Manual installation

1. Clone or download this repository
2. Navigate to the project directory
3. Build the Go binary:

```bash
go build -o gcursor
```

4. Move the binary to a location in your PATH:

```bash
sudo mv gcursor /usr/local/bin/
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

## License

MIT

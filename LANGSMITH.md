# LangSmith Integration for gcursor

This document explains how to set up and use LangSmith tracing with gcursor for monitoring LLM calls and tool executions.

## Overview

gcursor integrates with LangSmith using OpenTelemetry to provide comprehensive tracing of:
- LLM API calls to Claude (Anthropic)
- Tool executions (file operations, desktop automation, etc.)
- Structured output processing
- Error tracking and retry mechanisms

## Setup

### 1. Get LangSmith API Key

1. Sign up at [LangSmith](https://smith.langchain.com/)
2. Create a new project or use an existing one
3. Get your API key from the project settings

### 2. Configure Environment Variables

**Option A: Using .env file (Recommended)**

Create a `.env` file in your gcursor directory:

```bash
# Copy the example file
cp .env.example .env

# Edit with your actual values
nano .env
```

Your `.env` file should contain:
```bash
# Required - Your LangSmith API key
LANGSMITH_API_KEY=your-api-key-here

# Optional - Project name in LangSmith (default: "gcursor-traces")
LANGSMITH_PROJECT=my-gcursor-project

# Optional - LangSmith endpoint (default: "api.smith.langchain.com")
LANGSMITH_ENDPOINT=api.smith.langchain.com

# Optional - Service name for tracing (default: "gcursor")
LANGSMITH_SERVICE_NAME=gcursor

# Optional - Explicitly enable/disable tracing ("true"/"false")
# If LANGSMITH_API_KEY is set, tracing is automatically enabled
LANGSMITH_TRACING=true
```

**Option B: Using shell environment variables**

```bash
export LANGSMITH_API_KEY="your-api-key-here"
export LANGSMITH_PROJECT="my-gcursor-project"
# ... other variables as needed
```

> **Note**: gcursor automatically loads `.env` files from the current directory, parent directory, or executable directory. No additional setup required!

### 3. Run gcursor

Once you have your `.env` file configured, simply run gcursor as normal:

```bash
# gcursor automatically loads .env and initializes tracing
gg "create a simple Python script"

# Or use the full command
./gcursor
```

No additional commands needed - tracing starts automatically!

## What Gets Traced

### LLM Calls
- **Span Name**: `llm`
- **Attributes**:
  - `llm.vendor`: "anthropic"
  - `llm.request.model`: "claude-3-5-sonnet-20241022"
  - `llm.request.type`: "chat"
  - `llm.request.system`: System prompt used
  - `llm.request.message_count`: Number of input messages
  - `llm.usage.input_tokens`: Input token count
  - `llm.usage.output_tokens`: Output token count
  - `llm.usage.total_tokens`: Total token count
  - `llm.request.temperature`: Model temperature setting

### Tool Executions
- **Span Name**: `tool`
- **Attributes**:
  - `tool.name`: Name of the executed tool
  - `tool.success`: Whether execution succeeded
  - `tool.error`: Error message if failed
  - `tool.retry_config.max_retries`: Maximum retry attempts

### Events
- `input_message_N`: Input messages to LLM
- `api_call_start`: API request initiation
- `api_call_success`/`api_call_error`: API response
- `tool_argument`: Tool parameters
- `tool_attempt`: Retry attempts
- `tool_success`/`tool_error`: Tool execution results

## Tracing Workflow

1. **Planner Phase**: Traced as LLM call for determining user intent
2. **Tool Execution**: Each tool gets its own span with retry tracking
3. **Synthesis Phase**: Final LLM call to generate user-facing response

## Monitoring and Analysis

In your LangSmith dashboard, you can:

- **Track Performance**: Monitor token usage, latency, and success rates
- **Debug Failures**: View detailed error traces for failed operations
- **Analyze Usage**: Understand which tools are used most frequently
- **Monitor Costs**: Track token usage across different operations

## Troubleshooting

### Tracing Not Working
1. Verify `LANGSMITH_API_KEY` is set correctly
2. Check that your API key has proper permissions
3. Ensure network connectivity to `api.smith.langchain.com`

### High Volume Warnings
- Tracing adds minimal overhead but consider costs for high-volume usage
- Content is truncated in traces to avoid large spans (1000 chars max for responses, 500 chars for tool args)

### Disabling Tracing
```bash
# Temporarily disable tracing
export LANGSMITH_TRACING="false"

# Or unset the API key
unset LANGSMITH_API_KEY
```

## Example Trace Structure

```
gcursor-session
├── llm (planner)
│   ├── input_message_0
│   ├── api_call_start
│   └── api_call_success
├── tool (FileList)
│   ├── tool_argument (directory=".")
│   ├── tool_attempt (attempt 1)
│   └── tool_success
└── llm (synthesizer)
    ├── input_message_0
    ├── input_message_1 (tool result)
    ├── api_call_start
    └── api_call_success
```

## Privacy and Security

- API keys are never logged in trace data
- Content is truncated to prevent large spans
- Tracing can be disabled without affecting functionality
- All communication with LangSmith uses HTTPS

## Advanced Configuration

For custom setups, you can also configure tracing programmatically:

```go
import "github.com/vikrant/gcursor/pkg/tracing"

config := &tracing.Config{
    APIKey:      "your-api-key",
    ProjectName: "custom-project", 
    Endpoint:    "api.smith.langchain.com",
    ServiceName: "my-gcursor",
    Enabled:     true,
}

tracer, err := tracing.NewLangSmithTracer(config)
```

## Support

For issues with LangSmith integration:
1. Check the LangSmith documentation
2. Verify your API key and project settings
3. Review the console output for any error messages
4. File an issue in the gcursor repository with trace details
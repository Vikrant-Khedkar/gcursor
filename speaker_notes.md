# GG Speaker Notes

## Introduction

GG is an advanced coding assistant that combines several powerful tools to help developers navigate, understand, and manipulate codebases efficiently. Here's a detailed breakdown of its core components and how they work together.

## Core Components Explained

### 1. File Operations System

The file operations system is built with robustness and reliability in mind:

- **Smart Retry Mechanism**: 
  - Implements exponential backoff starting at 100ms
  - Maximum of 3 retries with a cap of 2 seconds wait time
  - Intelligently handles different types of errors (e.g., doesn't retry on "file not found" errors)

- **File Tools Include**:
  - `FileTool`: Creates/overwrites files with proper directory creation
  - `FileReadTool`: Safely reads file contents with existence checks
  - `FileDeleteTool`: Removes files with validation
  - `FileListTool`: Lists directory contents

### 2. Code Search Engine

The code search functionality is implemented in the `CodeSearchTool` which provides:

- **Context-Aware Searching**:
  - Includes 2 lines before and after each match for better context
  - Respects .gitignore patterns to avoid searching in irrelevant files
  - Case-insensitive by default for better usability

- **Search Options**:
  ```go
  SearchOptions {
    UseGitignore: true,
    CaseSensitive: false,
    ContextLinesBefore: 2,
    ContextLinesAfter: 2
  }
  ```

### 3. Repository Mapping System

The Repository Mapper (`RepoMapTool`) is a sophisticated system that:

- **Symbol Extraction**:
  - Parses code to identify functions, classes, and other symbols
  - Creates a navigable map of code relationships
  - Supports multiple programming languages through tree-sitter queries

- **Implementation Details**:
  - Uses absolute paths for reliability
  - Validates repository existence
  - Returns structured JSON output for easy integration

### 4. Tool Execution System

The tool execution system is designed with flexibility and reliability in mind:

- **Parameter Handling**:
  - Supports both named and positional arguments
  - Example named parameter: `path="file.txt", content="data"`
  - Example positional: `File("file.txt", "data")`

- **Error Handling**:
  - Comprehensive error messages
  - Proper cleanup on failures
  - Structured error responses

## How Components Work Together

1. **User Input Flow**:
   ```
   User Query → Tool Parser → Specific Tool → Result Formatter → User Output
   ```

2. **Integration Points**:
   - Tools share common error handling mechanisms
   - Consistent output formatting
   - Unified retry policies

## Common Usage Patterns

### 1. Code Navigation
```bash
# Example: Search for function definitions
CodeSearch("function myFunction", "*.{js,ts}")

# Example: Map repository structure
RepoMap("./src")
```

### 2. File Management
```bash
# Example: Create a new file with content
File("newfile.txt", "content")

# Example: Read file with retries
FileRead("config.json")
```

## Best Practices

1. **Error Handling**:
   - Always check tool return values
   - Use appropriate retry configurations
   - Handle file not found scenarios gracefully

2. **Performance**:
   - Use specific file patterns in searches
   - Leverage .gitignore for better search performance
   - Consider repository size in mapping operations

3. **Tool Selection**:
   - Use FileTools for simple file operations
   - Use CodeSearch for pattern matching
   - Use RepoMap for understanding code structure

## Demo Scenarios

### Scenario 1: Finding Function References
1. Use CodeSearch to find function definitions
2. Use RepoMap to understand dependencies
3. Use FileRead to examine implementation details

### Scenario 2: Code Refactoring
1. Use RepoMap to identify affected files
2. Use CodeSearch to find usage patterns
3. Use FileTool to make changes

## Tips for Presentation

1. **Start Simple**:
   - Begin with basic file operations
   - Progress to code search
   - Finish with complex repository mapping

2. **Show Real Examples**:
   - Demonstrate actual code searches
   - Show repository mapping results
   - Display retry mechanism in action

3. **Highlight Unique Features**:
   - Smart retry system
   - Context-aware searching
   - Multi-language support

## Technical Details for Q&A

Be prepared to answer questions about:

1. **Performance Considerations**:
   - How the retry mechanism prevents overload
   - Search optimization techniques
   - Repository mapping efficiency

2. **Error Handling**:
   - Types of errors handled
   - Retry strategies
   - Error reporting format

3. **Integration Capabilities**:
   - How to extend the tool system
   - Adding new search patterns
   - Custom mapping rules

## Future Development Notes

Current development priorities:
1. Enhanced symbol analysis
2. Real-time suggestions
3. Additional language support
4. Performance optimizations
5. Extended tool integrations

Remember to emphasize how each component contributes to the overall goal of making codebases more navigable and maintainable. 
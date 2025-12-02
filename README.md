# git-roast

A command-line tool that uses Google's Gemini AI to roast your code diffs.

## Installation

```bash
go install github.com/c0ze/git-roast@latest
```

## Usage

1.  **Get a Gemini API Key**: [Get an API key from Google AI Studio](https://aistudio.google.com/).
2.  **Set the Environment Variable**:
    ```bash
    export GEMINI_API_KEY="your_api_key_here"
    # Or on Windows PowerShell:
    # $env:GEMINI_API_KEY="your_api_key_here"
    ```
3.  **Roast Your Code**:
    Pipe a `git diff` into the tool:
    ```bash
    git diff | git-roast
    ```

## How it Works

It reads the diff from stdin, sends it to the Gemini 1.5 Flash model with a "cynical senior engineer" persona, and prints the critique to stdout.

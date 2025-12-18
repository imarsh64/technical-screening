# Name Verification Application

A CLI application that generates target names from prompts and verifies candidate names against the latest generated target.

## Prerequisites

- Go 1.25.1 or higher
- OpenAI API key

## Setup

1. Clone or download this repository

2. Create a `.env` file in the project root:
```
OPENAI_API_KEY=your_api_key_here
```

3. Install dependencies:
```bash
go mod download
```

## Running the Application

Start the interactive CLI:

```bash
go run main.go
```

### Usage

The application presents three options:

- `g` or `generate` - Generate a new target name
- `v` or `verify` - Verify a candidate name against the latest target
- `q` or `quit` - Exit the application


## Running Tests

Run the full test suite:

```bash
go test -v -timeout 10m
```

The test suite includes the provided tests. Additional tests can be added by adding a row to verifyNameTestCase in main_test.go. 
# AGENTS.md - AI Coding Agent Guidelines for bb

This document provides guidelines for AI coding agents working in the `bb` (BitBucket CLI) repository.

## Project Overview

- **Language**: Go 1.23.4 (toolchain 1.24.1)
- **Type**: CLI application for managing BitBucket pull requests
- **CLI Framework**: Cobra + Viper for commands and configuration
- **API**: Swagger-generated BitBucket API client in `/swagger`

## Project Structure

```
bb/
├── main.go              # Entry point - calls command.Execute()
├── command/             # CLI commands (Cobra commands)
├── models/              # Data models and output helpers
├── internal/            # Internal packages (not part of public API)
│   └── gpgapi/          # Hand-written client for Bitbucket GPG-keys API
│                        # (the auto-generated swagger client does not cover it)
├── swagger/             # Auto-generated BitBucket API client (DO NOT EDIT)
├── go.mod               # Go module definition
└── Makefile             # Build commands
```

## Build/Lint/Test Commands

```bash
go build                                    # Build the binary
go install                                  # Install locally
go test ./...                               # Run all tests
go test ./command                           # Run tests in a specific package
go test -run TestFunctionName ./command     # Run a single test by name
go test -v ./...                            # Run tests with verbose output
task lint                                   # Linting (requires golangci-lint)
go mod tidy                                 # Tidy dependencies
```

## Code Style Guidelines

### Import Organization
Group imports in order, separated by blank lines: standard library, external deps, internal.

```go
import (
    "context"
    "fmt"

    "github.com/spf13/cobra"

    "github.com/alexhokl/bb/models"
)
```

### Naming Conventions
- **Files**: `snake_case.go` (e.g., `create_pullrequest.go`)
- **Packages**: lowercase, single word (e.g., `command`, `models`)
- **Exported**: `PascalCase` (e.g., `PrintShortDescription`)
- **Unexported**: `camelCase` (e.g., `runApprove`, `validateToken`)
- **Options structs**: `<command>Options` (e.g., `approveOptions`)
- **Command variables**: `<command>Cmd` (e.g., `approveCmd`)

### Command File Structure

```go
package command

type exampleOptions struct {
    idOptions              // Embed common options if needed
    someFlag string
}

var exampleOpts exampleOptions

func (opts *exampleOptions) validate() error {
    return nil
}

var exampleCmd = &cobra.Command{
    Use:   "example",
    Short: "Short description of command",
    RunE:  runExample,
}

func init() {
    rootCmd.AddCommand(exampleCmd)
    flags := exampleCmd.Flags()
    flags.StringVarP(&exampleOpts.someFlag, "flag", "f", "", "Flag description")
}

func runExample(_ *cobra.Command, _ []string) error {
    if err := exampleOpts.validate(); err != nil {
        return err
    }
    // Command implementation
    return nil
}
```

### Error Handling
- Return errors; don't panic or log.Fatal in library code
- Use `fmt.Errorf()` for creating/wrapping errors
- Validate inputs early

```go
if opts.id <= 0 {
    return fmt.Errorf("invalid pull request ID")
}
if err != nil {
    return fmt.Errorf("failed to get repository info: %w", err)
}
```

### Struct Tags and Comments
```go
// User represents a BitBucket user
type User struct {
    Username    string `json:"username"`
    DisplayName string `json:"display_name"`
}
```

### API Client Usage Pattern
```go
auth, client, err := newAPIClient()
if err != nil {
    return err
}
```

`newAPIClient` (`command/client.go`) loads the credentials (the API token in
`BB_API_EMAIL` and `BB_API_TOKEN`, otherwise the saved OAuth token) and builds the
swagger client against `apiBaseURL`. Every other API call (raw `net/http`
requests, `pipelineapi`, `deploykeyapi`, `gpgapi`) builds its URL from
`apiBaseURL` too (`apiV2URL()` for `/2.0`, `apiBaseURL + "/1.0/..."` for the
1.0 group API); never hard-code `https://api.bitbucket.org`, or tests cannot
reach the call. Raw requests take the
value of their `Authorization` header from `authorizationHeader(auth)` or
`loadAuthorizationHeader()`; never build a `Bearer` header by hand, or the
command ignores the API token.

### Tests
- Commands are tested end to end against a fake Bitbucket API:
  `useFakeAPI(t)` (`command/fake_api_test.go`) points `apiBaseURL` at an
  `httptest` server and saves a token in viper. Register responses with
  `handleJSON`/`handleStatus`/`handleError("METHOD /2.0/path")`; an
  unregistered request fails the test. Assert requests with
  `lastRequestTo`/`requestsTo` and `decodeJSONBody`.
- `newGitRepo(t, originURL)` makes a temporary git repository with a
  Bitbucket origin the working directory; `prNewRepoWithRemote` adds a local
  bare origin so fetch, pull and push work offline.
- Command options are package-level structs: set them after
  `restore(t, &xxxOpts)`. Capture output with `captureStdout`, which also
  captures `fatih/color` output, without colours.
- Not unit tested: the OAuth flow of `login`, token refresh (the
  `bitbucket.Endpoint` token URL is fixed), and paths launching a browser or
  diff tool.

## Important Notes

### Do NOT Edit
- **`/swagger` directory**: Auto-generated from BitBucket API OpenAPI spec. Never manually edit. `.golangci.yml` leaves it out of `task lint`.

### Configuration
- Config file: `$HOME/.bb.yml`
- Required keys: `client_id`, `client_secret`, `port` (none with an API token)

### Key Dependencies
- `github.com/spf13/cobra` - CLI framework
- `github.com/spf13/viper` - Configuration
- `github.com/alexhokl/helper` - Shared utilities (includes git helpers)
- `github.com/fatih/color` - Terminal colors
- `golang.org/x/oauth2` - OAuth2 authentication

### Git Operations
Use `github.com/alexhokl/helper/git` for git operations rather than executing git commands directly.

### Output Formatting
- Use `fmt.Printf` for standard output
- Use `github.com/fatih/color` for colored output
- Output helpers are in `models/print_helper.go`

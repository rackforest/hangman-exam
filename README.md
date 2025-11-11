# Hangman Console Game in Go

[![GitHub Action](https://github.com/gpeter77/hangman-exam/actions/workflows/check.yml/badge.svg)](https://github.com/gpeter77/hangman-exam/actions/workflows/check.yml)

## Overview

This repository contains a classic console-based Hangman game written in Go. The application is designed with a clean architecture, focusing on modularity, testability, and extensibility. It supports configuration via command-line flags, multiple languages, and word lists from text files.

## Architecture

The project follows a decoupled, modular architecture with a clear separation of concerns. The core logic is divided into several internal packages:

-   **/internal/app**: The main application layer. It is responsible for initializing all components and running the main game loop. It defines the `Game` and `UI` interfaces, decoupling the application logic from the specific implementations.
-   **/internal/game**: Contains the core game logic. It manages the game state, validates guesses, and determines win/loss conditions. It is entirely self-contained and has no dependencies on other parts of the application like the UI.
-   **/internal/ui**: Handles all user interaction. The `ConsoleUI` implementation is responsible for rendering the game state to the console and capturing user input. It is driven by the `app` layer and receives all its data via well-defined structs and interface methods.
-   **/internal/wordlist**: Manages the loading and selection of words from text files. It provides a `WordProvider` interface to supply random words to the game.
-   **/i18n**: Contains JSON files for internationalization, allowing all user-facing strings to be translated and configured.

This design makes the application highly testable and extensible. For example, the `ConsoleUI` could be replaced with a web-based UI without changing any code in the `game` or `app` packages.

## CI/CD

The project includes a continuous integration pipeline using **GitHub Actions**, defined in `.github/workflows/check.yml`. On every push and pull request, the workflow automatically performs:

-   **Formatting Check**: `go fmt`
-   **Vetting**: `go vet`
-   **Linting**: `golangci-lint`
-   **Static Analysis**: `staticcheck`
-   **Security Scanning**: `gosec`
-   **Unit & Integration Tests**: `go test`

This ensures code quality, consistency, and correctness across the entire codebase.

## Building and Running

### Prerequisites

-   Go 1.25 or higher.

### Running the Game

To run the game, you can use `go run` from the root of the project:

```bash
go run ./cmd/hangman
```

The game will start with default settings.

### Configuration Flags

The application's behavior can be customized using the following command-line flags:

| Flag        | Description                                                      | Default                       | Example                                           |
|-------------|------------------------------------------------------------------|-------------------------------|---------------------------------------------------|
| `-file`     | Path to a single word list file or a comma-separated list.       | `data/fruits.txt`             | `-file "data/animals.txt,data/countries.txt"`     |
| `-lang`     | UI language file.                                                | `i18n/en.json`                | `-lang i18n/hu.json`                              |
| `-minlen`   | Minimum word length to be included from the word lists.          | `4`                           | `-minlen 5`                                       |
| `-maxlen`   | Maximum word length. `0` means no limit.                         | `0`                           | `-maxlen 10`                                      |
| `-mistakes` | Maximum number of allowed wrong guesses.                         | `10`                          | `-mistakes 5`                                     |

**Example with custom flags:**

```bash
go run ./cmd/hangman -file "internal/wordlist/testdata/animals.txt" -lang i18n/hu.json -mistakes 5
```

## Development

### Running Checks & Tests

The project is equipped with a `Makefile` that simplifies running all quality checks and tests.

-   **Run all checks and tests (recommended):**
    ```bash
    make check
    ```

-   **Run only the tests:**
    ```bash
    make test
    ```

-   **Run linters and static analysis tools:**
    ```bash
    make lint
    make statictest
    make gosec
    ```
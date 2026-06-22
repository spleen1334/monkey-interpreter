# Monkey Interpreter — Go Learning Project

This repository is a personal Go/Golang implementation of the Monkey programming language interpreter from Thorsten Ball's _Writing an Interpreter in Go_. It is a learning project, not production language tooling.

## Learning Goals

- Build a lexer and REPL in Go.
- Practice token definitions, keyword lookup, and source scanning.
- Learn how interpreter projects are structured incrementally.
- Prepare for parsing, AST construction, evaluation, and runtime objects.
- Keep notes and source organized for future study.

## Tech Stack

- Go / Golang `1.19`
- Standard library only
- Go tests for lexer behavior

## Application Domain

The project implements early pieces of the Monkey language:

- lexical tokens
- lexer/scanner
- identifiers and keywords
- integer literals
- single- and two-character operators
- a REPL that prints tokens from input lines

## Architecture Overview

- `token/`: token types, token struct, and keyword lookup.
- `lexer/`: source scanner that emits tokens.
- `repl/`: read-eval-print loop for interactive tokenization.
- `ast/`: early AST package scaffold.
- `main.go`: starts the REPL.

## Project Structure

```text
monkey-interpreter/
├── ast/          # AST scaffolding
├── lexer/        # lexer implementation and tests
├── repl/         # interactive REPL
├── token/        # token definitions and keyword map
├── main.go       # application entrypoint
└── go.mod
```

## Running Locally

Start the REPL:

```bash
go run .
```

Run tests:

```bash
go test ./...
```

## Tests

Current tests focus on lexer token output for Monkey source snippets.

## Configuration / Secrets

- No configuration or secrets are required.
- The project uses only local source files and standard-library packages.

## Notes For Future Study

- Continue parser implementation and AST tests.
- Add Pratt parser precedence handling.
- Implement evaluator, object system, functions, closures, arrays, and hashes.
- Keep commits aligned with book chapters for easier review.

## Git / Remote Publishing

- Intended GitHub repository: `spleen1334/monkey-interpreter`.
- Publish as a Go interpreter learning project.

## Suggested GitHub Topics

- go
- golang
- learning-project
- interpreter
- monkey-language
- lexer
- parser
- repl
- ast
- programming-languages

## Status

- Personal learning project.
- Early interpreter implementation.
- Not production language tooling.

# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go library learning project (`github.com/teatang/go-lib-learning`). The project uses Go 1.25.5.

## Directory Structure

```
.
├── config/          # Configuration module (loads .env)
├── gorm/            # GORM ORM library learning code
│   ├── gorm.go      # Main code (models, CRUD, transactions, associations)
│   └── gorm_test.go # Unit tests
├── dig/             # Uber Dig dependency injection library learning code
│   ├── dig.go       # Main code (dependency injection examples)
│   └── dig_test.go  # Unit tests
├── .env             # Environment variables (not committed)
└── .env.example     # Environment variables template
```

## Common Commands

```bash
# Build the library
go build ./...

# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a specific test
go test -v ./... -run TestName

# Run benchmarks
go test -bench=. ./...

# Format code
go fmt ./...

# Run linter (staticcheck)
go install honnef.co/go/tools/cmd/staticcheck@latest
staticcheck ./...

# Tidy go.mod
go mod tidy

# Add a dependency
go get example.com/package

# View documentation
go doc ./...
```

## Libraries

- **GORM**: ORM library with CRUD, associations, transactions, hooks
- **Dig**: Dependency injection container with Provide/Invoke, Name options, Group collection

## Architecture

This is a library project (not an application). Code should be organized as reusable packages under the module root.

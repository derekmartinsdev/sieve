# Changelog

All notable changes to the Sieve DSL-to-PySpark transpiler are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
This project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.1] - 2026-12-23

### Added

- Dockerized PySpark E2E suite under `tests/e2e/`.
- `make e2e` target for building and running the Docker-based suite.
- Delta and Parquet fixtures and focused pipelines for JSON casts, nested array explode, joins, computed columns, transforms, and sinks.

## [0.1.0] - 2026-12-23

### Added

- Indentation-aware `.sieve` lexer and recursive-descent parser.
- AST and visitor pattern for transpiler passes.
- PySpark code generation for JSON extraction, explode operations, computed columns, joins, transforms, selects, and S3 sinks.
- DSL support for inner, left, and right joins.
- Delta and Parquet source and sink declarations.
- Date functions for year, month, and day.
- `-o`, `--version`, and stdin CLI modes.
- Go unit and integration test suites.
- Makefile targets for build, test, coverage, vet, lint, security, and quality gate.
- Architecture and DSL documentation under `docs/`.

### Fixed

- Tab and CRLF handling in indentation-aware tokenization.
- Decimal and integer token handling.
- Missing parser errors for malformed JSON explode and extract declarations.
- Computed expression representation in the AST.
- Parser and codegen handling for field aliases and duplicate fields.
- CLI error propagation and code generation output handling.

### Changed

- Parser and code generator split into domain-specific files.
- JSON extraction and computed expressions moved to type-safe AST structures.
- Transforms organized as operations on a section rather than on select fields.
- Go implementation uses only the standard library.

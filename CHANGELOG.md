# Changelog

All notable changes to the Sieve DSL-to-PySpark transpiler are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
This project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.2] - 2026-12-24

### Added

- Derived expression validation with explicit semantic context.
- Stable diagnostics `E105`, `E106`, `E107`, `E108`, `W201`, and `W202`.
- Pre-expression casts and final derived result casts.
- Documentation for derivation grammar and diagnostic catalog.
- Positive, negative, chained, and E2E derived-expression fixtures.

### Fixed

- Date DSL fields generate valid PySpark `to_date` expressions.
- Explode schemas preserve extracted field types.
- Explode output preserves root JSON fields alongside exploded rows.
- Join code generation starts from the declared left DataFrame.
- E2E Spark pipelines share one `512 MB` session with one processing partition.
- Delta, storage, and Spark dependencies are cached in the E2E image.
- E2E pipelines can run in parallel within the shared Spark session.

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

# Changelog

This file lists the changes in each release of `ocpp21types`. The version
numbers follow [Semantic Versioning](https://semver.org/). v1.0.0 will be the
first release. The module path has no major-version suffix: it stays
`github.com/aasanchez/ocpp21types`.

Each release groups its changes the [Conventional
Changelog](https://github.com/conventional-changelog/conventional-changelog)
way: breaking changes first, then features, bug fixes, documentation, and build
and CI. Each line links the pull request that made the change.

Every pull request that changes the public API or a validation rule adds a
line to the `Unreleased` section, under the heading that fits. A line names the
type or function, says what changed, cites the OCPP 2.1 Edition 2 section and
links the pull request.

## [Unreleased]

### Features

- Primitive datatypes of Part 2, Generic, section 2.1.4: `String3` to
  `String32768` (string[0..n], valid UTF-8, at most n characters),
  `IdentifierString6` to `IdentifierString255` (identifierString[0..n], its
  character set, case-insensitive `Equal`), `Integer` (32 bit), `Decimal`
  and `DateTime` (RFC 3339 with at most 3 decimal places, Generic,
  section 3.1) ([#3](https://github.com/aasanchez/ocpp21types/pull/3)).
- `ValidationError`, `ValidationErrors`, `ErrEmptyValue` and
  `ErrInvalidValue`. `Section` names the part of Part 2, for example
  "Generic 2.1.4" ([#3](https://github.com/aasanchez/ocpp21types/pull/3)).

### Build System and CI

- Go module `github.com/aasanchez/ocpp21types` (Go 1.26), and the lint
  config, CI, Weekly, Weekly Security, Dependency Review, Go Report Card and
  Release workflows, release scripts and Makefile shared with `ocpp201types`
  ([#1](https://github.com/aasanchez/ocpp21types/pull/1)).

### Documentation

- README, AGENTS.md, CONTRIBUTING.md, CLA.md, CODE_OF_CONDUCT.md, this
  changelog and the package overview in doc.go
  ([#2](https://github.com/aasanchez/ocpp21types/pull/2)).

[Unreleased]: https://github.com/aasanchez/ocpp21types/commits/main

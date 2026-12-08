# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.9.0] - 2026-12-08

### Added

- An error returned from the run function which implements Kong's `ExitCoder` interface sets the exit code.
- An error with exit code 0 is logged as a warning.

### Changed

- The program exits with code 1 instead of 3 when the run function returns an error.
- The program exits with code 80 for all initialization errors (CLI argument parsing, Kong, or zerolog configuration
  failures).

### Fixed

- Typo in the version string: "build on" is now "built on".

## [0.8.1] - 2026-12-01

### Changed

- Update dependencies.

## [0.8.0] - 2026-11-30

### Added

- `Context.LogFile` with the file to which log entries are appended, if file logging is enabled.

### Changed

- Go 1.27 or newer is required.

## [0.7.0] - 2026-04-08

### Changed

- Automatically wrap errors from run callback.

## [0.6.1] - 2026-04-01

### Changed

- Update dependencies.

## [0.6.0] - 2025-10-07

### Changed

- Go 1.24 or newer is required.
- Update dependencies.

## [0.5.1] - 2025-09-22

### Changed

- Update dependencies.

## [0.5.0] - 2025-09-21

### Changed

- Use help formatter which automatically appends enum values, default values and environment variables.

## [0.4.1] - 2025-02-23

### Changed

- Update dependencies.

## [0.4.0] - 2024-09-06

### Changed

- Go 1.23 or newer is required.

## [0.3.0] - 2024-02-22

### Added

- Pass extra Kong options in Run.

## [0.2.2] - 2023-11-17

### Fixed

- Update dependencies.

## [0.2.1] - 2023-11-16

### Fixed

- Fixed error formatting from Kong.

## [0.2.0] - 2023-11-16

### Changed

- Update dependencies.

## [0.1.1] - 2023-10-19

### Fixed

- Relaxed Go version.

## [0.1.0] - 2023-10-19

### Added

- First public release.

[unreleased]: https://gitlab.com/tozd/go/cli/-/compare/v0.9.0...main
[0.9.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.8.1...v0.9.0
[0.8.1]: https://gitlab.com/tozd/go/cli/-/compare/v0.8.0...v0.8.1
[0.8.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.7.0...v0.8.0
[0.7.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.6.1...v0.7.0
[0.6.1]: https://gitlab.com/tozd/go/cli/-/compare/v0.6.0...v0.6.1
[0.6.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.5.1...v0.6.0
[0.5.1]: https://gitlab.com/tozd/go/cli/-/compare/v0.5.0...v0.5.1
[0.5.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.4.1...v0.5.0
[0.4.1]: https://gitlab.com/tozd/go/cli/-/compare/v0.4.0...v0.4.1
[0.4.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.3.0...v0.4.0
[0.3.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.2.2...v0.3.0
[0.2.2]: https://gitlab.com/tozd/go/cli/-/compare/v0.2.1...v0.2.2
[0.2.1]: https://gitlab.com/tozd/go/cli/-/compare/v0.2.0...v0.2.1
[0.2.0]: https://gitlab.com/tozd/go/cli/-/compare/v0.1.1...v0.2.0
[0.1.1]: https://gitlab.com/tozd/go/cli/-/compare/v0.1.0...v0.1.1
[0.1.0]: https://gitlab.com/tozd/go/cli/-/tags/v0.1.0

<!-- markdownlint-disable-file MD024 -->

---
sidebar_position: 11
title: "Changelog"
description: "Release history for PrimitiveLayers."
---

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- `make setup` one-command onboarding for new contributors
- `make check` pre-PR quality gate (fmt + lint + test-all)
- VS Code workspace configuration
- GitHub issue and PR templates
- Dependabot configuration for Go and npm dependencies
- CHANGELOG.md following Keep a Changelog format
- Release workflow with GoReleaser

### Fixed
- Discarded glob error in `cmd/pl/validate.go`
- Discarded glob error in `cmd/server/main.go`
### Changed
- CLI version is now injected via `-ldflags` instead of being hardcoded

## [0.1.0] - 2025-04-01

### Added
- Initial release
- CLI tool (`pl`) with `init`, `validate`, `serve`, and `version` commands
- Primitive definition and validation engine
- Composition constraint system
- TypeScript SDK for browser/Node.js integration
- Discovery protocol (`/.well-known/primitivelayers/`)
- PostgreSQL persistent storage backend
- Docker and docker-compose support
- Example dashboard application

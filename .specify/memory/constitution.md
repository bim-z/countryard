<!--
Sync Impact Report
- Version change: 1.0.0 -> 1.0.1
- Modified principles: III. Go Naming Convention (clarified)
- Added sections: none
- Removed sections: none
- Templates requiring updates: none required (templates read constitution at runtime)
- Follow-up TODOs: none
-->

# Countryard Constitution

## Core Principles

### I. Product Scope & Platform Parity
Countryard is a tool for flashing OS images to SD cards and flash drives.
It MUST ship two frontends with equivalent core capability:
- GUI: built with Rust and GPUI; MUST run on macOS, Linux, and Windows.
- CLI/TUI: built with Go using Bubble Tea and Charm libraries; MUST run on macOS,
  Linux, and Windows.
The project MUST also support an Android target built with Lynx.
Platform-specific code MUST be isolated behind clear boundaries; shared behavior
MUST NOT be duplicated across frontends without a documented reason.

### II. Strict Directory Boundaries
Source scope is fixed by language/target:
- `cmd/` is Go-only (CLI/TUI).
- `src/` is Rust-only (GUI).
- `android/` is Lynx-only (Android).
New code MUST be placed in the directory that matches its language/target.
Cross-boundary coupling MUST be limited to defined interfaces or build artifacts,
never copy-pasted logic.

### III. Go Naming Convention (NON-NEGOTIABLE)
All Go code under `cmd/` MUST avoid camelCase identifiers.
When an identifier can be a single word, define it in lowercase (e.g., `user`,
`drive`, `flash`). Use PascalCase only when a single word is not possible or
export visibility requires it (e.g., ambiguity or cross-package access).
This rule applies to variables, parameters, functions, types, and fields.

Rationale: consistent, readable Go style as chosen by the project owner.

### IV. Safety for Destructive Operations
Flashing writes data to removable devices and can destroy data.
Any operation that writes to a device MUST make the target explicit, require
clear user confirmation before write, and surface actionable errors.
The tool MUST NOT write to an ambiguous or implicit device target.

### V. Simplicity (YAGNI)
Implement the smallest change that fully solves the task.
Prefer standard library and existing project code over new abstractions or
dependencies. Do not add features, options, or layers that were not requested.

## Technology & Structure Constraints

- GUI stack: Rust + GPUI (`src/`).
- CLI/TUI stack: Go + Bubble Tea + Charm ecosystem (`cmd/`).
- Android stack: Lynx (`android/`), with Bun available in the environment.
- Supported desktop platforms: macOS, Linux, Windows (GUI and CLI/TUI).
- Supported mobile platform: Android (Lynx target).
- Repository layout MUST preserve the directory boundaries defined in Principle II.

## Development Workflow

- Changes MUST stay within the scope of the language/target directory they touch.
- Code review MUST verify: platform scope is respected, directory boundaries hold,
  Go naming rules are followed, and destructive actions remain explicit/confirmed.
- Prefer small, testable increments. A non-trivial logic change SHOULD include a
  focused test or an assert-based self-check.
- Keep user-facing CLI/TUI behavior consistent across supported platforms.

## Governance

This constitution supersedes other local conventions for this repository.
Amendments require an update to this file, a version bump, and a Sync Impact
Report describing the change.
Versioning policy (semantic):
- MAJOR: backward-incompatible governance or principle removal/redefinition.
- MINOR: new principle/section added or materially expanded guidance.
- PATCH: clarifications, wording, or non-semantic refinements.
Compliance: every change review MUST confirm adherence to the principles above.

**Version**: 1.0.1 | **Ratified**: 2026-12-25 | **Last Amended**: 2026-12-26
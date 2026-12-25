# Implementation Plan: Simple Image Flasher

**Branch**: `001-simple-image-flasher` | **Date**: 2026-12-25 | **Spec**: `specs/001-simple-image-flasher/spec.md`
**Input**: Feature specification from `specs/001-simple-image-flasher/spec.md`

## Summary

Build a simple, no-settings OS image flasher for SD cards and USB flash drives.
The product exposes one core flow: pick an isohybrid image, pick a removable
drive, confirm, flash, and show progress/result. Technical approach: three
frontends sharing the same behavior contract (Rust/GPUI desktop GUI in `src/`,
Go/Cobra+Bubble Tea desktop CLI/TUI in `cmd/`, Lynx Android target in
`android/`), each using native platform device access and a direct whole-image
write path with explicit target confirmation.

## Technical Context

**Language/Version**: Rust stable (edition 2021+) for GUI; Go 1.22+ for CLI/TUI; JavaScript/TypeScript (Bun) for Lynx Android target  
**Primary Dependencies**: Rust: `gpui`, `gpui-kit`, `libc`. Go: `cobra`, `bubbletea`, `bubbles`, `huh`, `glamour`, `fang` (Charm ecosystem). Android: Lynx  
**Storage**: N/A (local image files and removable block devices only)  
**Testing**: `cargo test` for Rust; `go test` for Go; manual device-flow checks for Lynx/Android  
**Target Platform**: macOS, Linux, Windows (GUI + CLI/TUI); Android (Lynx)  
**Project Type**: multi-frontend local tool (desktop GUI + CLI/TUI + Android)  
**Performance Goals**: progress updates at least every 2 seconds; flash start feels immediate after confirmation; write speed limited mainly by device I/O  
**Constraints**: isohybrid images only; no configuration settings; explicit target confirmation before any write; never write to an ambiguous/implicit target; Go code avoids camelCase, uses single lowercase words where possible, and uses PascalCase only when needed  
**Scale/Scope**: single local user, one image-to-one-device flash at a time, 3 frontends, 1 primary flow

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Product Scope & Platform Parity** — PASS. Plan covers GUI (Rust+GPUI),
  CLI/TUI (Go+Bubble Tea/Charm), and Android (Lynx) with the same core flow.
- **II. Strict Directory Boundaries** — PASS. `src/` Rust-only, `cmd/` Go-only,
  `android/` Lynx-only; shared behavior documented as contract, not copied logic.
- **III. Go Naming Convention (NON-NEGOTIABLE)** — PASS. Plan and contracts use
  single-word/PascalCase Go naming guidance; implementation must follow it.
- **IV. Safety for Destructive Operations** — PASS. Explicit device identity,
  explicit confirmation, pre-write validation, and clear failure states required.
- **V. Simplicity (YAGNI)** — PASS. No settings, no extra formats, no extra
  services/abstractions beyond what the flow needs.

**Gate result (pre-research): PASS** — no violations.

## Project Structure

### Documentation (this feature)

```text
specs/001-simple-image-flasher/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
cmd/
├── main.go              # Go entrypoint (Cobra/Fang)
├── root/                # root command wiring
├── flash/               # flash command + Bubble Tea flow
├── device/              # removable-drive discovery/selection
├── image/               # isohybrid validation
└── ui/                  # Bubbles/Huh/Glamour presentation helpers

src/
├── main.rs              # Rust GUI entrypoint
├── app/                 # GPUI app/window/views
├── flash/               # flash job state + progress
├── device/              # removable-drive discovery
└── image/               # image validation

android/
├── app/                 # Lynx app UI/flow
├── device/              # Android removable-storage access
├── image/               # image selection/validation
└── flash/               # flash execution + progress bridge

tests/                   # created only when tests are added
├── go/
└── rust/
```

**Structure Decision**: Use a three-frontend layout that matches the
constitution: `cmd/` for Go CLI/TUI, `src/` for Rust GUI, `android/` for Lynx.
Each frontend owns its platform UI and device access; behavior is aligned by the
feature contract in `specs/001-simple-image-flasher/contracts/`.

## Phase 0: Research (output: research.md)

- Confirm the core flow and constraints from the spec (no settings, isohybrid-only,
  explicit confirmation, progress).
- Choose dependency roles for the user-provided stack (Cobra/Fang command surface,
  Bubble Tea/Bubbles/Huh/Glamour TUI UX, GPUI/gpui-kit GUI, libc for low-level
  device I/O where needed, Lynx for Android).
- Define cross-platform device-safety rules (removable-only targets, identity
  display, size check before write).
- Record validation/testing approach per frontend.

## Phase 1: Design & Contracts (outputs: data-model.md, contracts/, quickstart.md)

- Model Image, RemovableDrive, FlashJob, and FlashResult.
- Define CLI contract (commands/flags/exit/output) and UI flow contract (states
  and required confirmations/progress).
- Write quickstart with runnable validation commands and manual device checks.
- Re-check constitution gates after design.

## Constitution Check (Post-Design)

- **I. Product Scope & Platform Parity** — PASS. Design artifacts cover all three
  frontends and the same flow.
- **II. Strict Directory Boundaries** — PASS. No cross-directory source mixing;
  contract is documentation-only.
- **III. Go Naming Convention (NON-NEGOTIABLE)** — PASS. CLI contract uses
  single-word command/flag names and notes PascalCase/single-word identifier rule.
- **IV. Safety for Destructive Operations** — PASS. Contracts require explicit
  target, confirmation, size/validity checks, and clear failure reporting.
- **V. Simplicity (YAGNI)** — PASS. No settings, no extra commands/flows.

**Gate result (post-design): PASS**.

## Complexity Tracking

No constitution violations.

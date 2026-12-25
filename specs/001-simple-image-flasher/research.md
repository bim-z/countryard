# Research: Simple Image Flasher

## Decision 1: One core flow, no settings

- **Decision**: Implement one flow only: select image -> select removable drive ->
  confirm target -> flash -> show progress/result.
- **Rationale**: Matches the spec and the "simple as Etcher/dd" goal. Fewer
  branches means fewer failure modes in a destructive tool.
- **Alternatives considered**: Rufus-style options (partition scheme, filesystem,
  persistence). Rejected: explicitly out of scope and adds risk.

## Decision 2: Isohybrid-only input

- **Decision**: Accept only images confirmed as isohybrid-compatible; reject others
  before any write.
- **Rationale**: User requested isohybrid-only support. Early rejection prevents
  writing an image that will not boot as expected.
- **Alternatives considered**: Accept any raw image. Rejected for this feature by
  product scope; can be revisited as a future amendment.

## Decision 3: Frontend stack (user-provided)

- **Decision**: Use the stack named by the project owner:
  - GUI (`src/`, Rust): `gpui` + `gpui-kit` for UI, `libc` for low-level
    POSIX/device operations where needed.
  - CLI/TUI (`cmd/`, Go): `cobra` for command surface, `bubbletea` + `bubbles`
    for TUI state/rendering, `huh` for confirmation/input, `glamour` for
    readable styled text, `fang` for CLI execution polish.
  - Android (`android/`): Lynx.
- **Rationale**: Aligns with constitution and owner's requested libraries.
- **Alternatives considered**: Other UI/CLI frameworks. Rejected: owner-specified.

## Decision 4: Device safety model

- **Decision**: List only removable drives; show name + size + identifier; require
  explicit confirmation that restates the target; block if image is invalid,
  unreadable, larger than target, or target missing.
- **Rationale**: Flashing is destructive (Constitution IV). The target must never
  be ambiguous.
- **Alternatives considered**: Allow manual device path entry as the primary flow.
  Rejected as primary: easy to mistype; may be added only if a future spec asks.

## Decision 5: Progress and completion

- **Decision**: Report progress continuously (at least every 2 seconds) with
  bytes/percent and a clear final success/failure state. On failure, warn the
  target may be unusable.
- **Rationale**: Meets SC-004/SC-005 and prevents "is it stuck?" confusion.
- **Alternatives considered**: Silent write like plain `dd`. Rejected: poor UX.

## Decision 6: Verification posture

- **Decision**: Default to a single write pass with clear completion status; no
  optional verify setting (no settings at all). Verification can be considered
  later only if it does not add user-facing options.
- **Rationale**: User asked for "very fast" and "no settings". A forced extra
  verify pass conflicts with speed; a toggle conflicts with no-settings.
- **Alternatives considered**: Always-verify (Etcher-like). Rejected: slower and
  not requested; noted as product tradeoff.

## Decision 7: Testing/validation approach

- **Decision**: Use `cargo test` for Rust unit logic (image/size/state), `go test`
  for Go unit logic (argument/validation/state), and a manual quickstart for real
  device flows on each platform.
- **Rationale**: Core logic is testable without hardware; actual device writes
  require platform/manual validation.
- **Alternatives considered**: Hardware-in-CI only. Rejected: not portable or
  available in this environment.

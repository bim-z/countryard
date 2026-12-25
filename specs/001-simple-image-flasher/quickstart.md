# Quickstart: Simple Image Flasher

Goal: validate the end-to-end flash flow safely. Use a spare removable drive
whose contents can be destroyed.

## Prerequisites

- A valid isohybrid OS image file.
- A removable SD card or USB flash drive that can be erased.
- Desktop toolchains: Rust stable + Cargo; Go 1.22+; Android: Bun + Lynx.
- Sufficient permission to read the image and write to the removable device.

## Build & Run

- Go CLI/TUI (`cmd/`):
  - `go test ./...` — unit checks (validation/state).
  - `go run ./cmd` — launch interactive TUI.
  - `go run ./cmd flash <image> <device>` — explicit non-interactive flow.
- Rust GUI (`src/`):
  - `cargo test` — unit checks (validation/state).
  - `cargo run` — launch desktop GUI.
- Lynx Android (`android/`):
  - `bun install` then run the Lynx app from `android/` per Lynx tooling.

## End-to-End Validation Scenarios

1. **Happy path**: Run either frontend, select a valid isohybrid image, select
   the spare removable drive, confirm, and watch progress. Expect a clear success
   state and safe-to-remove notice. Boot from the drive on target hardware if
   available.
2. **Confirmation gate**: Select an image and drive, then cancel at confirmation.
   Expect no bytes written.
3. **Invalid image**: Select a non-isohybrid or unreadable file. Expect rejection
   before any write.
4. **Size mismatch**: Select an image larger than the drive. Expect a blocked
   flash with a plain-language explanation.
5. **Interruption**: Remove the drive mid-flash. Expect a failure state warning
   that the drive may be unusable, never a success message.

## References

- Behavior/state contract: `specs/001-simple-image-flasher/contracts/ui-flow-contract.md`
- CLI contract: `specs/001-simple-image-flasher/contracts/cli-contract.md`
- Entities and rules: `specs/001-simple-image-flasher/data-model.md`

# CLI Contract: Simple Image Flasher

Go CLI in `cmd/`. Built with Cobra + Fang; TUI with Bubble Tea, Bubbles, Huh,
and Glamour. Go identifiers MUST avoid camelCase, using single-word/PascalCase
names (Constitution III).

## Command Surface

- `countryard` (default): launches the interactive TUI flow.
- `countryard flash <image> <device>`: non-interactive explicit flash, still
  requiring explicit confirmation before writing.

No configuration flags (no filesystem, partition, verify, or persistence flags).

## Interactive Flow Contract

1. Show detected removable drives (name, size, identifier) or an empty state.
2. Prompt for image file; validate isohybrid compatibility and readability.
3. Prompt for target drive; block if size < image size.
4. Require explicit confirmation that restates target identity and warns of
   data loss. Declining cancels without writing.
5. Stream progress (at least every 2 seconds) and show a final plain-language
   success or failure result.

## Non-Interactive Flow Contract

- Positional args: `<image>` then `<device>` (both required).
- Validate image (isohybrid, readable) and device (removable, size >= image)
  before confirmation.
- Require explicit confirmation before any write (e.g., typing the target
  identifier or an explicit confirmation flag with the exact target identity).
- Print progress to stderr; print final result to stdout.
- Errors print an actionable plain-language message to stderr.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Flash succeeded |
| 1 | Validation, permission, I/O, or cancellation failure |
| 2 | Invalid invocation/arguments |

## Failure Behavior

Any mid-write failure exits non-zero and states that the target may be unusable.
No partial-success message is ever shown.

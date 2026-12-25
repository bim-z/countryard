# UI Flow Contract: Simple Image Flasher

Shared behavior across Rust/GPUI (`src/`), Go TUI (`cmd/`), and Lynx Android
(`android/`). No settings screens, no format options, no configuration storage.

## Screens / States

| State | Required Content | Allowed Actions |
|-------|------------------|-----------------|
| Idle | Select image, list removable drives | Choose image, choose drive |
| InvalidInput | Plain-language reason (bad image, too small, unreadable) | Re-choose image or drive |
| Confirm | Target name, size, identifier; data-loss warning; explicit confirm/cancel | Confirm or cancel |
| InProgress | Continuous progress (at least every 2s), bytes/percent, no settings | Wait (cancel warns of unusable target) |
| Succeeded | Success message, safe-to-remove notice | Finish/start another |
| Failed | Plain-language error, warning target may be unusable | Retry or finish |

## Non-Negotiable Rules

- No write occurs before `Confirm` is explicitly accepted.
- Only removable drives are listed; system disks are never presented as targets.
- No implicit/default target selection.
- Progress is visible during `InProgress` and cannot be confused with idle.
- Failure never reports success, even if some bytes were written.

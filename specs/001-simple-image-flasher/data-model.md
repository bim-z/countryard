# Data Model: Simple Image Flasher

## Entities

### Image

A local OS image file selected by the user.

| Field | Type | Rules |
|-------|------|-------|
| Path | string | Must read a local file |
| SizeBytes | integer | > 0; must be <= target.SizeBytes before flashing |
| IsohybridValid | boolean | Must be `true` to proceed |

**Validation**: reject non-isohybrid, unreadable, or empty files before any write.

### RemovableDrive

A detected removable storage target (SD card or USB flash drive).

| Field | Type | Rules |
|-------|------|-------|
| Identifier | string | Stable platform device identity; shown to user |
| Name | string | Human-readable label; shown to user |
| SizeBytes | integer | > 0; must be >= Image.SizeBytes before flashing |
| IsRemovable | boolean | Must be `true` to be selectable |

**Validation**: only removable drives are selectable; no implicit default target.

### FlashJob

One image-to-drive flash attempt.

| Field | Type | Rules |
|-------|------|-------|
| Image | Image | Validated before write |
| Target | RemovableDrive | Explicitly selected and confirmed |
| State | enum | `AwaitingConfirmation` -> `InProgress` -> `Succeeded` or `Failed` |
| BytesWritten | integer | >= 0; <= Image.SizeBytes |
| TotalBytes | integer | Equal to Image.SizeBytes |
| ProgressUpdatedAt | timestamp | Used to enforce progress update cadence |

**State transitions**:
- `AwaitingConfirmation` -> `InProgress` only after explicit user confirmation
  and all validation checks pass.
- `InProgress` -> `Succeeded` when all bytes are written without error.
- `InProgress` -> `Failed` on read/write/permission/removal error.
- `AwaitingConfirmation` -> cancelled by user with no write performed.

### FlashResult

Final user-facing outcome of a FlashJob.

| Field | Type | Rules |
|-------|------|-------|
| State | enum | `Succeeded` or `Failed` |
| Message | string | Plain-language outcome or actionable error |
| TargetUnusable | boolean | `true` on mid-write failure; warning displayed |

## Relationships

- One `FlashJob` links exactly one `Image` to exactly one `RemovableDrive`.
- One `FlashJob` produces exactly one `FlashResult`.
- Frontends share this conceptual model; no shared runtime code is required.

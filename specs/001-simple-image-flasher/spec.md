# Feature Specification: Simple Image Flasher

**Feature Branch**: `[001-simple-image-flasher]`  
**Created**: 2026-12-25  
**Status**: Draft  
**Input**: User description: "tools ini dibuat untuk flash os images ke sd card atau flash drive, aku mau tools ini sesimple balena etcher atau command dd di linux, karena gak ada pengaturan apapun seperti layaknya rufus, tool ini hanya bisa flash isohybrid, aku ingin sesimple etcher tapi sangat cepat karena native"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Flash an image to a removable drive (Priority: P1)

A user has an OS image file and a removable drive (SD card or USB flash drive).
They open the tool, choose the image, choose the target drive, and start the flash.
The tool writes the image to the drive and clearly reports when it is finished.

**Why this priority**: This is the entire core value of the tool. Without a
successful flash, nothing else matters.

**Independent Test**: Can be fully tested by selecting a valid image and a
removable drive, starting the flash, and confirming the drive contains the
written image and the tool reports completion.

**Acceptance Scenarios**:

1. **Given** a valid isohybrid image and at least one removable drive, **When** the
   user selects the image, selects the drive, and confirms the flash, **Then** the
   tool writes the image to the selected drive and shows a clear success state.
2. **Given** a flash is in progress, **When** the write is still running, **Then** the
   user sees continuous progress feedback and cannot mistake the tool for idle.
3. **Given** the user has completed a flash, **When** the operation finishes, **Then**
   the tool reports success or failure in plain language and tells the user it is
   safe to remove the drive only on success.

---

### User Story 2 - Prevent accidental wrong-target flashes (Priority: P2)

A user may have multiple storage devices connected. The tool makes the chosen
target unmistakable and requires an explicit confirmation before any data is
written, so the user does not accidentally overwrite the wrong drive.

**Why this priority**: Flashing overwrites the target device. A wrong target
means data loss.

**Independent Test**: Can be fully tested by attempting to start a flash and
verifying the tool shows the target identity clearly and blocks writing until the
user explicitly confirms.

**Acceptance Scenarios**:

1. **Given** one or more removable drives are available, **When** the user selects a
   target, **Then** the tool shows the drive's identifying details (name and size at
   minimum) before confirmation.
2. **Given** a target is selected, **When** the user has not explicitly confirmed the
   flash, **Then** no data is written to the device.
3. **Given** the user cancels at confirmation, **When** they return to the main flow,
   **Then** no data has been written and the tool remains ready.

---

### User Story 3 - Understand and recover from problems (Priority: P3)

A user encounters a problem (invalid image, missing device, permission issue,
interrupted write). The tool explains what went wrong in plain language and tells
the user what to do next.

**Why this priority**: Clear failure handling prevents confusion and reduces the
risk of users trusting a bad flash.

**Independent Test**: Can be fully tested by triggering each error condition and
confirming the tool shows a plain-language error and a safe next step.

**Acceptance Scenarios**:

1. **Given** a file that is not a supported isohybrid image, **When** the user
   selects it, **Then** the tool rejects it with a clear message before any write.
2. **Given** the target device is too small for the image, **When** the user attempts
   to flash, **Then** the tool blocks the operation and explains the size mismatch.
3. **Given** a write fails mid-way (device removed, permission denied, or I/O error),
   **When** the failure occurs, **Then** the tool reports failure clearly and warns
   the user that the target may be in an unusable state.

---

### Edge Cases

- What happens when no removable drives are detected? The tool shows an empty
  state and tells the user to insert a drive.
- What happens when the selected image is larger than the selected drive? The
  tool blocks the flash before writing.
- What happens when the drive is removed during flashing? The tool reports a
  failed flash and warns the drive may be incomplete.
- What happens when the user lacks permission to write to the device? The tool
  explains the permission problem and how to proceed safely.
- What happens when the image file is unreadable or corrupted before writing
  starts? The tool reports the read problem and does not start writing.
- What happens when more than one removable drive is connected? The tool lists
  each drive distinctly and requires an explicit choice; it never guesses.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow a user to select a local OS image file to flash.
- **FR-002**: System MUST accept only isohybrid-compatible images and MUST reject
  unsupported image types before writing.
- **FR-003**: System MUST allow a user to select a removable target drive (SD card
  or USB flash drive) from detected devices.
- **FR-004**: System MUST show the target drive's identifying details (at least
  name and size) before confirmation.
- **FR-005**: System MUST require explicit user confirmation before writing any
  data to the target drive.
- **FR-006**: System MUST write the selected image to the selected target drive as
  a complete image flash (no partitioning or configuration options exposed).
- **FR-007**: System MUST show continuous progress feedback during flashing,
  including a clear in-progress state and completion state.
- **FR-008**: System MUST report success or failure in plain language at the end
  of the operation.
- **FR-009**: System MUST prevent starting a flash when the target is too small,
  the image is invalid/unreadable, or no target is selected.
- **FR-010**: System MUST NOT write to a device without an explicit, user-selected
  target and confirmation.
- **FR-011**: System MUST expose no image-configuration settings (no filesystem,
  partition, boot, or persistence options).
- **FR-012**: System MUST keep the primary flow to three user decisions: choose
  image, choose drive, confirm flash.

### Key Entities

- **OS Image**: A local file chosen by the user; has a path, size, and
  isohybrid-compatibility status.
- **Removable Drive**: A detected storage device the user can select; has
  identifying details (name, size, device identity) and availability state.
- **Flash Operation**: A single write attempt linking one image to one drive; has
  states (pending confirmation, in progress, succeeded, failed) and a progress
  indicator.

## Assumptions

- The primary users are people who want to create a bootable removable drive
  quickly and do not need customization options.
- "Isohybrid" means images that are intended to be written directly to a device as
  a whole image; non-isohybrid formats are out of scope.
- The tool is used on systems where the user has sufficient permission to read
  the image and write to the selected removable drive.
- Only removable storage devices are presented as selectable targets; system disks
  are not intended targets.
- No post-write configuration, persistence, partition resizing, or boot tweaks are
  part of this feature.
- Speed is experienced by the user as minimal waiting outside the actual
  device-write time and always-visible progress.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 95% of users can complete a flash on their first attempt without
  reading documentation.
- **SC-002**: A user can go from opening the tool to starting a flash in 3 actions
  or fewer (select image, select drive, confirm).
- **SC-003**: 100% of flash attempts require explicit target confirmation before
  any data is written.
- **SC-004**: During a flash, progress feedback updates at least once every 2
  seconds so users can tell the operation is active.
- **SC-005**: For valid inputs, at least 99% of completed flashes end with a
  correct success or failure report that matches the actual write result.
- **SC-006**: Users report the tool as "simple" (no required configuration steps)
  in at least 90% of usability feedback sessions.

---

description: "Task list for Simple Image Flasher"
---

# Tasks: Simple Image Flasher

**Input**: Design documents from `/specs/001-simple-image-flasher/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: No test tasks generated; tests were not requested in the feature specification.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Go CLI/TUI**: `cmd/` (Go-only; single-word/PascalCase identifiers, no camelCase)
- **Rust GUI**: `src/` (Rust-only)
- **Lynx Android**: `android/` (Lynx-only)

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [X] T001 Create directory structure `cmd/`, `src/`, `android/` per `specs/001-simple-image-flasher/plan.md`
- [X] T002 [P] Initialize Go module in `cmd/go.mod` with cobra, bubbletea, bubbles, huh, glamour, fang
- [X] T003 [P] Initialize Rust crate in `src/Cargo.toml` with gpui, gpui-kit, libc
- [X] T004 [P] Initialize Lynx app in `android/package.json` with Bun

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core types and app bootstraps that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T005 [P] Define PascalCase Image, RemovableDrive, FlashJob, FlashResult types in `cmd/flash/model.go`
- [X] T006 [P] Define Image, RemovableDrive, FlashJob, FlashResult types in `src/app/model.rs`
- [X] T007 [P] Define shared state shape for image, drive, and flash job in `android/app/model.ts`
- [X] T008 [P] Wire Cobra root command and Fang runner in `cmd/main.go` and `cmd/root/root.go`
- [X] T009 [P] Bootstrap GPUI app entry in `src/main.rs` and `src/app/mod.rs`
- [X] T010 [P] Bootstrap Lynx app entry in `android/app/index.tsx`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Flash an image to a removable drive (Priority: P1) 🎯 MVP

**Goal**: Select an image, select a removable drive, confirm, flash, and report progress and result.

**Independent Test**: Select a valid isohybrid image and a spare removable drive, confirm, and verify the drive contains the image with visible progress and a success report.

### Implementation for User Story 1

- [X] T011 [P] [US1] Implement isohybrid validation in `cmd/image/validate.go` (`IsohybridValid` must be `true` to proceed; `SizeBytes > 0`)
- [X] T012 [P] [US1] Implement removable drive discovery in `cmd/device/list.go` (`IsRemovable` must be `true` to be selectable)
- [X] T013 [US1] Implement whole-image write with progress in `cmd/flash/write.go` (`BytesWritten >= 0; <= Image.SizeBytes`, `TotalBytes` equal to `Image.SizeBytes`, `ProgressUpdatedAt` enforces >=2s update cadence) and block write without explicit confirmation
- [X] T014 [US1] Implement interactive Bubble Tea flow using Bubbles, Huh, and Glamour in `cmd/flash/tui.go`
- [X] T015 [US1] Wire `flash <image> <device>` command with explicit confirmation in `cmd/flash/command.go`
- [X] T016 [P] [US1] Implement isohybrid validation and removable drive discovery in `src/image/validate.rs` and `src/device/list.rs`
- [X] T017 [US1] Implement native whole-image write with progress and confirmation gate in `src/flash/write.rs` (`BytesWritten >= 0; <= Image.SizeBytes`, `TotalBytes` equal to `Image.SizeBytes`, `ProgressUpdatedAt` enforces >=2s update cadence), using `libc` for device access
- [X] T018 [US1] Implement GPUI window and main flow view in `src/app/window.rs`
- [X] T019 [P] [US1] Implement image validation, drive listing, and flash write bridge in `android/image/validate.ts`, `android/device/list.ts`, and `android/flash/write.ts`
- [X] T020 [US1] Implement Lynx UI flow with confirmation gate and progress in `android/app/flash.tsx`

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - Prevent accidental wrong-target flashes (Priority: P2)

**Goal**: Make the chosen target unmistakable and guarantee no write without explicit confirmation.

**Independent Test**: Connect multiple removable drives, select one, and verify identity details are displayed, no write occurs before confirmation, and cancellation leaves the device untouched.

### Implementation for User Story 2

- [X] T021 [P] [US2] Render target identity (`Name`, `SizeBytes`, `Identifier`) and distinct multi-drive selection in `cmd/ui/confirm.go`
- [X] T022 [US2] Add cancel path with no-write guarantee and no implicit default target in `cmd/flash/tui.go` and `cmd/flash/command.go`
- [X] T023 [P] [US2] Render target identity (`Name`, `SizeBytes`, `Identifier`) and distinct multi-drive selection in `src/app/confirm.rs`
- [X] T024 [US2] Add cancel path with no-write guarantee and no implicit default target in `src/app/window.rs`
- [X] T025 [P] [US2] Render target identity (`Name`, `SizeBytes`, `Identifier`) and distinct multi-drive selection in `android/app/confirm.tsx`
- [X] T026 [US2] Add cancel path with no-write guarantee and no implicit default target in `android/app/flash.tsx`

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - Understand and recover from problems (Priority: P3)

**Goal**: Explain invalid inputs and failures in plain language with a safe next step.

**Independent Test**: Trigger invalid image, size mismatch, permission denial, and mid-write removal; verify plain-language errors and target-unusable warning on partial writes.

### Implementation for User Story 3

- [X] T027 [P] [US3] Map validation, permission, and I/O failures to plain-language messages in `cmd/ui/error.go`
- [X] T028 [US3] Surface failure results and `TargetUnusable` warning in `cmd/flash/tui.go` and `cmd/flash/command.go`
- [X] T029 [P] [US3] Map validation, permission, and I/O failures to plain-language messages in `src/app/error.rs`
- [X] T030 [US3] Surface failure results and target-unusable warning in `src/app/window.rs`
- [X] T031 [P] [US3] Map validation, permission, and I/O failures to plain-language messages in `android/app/error.ts`
- [X] T032 [US3] Surface failure results and target-unusable warning in `android/app/flash.tsx`

**Checkpoint**: All user stories should now be independently functional

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [X] T033 [P] Validate end-to-end scenarios from `specs/001-simple-image-flasher/quickstart.md` across all three frontends
- [X] T034 [P] Audit Go identifiers in `cmd/` for single lowercase words, PascalCase only when needed, no camelCase (Constitution III)
- [X] T035 [P] Audit directory boundaries (`cmd/` Go-only, `src/` Rust-only, `android/` Lynx-only) per Constitution II
- [X] T036 Review destructive-operation requirements against `specs/001-simple-image-flasher/checklists/safety.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Enhances US1 flows; independently testable
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Enhances US1 flows; independently testable

### Within Each User Story

- Models before services
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if staffed)
- The three frontend tracks (Go, Rust, Lynx) can run in parallel within each story where marked [P]
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch Go core tasks in parallel:
Task: "Implement isohybrid validation in cmd/image/validate.go"
Task: "Implement removable drive discovery in cmd/device/list.go"

# Launch Rust and Lynx setup tasks in parallel:
Task: "Implement isohybrid validation and removable drive discovery in src/image/validate.rs and src/device/list.rs"
Task: "Implement image validation, drive listing, and flash write bridge in android/image/validate.ts, android/device/list.ts, android/flash/write.ts"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1
   - Developer B: User Story 2
   - Developer C: User Story 3
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence

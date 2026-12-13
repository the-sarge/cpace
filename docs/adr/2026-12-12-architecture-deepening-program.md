# Architecture deepening program — 2026-12-12

**Status** — Slice 1 complete. Slice 2 remains unblocked.

## What this is

This program preserves two examples of existing cpace behavior that could drift without detection. The [track plan](2026-12-12-regression-coverage-plan.md) owns the decisions and acceptance criteria. The [program tracker (#337)](https://github.com/the-sarge/cpace/issues/337) owns the live mapping.

## Outcomes that require no implementation

Keep [ADR-0011](0011-post-256bit-ecc-roadmap.md) in force, including the single-suite v0.x hold and paused review outreach. Routine regression coverage and tooling maintenance can proceed. Leave Caller input ownership, Confirmation tag checks, Transcript storage, Single-use state and Message framing seed selection as they stand. The [decision record in the plan](2026-12-12-regression-coverage-plan.md#decisions-closed-without-work) lists reasons and reopening conditions.

Three [opportunistic improvements](../agents/opportunistic-improvements.md) are reminders for related work. They carry no dependency, implementation authorization or completion requirement for this program.

## Tracks, dependencies and frontier

| Track | Plan | Parent issue | Blocked by | Size | Current frontier |
| --- | --- | --- | --- | --- | --- |
| 1. Regression coverage | [Plan](2026-12-12-regression-coverage-plan.md) | [Regression coverage (#331)](https://github.com/the-sarge/cpace/issues/331) | None | Two independent changes | Slice 2 |

[Slice 1](2026-12-12-regression-coverage-plan.md#slice-1--exchange-compatibility) is complete ([#332](https://github.com/the-sarge/cpace/issues/332)). [Slice 2](2026-12-12-regression-coverage-plan.md#slice-2--fuzz-task-execution) has no blockers ([#333](https://github.com/the-sarge/cpace/issues/333)). They exercise separate test surfaces and share no new fixtures. There are no cross-track dependencies.

## Rules that bind the track

Use the [glossary](../../GLOSSARY.md) and [repository constraints](../../AGENTS.md). Preserve shipped behavior, single ownership and complete authority over existing facts. Leave no transitional seams. Each slice gets a fresh context, one independently green change and the shared protocols in the plan. After review and verification, merge the certified change, record the dev-journal completion account and reconcile the tracking pointers before completing its OmniFocus task.

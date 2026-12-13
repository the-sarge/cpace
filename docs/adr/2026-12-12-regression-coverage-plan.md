# Regression coverage implementation plan

- **Date** — 2026-12-12
- **Status** — Slice 1 complete. Slice 2 remains independent and unblocked. This document records test work under existing decisions. It creates no ADR or release exception.
- **Track** — 1 of 1 in the [2026-12-12 program](2026-12-12-architecture-deepening-program.md). No dependencies.
- **Normative scope** — Current outcomes, boundaries, invariants, evidence, blockers and stops. Audit history belongs in the linked review discussion when available.

## Goal

Catch two regressions at the interfaces a caller or operator uses. A coordinated change on both sides of an exchange can preserve agreement while changing bytes. A change between successful input validation and child execution can silently change which fuzz targets run, their arguments or the reported outcome. Both gaps can be tested without moving production responsibilities.

## Current shape verified 2026-12-12

- The Exchange fixture supplies fixed Caller input and repeatable readers, then exposes A, B and the intermediate return of C (`exchange_fixture_test.go:41–119`). The scalar sampler masks bytes (`crypto.go:53–73`). Record the reader fills as byte streams before scalar sampling.
- `api_test.go:60–78,117–151,1950–1990,2004–2062` covers agreement, peer metadata, context information and export separation. A shared change to the exporter input in `session.go:84–113` could preserve agreement and separation. The vectors in `vectors_test.go:342–425` inject draft inputs below the package's context construction (`docs/cpace-core-plan.md:307–318`). Neither layer pins one complete package exchange.
- `Taskfile.yml:290–352` validates inputs, uses jq and xargs to start Bash workers, then combines per-target logs and failure markers. `scripts/validate-fuzz-inputs.sh:1–124` checks the inputs. `scripts/test-fuzz-inputs.sh:56–115` covers validation and selected wiring. `fuzz_registry_test.go:35–109` checks the Fuzz-target registry against source. These checks stop short of observing worker calls.
- `scripts/test-ci-classifier.sh:132–192` already resolves a real Task executable, including the pinned installation fallback, and runs a copied Taskfile. Both the existing local lanes (`Taskfile.yml:194–207,221–229,273–285`) and hosted shell smoke step (`.github/workflows/ci.yml:91–99`) reach this script for code changes.

## Decision

Approve two maintained, example-level regression tests in the existing test lanes. Each is itself a requested verification aid with the narrow owner, payoff and retirement conditions below. Neither creates a new gate, tool dependency, safety guarantee or reason to block unrelated product work on expanding coverage. Plans, reminders, review receipts and tracker pointers are process metadata.

**Non-goals** — Preserve the API, observable errors, package profile, dependencies, release policy, Evidence baseline and operational defaults. No product code, workflow changes, Rapid adoption, benchmark project, long fuzz campaign, security review, release claim or recommendation to ship. Retain current tests. [ADR-0011](0011-post-256bit-ecc-roadmap.md) decisions 1–2 and re-entry conditions (lines 48–49, 55–62) permit this scope. A distant review date adds no reason to reopen the hold. Follow its specific evidence triggers and follow-up ADR requirements if circumstances change.

## Slice graph

| Slice | Disposition | Delivers | Blocked by | Temporary seam to remove |
| --- | --- | --- | --- | --- |
| 1 | [Complete (#332)](https://github.com/the-sarge/cpace/issues/332) | A fixed exchange from Caller input through Session output | None | None |
| 2 | [Unblocked (#333)](https://github.com/the-sarge/cpace/issues/333) | Observed worker calls and aggregate result from the real fuzz task | None | None |

The slices are independent. No unmerged work or unresolved review is a prerequisite. Each numbered slice is one intended pull request. The section heading identifies its contract.

## Implementation slices

### Slice 1 — Exchange compatibility

**Outcome and existing work** — Add one package-local `TestExchangeCompatibility` using the Exchange fixture. Keep draft vectors, field-level checks and agreement tests. [Exchange fixture review nits (#211)](https://github.com/the-sarge/cpace/issues/211), [framing and sampling nits (#217)](https://github.com/the-sarge/cpace/issues/217) and [testing investigation (#228)](https://github.com/the-sarge/cpace/issues/228) retain their scope. No blocker.

**Test first and acceptance evidence**

1. Before changing behavior or fixtures, capture a single successful exchange on the unchanged implementation. Record the source revision and recipe beside reviewed literal expectations in test code. Use `defaultExchangeInputs`, password `password`, identities `initiator` and `responder` in role-local order, context `context`, session ID `sid`, local data `ADa` and `ADb` respectively, and the fixture's repeating `0x11` and `0x22` readers. Keep any capture code temporary. Review the literal baseline independently of the comparison code before accepting it. Stop if the fixture no longer represents these inputs.
2. Use `newExchange` and the separate finish methods to observe the complete A, B and C Message framing bytes. Require success and compare each entire message with its own fixed value. Register cleanup for each Session as soon as acquired. Check both `TranscriptID()` results against the fixed transcript ID, and `Export([]byte("label"), []byte("ctx"), 64)` on both sides against the same fixed 64 bytes. Check `PeerID()` and `PeerAssociatedData()` against literals `responder` and `ADb` for the initiator, `initiator` and `ADa` for the responder. Failures identify the field and role where applicable.
3. Demonstrate sensitivity once by temporarily changing one expected export byte, observe the named comparison fail, restore it and run the focused checks. No mutation of the package or committed update switch. In `TestTranscriptLockingMismatches` (`api_test.go:1296–1315,1350–1356`) correct the two descriptions and sample strings. The edited responder's `SelfID` describes the responder and `PeerID` the initiator. Keep the edited fields, stage and `ErrConfirmationFailed` expectation.

**Ownership, representation and retirement** — The fixture owns exchange setup, the package owns Message framing and Session transitions, and the package test owns one static regression example. The supported actors are the two local roles with those exact inputs. Test literals record the baseline independently of the code being run. This catches accidental byte drift even when peers agree. It makes no independent interoperability, conformance, cryptographic or arbitrary-input guarantee. Retire or deliberately replace the example only when the profile is retired, an authorized change invalidates the baseline or equivalent fixed coverage supersedes it. Investigate unexpected drift before changing expectations.

**Blast radius and closure** — Test-only literals add one reviewed snapshot and one exchange. Use no shared mutable state, concurrent operations, new runtime storage or live secrets. No new persisted authority, restart path, public format, cleanup protocol, dependency or transitional adapter. The test uses normal Session cleanup. No untraced effects within scope. Contract closure is not triggered. One synchronous example and existing mismatch cases cover the accepted test obligation.

**Slice audit** — The owner's design is the existing Exchange fixture with local expectations. Adopt it. Do not do this — derive expectations during the test or generate a second implementation of the exchange. The former hides shared drift and the latter creates a second maintenance obligation. Revisit either — `none: rejected on merit`. Do not split the role labels into a separate change. They explain the same identity orientation for the negative cases at negligible cost. Revisit the split if correcting them requires different behavior.

**Dispatch context and stop** — Read this slice, the shared decision and gates, the cited Go excerpts and the test conventions. No unresolved history or governing diff is needed for this new slice. One new example and two labels fit a single package review. Stop on nondeterminism, a discrepancy requiring a policy choice, a new dependency, or any need to edit production behavior. Preserve the discrepancy for review.

### Slice 2 — Fuzz task execution

**Outcome and existing work** — Add a focused execution case to the existing Task dispatch smoke tests in `scripts/test-ci-classifier.sh`, confined to a subshell with a separate fixture. Reuse its resolved real Task executable before introducing a test-only PATH. Keep validator, classifier and registry tests intact. [Registry drift test fidelity (#208)](https://github.com/the-sarge/cpace/issues/208) remains separate. No blocker.

**Test first and acceptance evidence** — Run the real `fuzz` target against an unmodified copy of `Taskfile.yml` and the executable `scripts/validate-fuzz-inputs.sh` in a fresh temporary root. Use a synthetic `.github/fuzz-targets.json` with two entries (`FuzzOne`, `FuzzTwo`), package `.` and distinct binary names `fuzz_one`, `fuzz_two`. Keep jq, Bash and xargs real. Replace only `go` with a temporary POSIX command that records one complete argument vector and relevant environment per invocation, returning the designated status. Use unique files per call so concurrent writes cannot interleave and duplicates cannot overwrite each other. Inspect the unordered collection after Task exits. Avoid the classifier's fake `git` and `task` and its flattened argument log.

Clear inherited fuzz variables including `FUZZ_RACE`, `FUZZ_MAX_WALL_MINUTES`, `GOMAXPROCS` and the worker cap in the isolated caller. Set `FUZZTIME=1s` and `PARALLEL=2` explicitly. Use separate logs per case. Characterize these three cases first.

| Case | Expected worker observations | Expected Task result |
| --- | --- | --- |
| Both succeed with race and worker settings left at defaults | Once per named target, `go test -race -timeout=0 -fuzz=<target> -fuzztime=1s .` with no `-parallel` argument and an unset or empty worker cap | Zero status, two named PASS results and success summary |
| `FUZZ_RACE=0`, `FUZZ_TEST_PARALLEL=2` and `GOMAXPROCS=2`, only `FuzzTwo` fails | Once per named target, `go test -parallel=2 -timeout=0 -fuzz=<target> -fuzztime=1s .` with `GOMAXPROCS=2` and the supplied settings | Nonzero status, PASS for `FuzzOne`, FAIL and the child's diagnostic for `FuzzTwo`, no success summary |
| `FUZZ_TEST_PARALLEL=08` | No invocation | Nonzero status and the validator's canonical decimal diagnostic |

**Ownership, representation and retirement** — The Taskfile owns worker construction, reporting and status. The validator owns input rejection. Task and jq parse the copies. The smoke test owns observations for these three local examples, with exact argument boundaries and multiplicity. Retain this maintained verification aid while it catches accidental command or status drift. Retire it if the task disappears or equivalent direct coverage replaces it. The recorder cannot attest Go fuzzing, race detection, wall-clock behavior, CPU scheduling, nightly or hosted workflow execution. Keep existing real smoke coverage separate.

**Blast radius and closure** — The added cost is three local Task invocations using existing tools, short-lived worker processes and temporary files. The parent collects facts only after workers exit. Preserve the existing cleanup trap and confine changes to environment and files to the test. No real registry edits, second Task installation, production switch, scheduling guarantee, persisted authority, restart path or transitional seam. No untraced effects within scope. Contract closure is not triggered. Focused examples cover the test's success, failure and early rejection paths. The per-run recorder disappears with the fixture. Use the repository’s POSIX shell conventions in both the parent and the recorder.

**Slice audit and owner's design** — Do not do this — extract a production runner or add a configurable command seam just to test it. Moving the Bash into a runner would simplify invocation but change routing, environment and failure ownership while still requiring a Task integration check. Accept the bounded PATH isolation and recording cost instead. Revisit extraction if a second real caller needs the same execution contract. Do not split worker arguments and failure aggregation. A shared run exposes both at one boundary and splitting duplicates setup. Revisit — `none: rejected on merit`.

**Dispatch context and stop** — Read this slice, the shared decision and gates, the named Taskfile, shell and workflow excerpts, one registry entry and shell conventions. No unresolved history or governing diff is required. The existing Task bootstrap and one isolated fixture keep this to one smoke script. Stop if observing the real path needs another dependency, a production edit, separate installation, shared writable state or timing assumptions, or if actual behavior contradicts a required result.

## Acceptance criteria

- [x] Slice 1 pins the three messages and both Sessions against the stated static example, detects the temporary export mismatch, and labels the responder edits correctly. Expected bytes are independent of runtime computation.
- [ ] Slice 2 observes the stated argument vectors, multiplicities, diagnostics and exit results for the three rows through the real Task entry point. No real fuzz run or repository registry change occurs in the fixture.
- [ ] Each slice independently preserves production files, public behavior, existing tests and dependency policy. Check the changed paths and focused results for that slice only.

## Validation gates

- Slice 1 — `go test . -run '^(TestExchangeCompatibility|TestTranscriptLockingMismatches|TestConfirmedExchangeAndExport|TestSessionPeerMetadata|TestBuildCIWireStability|TestExportDomainSeparation|TestCoreDraft21Vectors)$'`.
- Slice 2 — `task ci:classifier fuzz:inputs`. Existing project validation supplies the real Go tests. A stand-in never counts as fuzz evidence.
- Each slice — inspect the diff, then use `task check` for the full suite including race and existing lint lanes. The stated examples, one temporary negative comparison in Slice 1, no other mutations and normal local and required hosted checks terminate evidence. No additional platforms, timing claims, repetitions or operational experiments. Follow the shared initial review and at most one ordinary replacement budget.

## Decisions for related work

Do not implement these as standalone changes. The [trigger table](../agents/opportunistic-improvements.md) owns the prompts.

| Candidate | Why defer and when to revisit |
| --- | --- |
| Share scan facts | The repeated Taskfile and SAST workflow reads in `tools/releasepolicy/main.go:40–73` have no demonstrated performance cost. Revisit on scan rule or step changes. If sharing facts is warranted, keep verdicts separate. Preserve duplicate diagnostics, routing's cardinality check, failure checks and last report selection, relative order without adjacency, and read errors (`tools/releasepolicy/gosec_policy.go:19–159`). The tag-release policy remains separate under [ADR-0007](0007-release-supply-chain-artifacts.md) and `tools/releasepolicy/policy.go:215–258`. |
| Check release input routing | `scripts/test-ci-classifier.sh:44–70,132–215` already exercises the current paths and dispatch. Hosted checks run the Release policy checker unconditionally (`.github/workflows/ci.yml:98–108`). Revisit on a new read or missed local routing. Compare actual inputs including the catalogue and fixed reads with local decisions in one direction. Do not add a second handwritten list or generate routing. Either choice introduces a second maintenance path. Preserve intentional extra triggers. |
| Exercise Go-tool discovery | `scripts/test-go-tools.sh:80–199` already tests matchers and tracked workflow discovery. Revisit on selection or catalogue changes. Use the actual check on a small clean Git fixture, then change a tracked workflow or checklist one at a time and inspect paths and status. Distinguish tracked YAML extensions from untracked files. A full repository replica would duplicate unrelated policy. [Nested module linting (#280)](https://github.com/the-sarge/cpace/issues/280) has a different scope. |

## Decisions closed without work

Do not do these refactors on current evidence.

| Candidate | Decision and observable reason to revisit |
| --- | --- |
| Move Caller input handoff | `input.go:113–167,186–194` and `core.go:49,113` preserve role-local ownership and the [lifetime audit](../caller-input-secret-lifetime-audit.md). Revisit on an actual ownership or orientation defect. The mislabeled tests belong to Slice 1. |
| Combine Confirmation tag checks | `core.go:53–76,106–129` keeps verification next to each role's different final message and ISK lifetime. A role switch would obscure that distinction. Revisit if a required common change diverges. |
| Consolidate Transcript storage | `transcript.go:5–27` holds representations with distinct consumers. The cap alone establishes no allocation bottleneck. Revisit measured pressure using `bench_test.go:57–76` before changing aliasing. |
| Unify Single-use state further | `terminal_state.go:29–69` already shares the transition. Losing `Finish` and idempotent `Close` have different outcomes under [ADR-0008](0008-single-use-state-close.md). Revisit a demonstrated lifecycle defect. |
| Merge Message framing seed preparation | `framing_catalogue_test.go:292–329` already supplies shared cases. `fuzz_test.go:72–107,190–257` has target-specific needs. Revisit concrete seed drift. Existing fixture documentation work stays with [Exchange fixture review nits (#211)](https://github.com/the-sarge/cpace/issues/211). |

## Operating discipline

The shared review-loop and contract-closure protocols supplied by `$implement-architecture-slice` govern both slices, including finding disposition, semantic families, approach stops during review and verification, diagnosis before reruns, exact-head local certification, hosted verification of the same head, merge, journal and pointer updates. There are no `Review-loop exception:` entries in `AGENTS.md`. Use shared design-cost guidance for a scoped re-audit. Stop for a decision if the representation owner, authorized outcome or single-change boundary must move.

**Hosted CI for this repository** — `.github/workflows/ci.yml:3–8,20–24` runs `Check` on [default pull request events](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request), which exclude marking a draft ready. For a certified branch in this repository, after marking it ready, [start the existing manual workflow](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow) with `gh workflow run ci.yml --ref <head-branch>` if no qualifying run starts automatically. Verify the post-ready run's head SHA matches the certified commit and its `Check` job succeeds. Separately require successful pull request results for `Check`, `DCO`, `Dependency Gate` and `SAST Gate` on that same head ([CI policy](../ci-policy.md#pr-gates)). Manual execution cannot replace pull request checks such as DCO that depend on the event. Stop if either set of evidence is missing.

Do not combine the slices to save a review. Each delivers a useful regression independently, with different owners and failure modes. Neither consumes the other's output. Revisit a merge or artificial ordering — `none: rejected on merit`.

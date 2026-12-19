# External Review Handoff

Date: 2026-12-03

Target module: `github.com/the-sarge/cpace`

Last released tag: `v0.1.3` (signed annotated prerelease tag, published 2026-08-01; `v0.1.2` at `4e661bc1f925ebedf1f270668129d85bab73e468` is historical)

Last released commit: `b4174c6bf4bae78f4081c3d6d6baebff5f1cbbf1` (documentation-only descendant of frozen `v0.1.3` candidate source `1f19e278112fa037890848ed6c086addeffdca4e`)

Current evidence status: see `docs/evidence-baseline.md`. For the published `v0.1.3` candidate contract (`1f19e278112fa037890848ed6c086addeffdca4e`, Go 1.26.5), the dependency/vulnerability/SAST lane (`docs/evidence/1f19e27-20260731/`), Capslock/security-spec/vector lane (`docs/evidence/1f19e27-20260731-protocol/`), paired long-fuzz lane (`docs/evidence/1f19e27-20260731-fuzz/`, with a recorded Intel all-target deadline non-pass and same-host targeted recovery), point-in-time GitHub release-control capture (`docs/evidence/1f19e27-20260801-github/`), assembled August packet (`docs/evidence/1f19e27-20260801-candidate/`), signed-tag Release Validation ([run 30686073480](https://github.com/the-sarge/cpace/actions/runs/30686073480)), and consumer verification (issue #238) are complete. The older `v0.1.2` packet and June `docs/evidence/f7efa6a-20260619/` bundle are historical. Subsequent commits on `main` — including issue #308's confirmation-reflection fix and the classical 256-bit ECC / non-PQ analysis added to `docs/security-assessment.md` — are not covered by the pinned `v0.1.3` evidence lanes and require an exact-candidate refresh and re-pinning before any stronger release claim or resumed outreach.

Latest complete multi-lane evidence packet: `docs/evidence/1f19e27-20260801-candidate/`, pinned to frozen `v0.1.3` source `1f19e278112fa037890848ed6c086addeffdca4e`. It is project-side prerelease evidence, not independent cryptographic review or a production-readiness claim. The older June `docs/evidence/f7efa6a-20260619/` packet is historical.

Published `v0.1.3` candidate source: `1f19e278112fa037890848ed6c086addeffdca4e` (tagged at `b4174c6bf4bae78f4081c3d6d6baebff5f1cbbf1`). Voluntary reviewers inspecting current `main` should note the uncovered post-#308 confirmation-reflection change (`docs/key-confirmation-reflection.md`) and post-`1f19e27` security-assessment prose documented in `docs/evidence-baseline.md`.

Status: auditable draft implementation. This package has not had independent
cryptographic review and is not production-ready.

## Review Goal

When external review is active, the review goal covers the package-owned choices around CPace draft-21 integration, wire framing, caller-facing profile policy, and release evidence. This is separate from, and does not replace, independent cryptographic review before any production-ready claim.

Roadmap hold: accepted [docs/adr/0011-post-256bit-ecc-roadmap.md](adr/0011-post-256bit-ecc-roadmap.md) pauses proactive external-review outreach under issues #29-#31 and commissioning of independent cryptographic review under issue #32 while retaining issues #29-#32 as mandatory production-readiness blockers and continuing to welcome voluntary feedback and `SECURITY.md` reports. Retain this handoff for re-pinning and use when proactive outreach resumes under a superseding accepted ADR.

## Primary References

- `README.md` for the public API contract, integration warnings, and validation
  commands.
- `docs/security-assessment.md` for the current security self-assessment.
- `docs/spec-matrix.md` for the draft-21 requirement mapping.
- `docs/security-spec-audit.md` for the latest completed exact-candidate internal security/spec audit and cross-toolchain vector result.
- `docs/threat-model.md` for assets, attackers, non-goals, and security
  boundaries.
- `docs/integration-guidance.md` for outer negotiation, downgrade protection, role-local identity input, and session-output guidance.
- `docs/dependency-review.md` for dependency and vulnerability scan evidence.
- `docs/fuzz-evidence.md` for local smoke and long-fuzz campaign evidence.
- `docs/capslock-report.md` for static capability-analysis evidence.
- `docs/evidence-baseline.md` for the current evidence-status and stale-trigger index.
- `docs/evidence/1f19e27-20260731/` for exact-candidate dependency/SAST raw evidence and SHA-256 digests.
- `docs/evidence/1f19e27-20260731-protocol/` for exact-candidate Capslock, security/spec, focused protocol, and cross-toolchain vector raw evidence and SHA-256 digests.
- `docs/evidence/1f19e27-20260731-fuzz/` for exact-candidate paired long-fuzz transcripts, the recorded Intel deadline miss, same-host targeted recovery, and SHA-256 digests.
- `docs/evidence/1f19e27-20260801-github/` for point-in-time GitHub ruleset, branch-protection, required-check, alert, Scorecard, scheduled-workflow, timing-failure/recovery, and SHA-256 evidence.
- `docs/evidence/1f19e27-20260801-candidate/` for the complete current packet manifest, extracted release notes, final pre-tag gate, and SHA-256 digests.
- `docs/evidence/f7efa6a-20260619/` for the historical multi-lane raw evidence bundle and SHA-256 digests.
- `docs/evidence/v012-candidate-20260508/` for raw v0.1.2 candidate transcript
  files and SHA-256 digests.
- `docs/evidence/v012-soak-20260509/` for raw v0.1.2 supplemental fuzz soak
  transcripts and SHA-256 digests, including the iMacPro all-target non-pass
  and clean same-host targeted `FuzzProtocolConsistency` rerun.
- `docs/performance.md` for local benchmark and allocation-measurement guidance.
- `docs/ci-policy.md` for hosted-runner policy, background signal, long-fuzz
  evidence, and signed release tags.
- `docs/release-checklist.md` for exact-candidate release evidence steps.

## Implemented Scope

The package implements only `CPACE-RISTR255-SHA512` from
`draft-irtf-cfrg-cpace-21`.

The public API exposes initiator-responder mode only. A session is returned
only after explicit key confirmation succeeds. `Respond` returning success is
not authentication.

The package is intentionally not a generic CPace framework. It does not expose
other CPace suites, X25519/X448/NIST curves, symmetric mode, a raw-CI API, or
application negotiation. Applications must provide downgrade protection for any
outer negotiation that happens before CPace inputs are fixed.

## Package-Owned Choices To Review

- `cpace-go` CI construction from draft version, suite, role labels, role-local party identities, and caller context.
- Binary wire framing with format byte `0xc1`, suite and role bytes, and
  draft LEB128 length-value fields.
- Non-configurable per-field size caps: passwords and party IDs at 4 KiB,
  context and session IDs at 1 KiB, associated data at 64 KiB, and exact-sized
  public shares and confirmation tags.
- Default rejection of empty `SessionID`, with `AllowEmptySessionID` kept only
  for draft-21 compatibility or deliberately compatible profiles.
- Draft-compatible confirmation tag inputs, with no package-added role labels
  in the confirmation MACs.
- Scalar sampling profile: masked canonical 32-byte sampling with a bounded
  defensive retry loop whose only reachable retry is an all-zero masked sample,
  following the draft-21 Ristretto255 recommendation rather than the allowed
  64-byte uniform-sampling alternative.
- `Session.Export` as HKDF-SHA512 over the confirmed ISK, and
  `Session.TranscriptID` as the draft `CPaceSidOutput` rather than a complete
  channel binding for outer negotiation.
- Best-effort session key cleanup through `Session.Close`, with no claim of
  resistance to local memory disclosure under the Go runtime.

## Evidence Snapshot

`v0.1.3` is an SSH-signed annotated prerelease tag at commit `b4174c6bf4bae78f4081c3d6d6baebff5f1cbbf1` (descended from frozen source `1f19e278112fa037890848ed6c086addeffdca4e`), published on 2026-08-01. Tag-triggered Release Validation ([run 30686073480](https://github.com/the-sarge/cpace/actions/runs/30686073480)) passed signed-tag verification, `Check`, `Race`, `Govulncheck`, `Gosec` with SARIF upload, CycloneDX SBOM generation/validation, GitHub/Sigstore attestation, and prerelease publication, and consumer verification completed on issue #238. Historical `v0.1.2` (`4e661bc1f925ebedf1f270668129d85bab73e468`, run `25588835119`) and the June `docs/evidence/f7efa6a-20260619/` bundle remain historical records.

The current evidence status and freshness caveats are indexed in `docs/evidence-baseline.md`. The assembled August packet `docs/evidence/1f19e27-20260801-candidate/` hash-links the Go 1.26.5 dependency/SAST, protocol/capability/cross-toolchain vector, paired long-fuzz (with recorded Intel deadline miss and same-host targeted recovery), and 2026-08-01 GitHub release-control bundles for `1f19e278112fa037890848ed6c086addeffdca4e`. Publication verification is complete for `v0.1.3`, while post-`v0.1.3` changes on `main` (including issue #308's confirmation-reflection fix and the newly added classical 256-bit ECC / non-PQ analysis in `docs/security-assessment.md`) are not covered by those pinned lanes and require a fresh exact-candidate refresh and re-pinning before any stronger release claim.

Capslock capability-analysis evidence is recorded in `docs/capslock-report.md`; the exact-candidate rerun found unchanged classes and counts, and its pinned baseline and freshness caveat are indexed in `docs/evidence-baseline.md`.

OSS-Fuzz onboarding is not currently available. Upstream PR `google/oss-fuzz#15480` had passed the PR helper build, header check, and Google CLA check, but it was closed on 2026-05-11 after OSS-Fuzz maintainers declined the project for current project-size/user-base reasons and suggested ClusterFuzzLite instead.

Current compensating fuzz signal remains maintainer-controlled long fuzzing, scheduled hosted fuzzing, and autoscaled trusted-runner fuzzing; possible ClusterFuzzLite integration would be future additional CI signal rather than a replacement release claim.

## Review Questions

- Is the package-owned CI construction appropriate for a Go package profile over draft-21, and are the role-local identity-input requirements clear enough for real integrations?
- Is the binary wire framing unambiguous, injective for the represented fields,
  and sufficiently future-versioned?
- Are the per-field size caps reasonable for a library API, and are the
  associated-data warnings sufficient to keep callers from treating AD as a
  large payload channel?
- Is default rejection of empty session IDs the right package posture while
  preserving explicit draft compatibility?
- Are the scalar sampling, invalid-point handling, confirmation, exporter, and
  session lifecycle claims in the docs accurate and complete?
- Are the CI, dependency, fuzz, and release-tag controls sufficient evidence for
  an auditable prerelease, assuming independent cryptographic review remains
  required?

## Remaining Release Blockers

- Lift the accepted [ADR-0011](adr/0011-post-256bit-ecc-roadmap.md) roadmap hold via a superseding accepted ADR and satisfy the complete [Release Bar](security-assessment.md#release-bar).
- Complete external review of package-owned framing, CI construction, and
  profile choices.
- Obtain independent cryptographic review before any production-ready claim.
- Refresh exact-release dependency review, long fuzz evidence, Capslock
  capability evidence, and security/spec audit after review-driven or
  security-relevant changes before any production-readiness claim.
- Resolve any critical or high review findings before moving beyond the `v0.x`
  prerelease line.

# Reviewer Outreach Note

Use this note as a starting point when asking for external review. Adjust the
recipient, scope, and time expectations before sending.

Roadmap hold: accepted [docs/adr/0011-post-256bit-ecc-roadmap.md](adr/0011-post-256bit-ecc-roadmap.md) pauses proactive external-review outreach under issues #29-#31 and audit commissioning under issue #32 while keeping issues #29-#32 as release blockers and continuing to welcome voluntary feedback and `SECURITY.md` reports. Retain this template for use when proactive outreach resumes under a superseding accepted ADR.

## Short Note

Hello,

I am looking for external review of a Go CPace draft implementation:

`https://github.com/the-sarge/cpace`

The package implements only `CPACE-RISTR255-SHA512` from
`draft-irtf-cfrg-cpace-21`, in initiator-responder mode with mandatory explicit
key confirmation. It is explicitly marked as an auditable draft implementation,
not production-ready cryptographic software.

The review handoff is here:

`https://github.com/the-sarge/cpace/blob/main/docs/external-review-handoff.md`

The threat model is here:

`https://github.com/the-sarge/cpace/blob/main/docs/threat-model.md`

The most useful review focus would be:

- package-owned context-info construction and role-local identity input;
- binary wire framing and field-size limits;
- empty-session-ID policy and integration guidance;
- scalar sampling, invalid-point handling, confirmation, exporter, and session
  lifecycle claims;
- whether the CI, dependency, fuzz, and signed-release evidence is sufficient
  for an auditable prerelease while independent cryptographic review remains a
  blocker.

The public tracking issues for those review areas are:

- `https://github.com/the-sarge/cpace/issues/29`
- `https://github.com/the-sarge/cpace/issues/30`
- `https://github.com/the-sarge/cpace/issues/31`

The latest published prerelease is `v0.1.3` (SSH-signed annotated tag at `b4174c6bf4bae78f4081c3d6d6baebff5f1cbbf1`, descended from frozen source `1f19e278112fa037890848ed6c086addeffdca4e`, with completed Release Validation and consumer verification). Its assembled August evidence packet is indexed in `docs/evidence-baseline.md` (the earlier June `docs/evidence/f7efa6a-20260619/` packet is historical):

`https://github.com/the-sarge/cpace/tree/main/docs/evidence/1f19e27-20260801-candidate`

Subsequent changes on `main` (including issue #308's confirmation-reflection fix and the classical 256-bit ECC / non-PQ analysis in `docs/security-assessment.md`) are not covered by the pinned `v0.1.3` lanes and require a fresh exact-candidate refresh and re-pinning when outreach resumes. This is still unaudited prerelease evidence, not a production-readiness claim.

Please report private vulnerabilities through the channels in `SECURITY.md`.
Public review notes that are not sensitive can be opened as GitHub issues.

Thank you.

## Reviewer Packet

Primary files for review:

- `README.md`
- `SECURITY.md`
- `docs/external-review-handoff.md`
- `docs/security-assessment.md`
- `docs/spec-matrix.md`
- `docs/integration-guidance.md`
- `docs/ci-policy.md`
- `docs/dependency-review.md`
- `docs/fuzz-evidence.md`
- `docs/security-spec-audit.md`
- `docs/capslock-report.md`
- `docs/evidence-baseline.md`
- `docs/evidence/1f19e27-20260801-candidate/README.md`
- `docs/performance.md`

Open release blockers:

- lift the accepted [ADR-0011](adr/0011-post-256bit-ecc-roadmap.md) roadmap hold via a superseding accepted ADR and satisfy the complete [Release Bar](security-assessment.md#release-bar);
- external review of package-owned framing, context-info construction, and
  profile choices;
- independent cryptographic review;
- exact-candidate dependency review, long fuzzing, and security/spec audit after
  review-driven changes.

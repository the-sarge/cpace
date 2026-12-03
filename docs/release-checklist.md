# Release Checklist

This checklist is for future prerelease or production-readiness candidates. It
does not make the current package production-ready.

Current release status: `v0.1.3` was published on 2026-08-01 as an explicitly non-production-ready single-suite prerelease (historical execution record in [`docs/v0.1.3-release-plan.md`](v0.1.3-release-plan.md), which excluded the unmerged `ADR-0010` monorepo proposal). No new release candidate is currently selected. Accepted [`docs/adr/0011-post-256bit-ecc-roadmap.md`](adr/0011-post-256bit-ecc-roadmap.md) holds `v0.x` on single-suite `CPACE-RISTR255-SHA512`, withdraws the unmerged `ADR-0010` monorepo proposal, and pauses `v1.0.0`, proactive external-review outreach (#29-#31), and independent audit commissioning (#32) until a superseding accepted ADR lifts the hold and authorizes resuming those paused activities under its re-entry triggers. Routine non-production `v0.x` maintenance prereleases (for example, carrying the issue #308 confirmation-reflection fix) remain permitted during the hold using this reusable checklist and the applicable exact-candidate evidence process with a candidate-specific evidence record.

## 1. Freeze Candidate Scope

- Identify the exact candidate commit.
- Confirm whether the release is a prerelease snapshot or a
  production-readiness candidate.
- Confirm no untracked protocol, parser/framing, dependency, toolchain, fuzz
  harness, or package-profile documentation changes are missing from the
  candidate.
- Update `CHANGELOG.md`.

### Historical `v0.1.3` GitHub Actions disposition

PR #227 was included through merge commit `6be725fe617b2ad47fd260f39382d000c438e292` before freezing the `v0.1.3` candidate. That update kept every Action pinned to a full commit SHA and retained the release policy checker's supported-action enforcement. Frozen `v0.1.3` candidate source `1f19e278112fa037890848ed6c086addeffdca4e` included that merge, and issues #233-#237 ran their exact-candidate evidence lanes against that SHA.

### Historical `v0.1.3` candidate source freeze

For published `v0.1.3`, the exact clean candidate source commit was `1f19e278112fa037890848ed6c086addeffdca4e`, against which issues #233-#237 ran their evidence lanes (see [`docs/v0.1.3-release-plan.md`](v0.1.3-release-plan.md) and `docs/evidence/1f19e27-20260801-candidate/`). For any future `v0.x` maintenance prerelease (for example, carrying the issue #308 confirmation-reflection fix) or later release candidate, select a new exact clean candidate commit, run fresh applicable evidence lanes against that commit, and restart every affected lane if security-relevant state changes before tagging.

## 2. Local Validation

Run from the candidate commit:

```sh
task docs:check
task quick
task check
```

For release-oriented changes, also run:

```sh
go test -race ./...
task lint:golangci
scripts/go-tool.sh run govulncheck -test -show verbose ./...
scripts/go-tool.sh run gosec -tests ./...
```

The version pins for these tools live in `scripts/go-tool-versions.sh`. Record command versions and results in the relevant evidence docs if the candidate is making a stronger release-readiness claim.

## 3. Evidence Bundle

Before refreshing summary docs, choose the evidence mode for the candidate:

- immutable GitHub Actions or manual workflow artifacts tied to the exact
  commit;
- committed raw transcripts under `docs/evidence/<candidate-or-date>/` with
  `SHA256SUMS`;
- both, when practical.

For exact-candidate releases and toolchain-security refreshes, prefer raw
artifacts over handwritten summaries. Follow `docs/evidence/README.md` for the
bundle shape, required metadata, checksum verification, and optional detached
signature handling. Summary docs may explain evidence, but the evidence packet
should preserve the raw logs or immutable workflow links.

Before each release, capture the active `refs/tags/v*` tag-authority ruleset JSON as recurring release evidence. Record `gh api /repos/the-sarge/cpace/rulesets` and `gh api /repos/the-sarge/cpace/rulesets/16048307`, then confirm ruleset `16048307` is active, covers creation/update/deletion for `refs/tags/v*`, has `bypass_actors: []`, and reports `current_user_can_bypass: never`. The current `v0.1.3` capture is committed under `docs/evidence/1f19e27-20260801-github/`; the 2026-06-10 and 2026-06-19 bundles are historical, and each release still needs a fresh-enough capture because GitHub ruleset state is admin-mutable.

For `v0.1.3`, the same 2026-08-01 bundle captures strict `main` protection, the exact required contexts and their successful PR #239 results, empty open Code Scanning/Dependabot/secret-scanning alert responses, the current Scorecard result, and recent scheduled vulnerability, SAST, cross-platform, and fuzz signal. It explicitly records that the frozen source SHA is an intermediate PR commit without direct check suites, plus the successful checked descendant and a Nightly Fuzz deadline failure/recovery pair; preserve those qualifications at the candidate gate.

The assembled `v0.1.3` packet is `docs/evidence/1f19e27-20260801-candidate/`. Its manifest hash-links the four current evidence bundles to the same frozen source contract, and its final-gate transcript records the release-facing validation commands and results. The signed tag, tag-triggered Release Validation, post-SARIF alert check, and published asset verification remain steps 10-12; those checks are structurally post-tag and cannot be used as pre-tag evidence.

## 4. Long Fuzz Evidence

Run every target from the fuzz-target registry (`.github/fuzz-targets.json`, with target function, package, and OSS-Fuzz-compatible binary name) against the exact candidate commit after the `go test ./...` drift check has confirmed the registry, defined fuzz functions, and OSS-Fuzz-compatible build lines agree. Use maintainer-controlled machines or trusted main-only/manual workflows.

Recommended shape for stable evidence runs:

```sh
FUZZ_RACE=0 GOMAXPROCS=4 FUZZTIME=1h PARALLEL=1 task fuzz
```

Record host, platform, Go version, Task version, command, start/end UTC,
target count, candidate commit, result, and residual risk in
`docs/fuzz-evidence.md`.

For release candidates and toolchain-security refreshes, preserve raw logs,
workflow artifact links, or both according to the evidence-bundle policy. For
lighter external-review refreshes, committed summaries are acceptable when they
do not make a stronger release-readiness claim, but prefer raw artifacts when
collecting them is low-friction.

If wrapping the command to capture timestamps and logs, avoid shell built-in
names such as zsh's read-only `status`; use a variable such as `rc` for the
command exit code.

## 5. Evidence Refresh

Refresh the evidence docs when the candidate changes security-relevant state:

- `docs/evidence-baseline.md` for the current pinned baseline, candidate target, and stale-trigger index.
- `docs/dependency-review.md` for dependency, vulnerability, and gosec results.
- `docs/fuzz-evidence.md` for fuzz campaign evidence.
- `docs/security-spec-audit.md` for review of `docs/security-assessment.md` and
  `docs/spec-matrix.md` against the exact candidate.
- `docs/project-plan.md` for release-readiness status and remaining blockers.

When a Go toolchain update triggers the refresh, run the vector-stability lane
from `docs/evidence/README.md` under the old and new Go toolchains when both
are available. Preserve the raw logs and explicitly record whether the vector
results are bit-identical. If the previous toolchain is unavailable, state that
limitation instead of implying bit-identical behavior from current-toolchain
tests alone.

## 6. SCA, SAST, And VEX Review

Apply the thresholds in `docs/security-gates.md` before tagging. Do not publish
a release with unresolved SCA or SAST violations unless the finding is fixed,
declared non-exploitable in `docs/vex.md`, or otherwise suppressed with a
documented rationale that reviewers can inspect.

## 7. Release Asset Scope And SBOM

The canonical source release artifact remains the repository content reachable from the signed annotated tag. For signed `v*` tags, the GitHub Release must also include a CycloneDX JSON 1.5 SBOM named `cpace-<tag>.cdx.json` and the SBOM attestation bundle named `cpace-<tag>.cdx.json.sigstore.json`. Tags in the `v0.x` range and SemVer prerelease tags are published as GitHub prereleases and are not marked latest.

Do not publish a release until the Release Validation workflow has generated and validated the SBOM, attested it with GitHub artifact attestations, attached the SBOM and Sigstore bundle, and appended the SBOM SHA-256 checksum to the release body. The checksum is release-body corruption detection only; the SBOM's authenticity comes from the attached attestation bundle and `gh attestation verify`.

The pre-tag local gate remains the prevention layer because Go module proxy and checksum database entries may observe a pushed tag before tag-triggered CI finishes. A failed Release Validation run means cutting a superseding tag, not force-updating the failed tag.

No SLSA Build Level 3 provenance is generated for v1.0.0. ADR-0007 defers Level 3 source-only-module provenance to a later v1.x minor release after the SLSA generator path is validated.

## 8. Source Repository Scope

Current releases are built from this single source repository.

If a future release is made from multiple source repositories, each subproject
must enforce security requirements that are at least as strict as this
repository's requirements for DCO signoff, required tests, branch and tag
protection, dependency review, SAST/SCA handling, secret management, release
signing, and vulnerability disclosure. Record the subproject repositories and
their evidence before tagging.

## 9. GitHub Checks

Before tagging, confirm:

- required `Check` is passing on `main`;
- CodeQL has no unexpected open alerts;
- the `SAST Gate` golangci-lint lane and the vulnerability-scan lane have no unresolved findings;
- Scorecard results are current enough for the release posture being claimed;
- branch and tag protections are active.

## 10. Signed Tag

Create and locally verify a signed annotated tag:

```sh
git tag -s vX.Y.Z -m "vX.Y.Z"
git verify-tag vX.Y.Z
```

Before pushing any tag, confirm no signer-authentication incident is active under [the Security Policy signer-incident procedure](../SECURITY.md#public-cryptanalysis-and-release-signing-trust); if triage determines the active signer can no longer authenticate releases, stop here — do **not** push the tag — and follow the suspension procedure below. Otherwise, push the signed tag:

```sh
git push origin vX.Y.Z
```

Do not force-update a release tag. If a tag is wrong, document the mistake and
cut a new tag.

## 11. Release Validation

After pushing the tag, wait for the tag-triggered Release Validation workflow — **unless a signer-authentication incident triggers under [the Security Policy](../SECURITY.md#public-cryptanalysis-and-release-signing-trust)**, in which case do **not** wait for automatic publication (the workflow verifies against the pinned `.github/allowed_signers` catalogue and can still reach `gh release create` even after the signer's authentication guarantee has failed). When that suspension trigger fires for an affected tag already pushed:

1. Immediately disable the `Release Validation` workflow (`gh workflow disable release.yml`); disabling prevents new runs but leaves already-queued or in-progress runs active.
2. Enumerate **all pages** of workflow runs (`gh api --paginate 'repos/the-sarge/cpace/actions/workflows/release.yml/runs?per_page=100'`) rather than a truncated `gh run list` default, filter the returned metadata for every affected tag (matching `head_branch` / tag ref), and cancel every affected nonterminal run (`gh run cancel <run-id>`). Treat any failed or incomplete API listing as **unresolved containment** until a complete paginated enumeration succeeds.
3. Wait until every affected run reaches a terminal state (`cancelled` or `completed`), record all affected run IDs in the incident record, and **exclude them from recovery reruns** (GitHub reruns reuse the original commit and ref).
4. Because `.github/workflows/release.yml` passes assets to `gh release create` (which creates a draft release, uploads assets, and publishes in separate requests), check for both **draft** and **published** releases after every affected run reaches a terminal state using credentials with draft-release visibility (push/write access). Do not rely on `gh release view` alone to confirm absence (its concurrent published/draft lookup can mask a draft-lookup failure with a published-not-found error); instead, run a complete paginated release listing (`gh api --paginate 'repos/the-sarge/cpace/releases?per_page=100'`) and inspect every entry matching `tag_name == "vX.Y.Z"` and its `draft` field:
   - **Draft release present (`draft: true`):** record the affected draft ID/URL in the incident record and **exclude the draft and any partially uploaded assets from publication or reuse** (do not publish or repurpose an affected draft during recovery).
   - **Published release present (`draft: false`):** route immediately through [Security Policy incident triage](../SECURITY.md#public-cryptanalysis-and-release-signing-trust) (suspension, advisory, and corroboration guidance).
   - **Confirmed absent:** record that no GitHub Release exists for the affected tag **only** after a complete, error-free paginated listing with draft-visible credentials returns zero matching entries across all pages.
   - **Failed or inconclusive lookup** (for example, any API/network/pagination error or credentials lacking draft-release visibility): treat release containment as **unresolved** until a complete draft-visible paginated listing succeeds.
   Resume tag pushes and release publication only through an authenticated release path restored under ADR-0007.

Under normal (non-incident) publication, Release Validation must pass:

- `Verify Signed Tag`
- `Check`
- `Race`
- `Govulncheck`
- `Gosec` with SARIF upload
- `SBOM` generation, CycloneDX 1.5 validation, and checksum calculation
- `SBOM Attestation` with a GitHub/Sigstore bundle
- `Release` note extraction, asset preparation, and publishing on tag pushes

Confirm Code Scanning has no unexpected open alerts after SARIF ingestion. For rehearsals, `workflow_dispatch` must target a signed tag ref and must exercise verification, SBOM generation, attestation, release-note extraction, and asset preparation without publishing a GitHub Release; branch dispatches should fail with the workflow's unsupported-ref explanation.

## 12. Publish Release

Under normal (non-incident) publication, the Release Validation workflow creates the GitHub release on publishing-eligible tag pushes and fails closed if a release for that tag already exists, so manual repair can happen without in-place asset replacement. (If a signer-authentication incident triggered during steps 10–11, follow the suspension and [Security Policy triage](../SECURITY.md#public-cryptanalysis-and-release-signing-trust) procedure above rather than publishing through the affected signer.) Verify the published notes state:

- whether the release is production-ready;
- the supported CPace draft, suite, and mode;
- whether Go API, protocol behavior, dependencies, or release evidence changed;
- validation workflow run URL;
- signed-tag verification expectation and a link to
  `docs/release-verification.md`;
- SBOM asset name `cpace-<tag>.cdx.json`, SBOM SHA-256 checksum, and Sigstore bundle asset name `cpace-<tag>.cdx.json.sigstore.json`;
- SLSA Build Level 3 provenance deferral for v1.0.0, if the release notes discuss supply-chain artifact scope;
- remaining blockers, if any.

Keep tags in the `v0.x` range until independent review is complete and the
release bar in `docs/security-assessment.md` is satisfied.

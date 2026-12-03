# Security Policy

Report security issues privately before opening a public issue. Email
`the-sarge@the-sarge.com`, or use GitHub private vulnerability reporting for
`the-sarge/cpace` if it is enabled.

Do not include vulnerability details, suspected secret leaks, private exploit
paths, or embargoed findings in public issues or pull requests. Public issues
are appropriate for non-sensitive bugs, documentation gaps, external review
questions, and release-readiness tracking.

## Implementation Status

This repository is an unaudited implementation of an active Internet-Draft:
`draft-irtf-cfrg-cpace-21`, published April 23, 2026. Do not describe it as
production-ready until independent cryptographic review is complete.

## Coordinated Vulnerability Disclosure

The project follows coordinated vulnerability disclosure for confirmed or
suspected vulnerabilities.

Expected response timeline:

- Acknowledge private vulnerability reports within 7 calendar days.
- Provide initial triage or status within 14 calendar days.
- Provide status updates at least every 30 calendar days while a confirmed
  issue remains unresolved.
- Coordinate public disclosure timing with the reporter.
- Aim to publish a fix, mitigation, advisory, or documented rationale within 90
  calendar days for confirmed vulnerabilities, unless active exploitation,
  report complexity, or reviewer coordination requires a different timeline.

Reports should include the affected version or commit, reproduction steps or
proof-of-concept details when safe to share privately, expected impact, and any
requested embargo or coordination constraints.

### Public Cryptanalysis And Release-Signing Trust

Private reporting above remains the required route for sensitive, unpatched, or embargoed vulnerabilities. Credible **public** cryptanalytic advances affecting this repository's primitives (such as Ristretto255/Edwards25519 or `SHA-512`) also trigger immediate maintainer triage under this security-response process regardless of whether a replacement suite or protocol is ready — covering affected `v0.x` prereleases, public security advisories, deprecation notices, and updated integration warnings.

Because all seven entries in `.github/allowed_signers` currently use `ssh-ed25519` — used by `.github/workflows/release.yml` for `git verify-tag`, pinned/enforced as an exact catalogue by the Release policy checker (`tools/releasepolicy/policy.go` `expectedSigners` and `tools/releasepolicy/main.go` `checkAllowedSigners`), and installed by consumers from an independently authenticated release-signer catalogue cross-checked against the maintainer's public GitHub SSH keys for comparison ([`docs/release-verification.md#verify-a-release-tag`](docs/release-verification.md#verify-a-release-tag)) — if credible adverse evidence affects Ed25519 and undermines signature authentication, maintainer triage must additionally: (1) **immediately suspend tag pushes and release publication** that depend on an affected signer once triage determines its signatures can no longer authenticate releases — including stopping publication for affected tags already pushed (following `docs/release-checklist.md` §§10–12 to disable `release.yml`, enumerate all workflow-run pages, cancel affected nonterminal runs, confirm terminal states, exclude affected run IDs from reruns, and check for already-created GitHub Releases), even when `git verify-tag` still reports a good signature against the pinned catalogue — while routine maintenance work may continue during the publication suspension and publication resumes only through an authenticated release path restored under ADR-0007; (2) assess how downstream consumers can authenticate security advisories as well as **both already-published and future release tags**, publishing updated consumer guidance (aligned with [`docs/release-verification.md#verify-a-release-tag`](docs/release-verification.md#verify-a-release-tag)) identifying which release identities independently trusted records can corroborate (noting that an SBOM attestation attests facts about the SBOM subject rather than replacing canonical signed-tag verification) and directing consumers to suspend reliance on affected signatures — even when a good signature verifies from an expected authorized key — until they can independently authenticate recovery guidance and establish trust in both any replacement signer set and the specific release identity (keeping suspension in effect when independent verification is unavailable or when a notice is authenticated solely through an affected key or record); (3) assess whether the reported weakness also affects **Git SSH authentication** (given the key overlap with the maintainer's GitHub SSH keys), and if so revoke affected authentication keys, assess which repository-hosted records remain trustworthy under the applicable permissions and branch/tag protections, and publish suspension or recovery guidance through an **independently authenticated channel**; and (4) coordinate any future signer rotation across `.github/allowed_signers` and the Release policy checker catalogue, gating any change to an accepted ADR-0007 requirement through the ADR process.

## Secrets And Credentials

Project secrets and credentials must not be committed to the repository,
included in public issues or pull requests, pasted into logs, or stored in
plain text project files.

Storage guidelines:

- Store project automation secrets only in GitHub Actions secrets, GitHub
  environment secrets, or another maintainer-approved secret manager.
- Prefer short-lived credentials and OIDC-based federation over long-lived
  static tokens when a workflow or integration supports it.
- Keep local maintainer credentials outside the repository, protected by the
  operating system keychain, SSH agent, password manager, or equivalent local
  secret store.
- Do not add secrets to examples, tests, fixtures, fuzz corpora, release
  artifacts, or documentation.

Access guidelines:

- Grant access only to maintainers or automation that need the credential for a
  documented project purpose.
- Scope tokens to the minimum repository, permission, and lifetime that the task
  supports.
- Review workflow permissions before adding any credential use. Workflows should
  keep least-privilege `permissions:` blocks and avoid persisting checkout
  credentials unless a job explicitly needs write access.
- Public pull requests from forks must not receive project secrets.

Rotation guidelines:

- Rotate any credential immediately if it is suspected to be exposed,
  over-broad, unused, or no longer controlled by an active maintainer.
- Rotate long-lived project credentials at least annually when they cannot be
  replaced by short-lived or federated credentials.
- Revoke credentials promptly when a maintainer or integration no longer needs
  access.
- If a secret is exposed, revoke and replace it before publishing details, then
  assess whether a private vulnerability report or security advisory is needed.

## Supported Versions

No production-ready version is supported yet. Until the release bar in
`docs/security-assessment.md` is satisfied, tags must remain in the `v0.x`
range and should be treated as draft implementation snapshots.

Release support scope and duration:

- `v0.x` prereleases are supported only for security reporting, vulnerability
  triage, and best-effort fixes for the latest published prerelease.
- Older `v0.x` prereleases are superseded when a newer prerelease is published;
  security updates for an older `v0.x` prerelease end when the newer prerelease
  is published.
- No `v0.x` prerelease has a guaranteed maintenance duration or production
  support window.
- A production-ready support policy will be defined before any `v1.0.0`
  release or production-readiness claim.

## Security Finding Thresholds

Policies for SCA findings, SAST findings, malicious dependencies, pre-release
security gates, and VEX records are documented in `docs/security-gates.md` and
`docs/vex.md`.

## Release Readiness

Before any production-readiness claim, a superseding accepted ADR must lift the accepted [ADR-0011](docs/adr/0011-post-256bit-ecc-roadmap.md) roadmap hold, and the project must satisfy the complete [Release Bar](docs/security-assessment.md#release-bar), including long fuzzing, dependency review, security/spec documentation audit, external review of package-owned framing/profile choices, and independent cryptographic review. Dependency, fuzz, and security/spec audit evidence is recorded in `docs/dependency-review.md`, `docs/fuzz-evidence.md`, and `docs/security-spec-audit.md`; remaining work is tracked in `docs/project-plan.md`.

Supported scope for the initial implementation:

- `CPACE-RISTR255-SHA512`
- initiator-responder mode
- mandatory explicit key confirmation

Unsupported scope:

- symmetric mode
- draft revisions other than draft-21
- ciphersuites other than Ristretto255 with SHA-512

Outer protocol negotiation, downgrade protection, and application channel
binding are application responsibilities. See `docs/integration-guidance.md`
for integration guidance.

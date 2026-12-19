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

All three release-signing keys in `.github/allowed_signers` use `ssh-ed25519`, and they overlap the maintainer's GitHub SSH keys. If credible adverse evidence affects Ed25519 and undermines signature authentication, maintainer triage must also:

1. **Suspend publication.** Once triage determines that a signer's signatures can no longer authenticate releases, immediately suspend tag pushes and release publication that depend on that signer, even when `git verify-tag` still reports a good signature. Follow sections 10–12 of the release checklist. For affected tags already pushed, use the containment steps in [section 11](docs/release-checklist.md#11-release-validation). Routine maintenance may continue. Publication resumes only through an authenticated release path restored under [ADR-0007](docs/adr/0007-release-supply-chain-artifacts.md).
2. **Guide consumers.** Assess how consumers can authenticate security advisories and both published and future release tags. Publish updated guidance, aligned with [Verify a release tag](docs/release-verification.md#verify-a-release-tag), that:
   - identifies which release identities independently trusted records can corroborate. An SBOM attestation establishes facts about the SBOM and does not replace signed-tag verification.
   - tells consumers to suspend reliance on affected signatures, even good signatures from an expected key, until they can independently authenticate the recovery guidance and establish trust in both any replacement signer set and the specific release identity.
   - says whether the signer records in DNS can still be relied on. They cannot if the domain registration or DNS hosting may be compromised, or if the weakness also affects the domain's DNSSEC signatures, which use ECDSA P-256.
   - keeps the suspension in effect when independent verification is unavailable, or when a notice is authenticated solely through an affected key or record.
3. **Protect Git access.** Assess whether the weakness also affects Git SSH authentication. If it does, revoke affected authentication keys, assess which repository-hosted records remain trustworthy under the applicable permissions and branch/tag protections, and publish suspension or recovery guidance through an independently authenticated channel.
4. **Coordinate any signer rotation.** If signers are rotated, change `.github/allowed_signers` together with the exact catalogue that the Release policy checker enforces (`expectedSigners` in `tools/releasepolicy/policy.go`). Follow the signer-change steps under [Secrets And Credentials](#secrets-and-credentials) for the other published copies. Any change to an accepted ADR-0007 requirement goes through the ADR process.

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
- When release-signing keys change for any reason, update every published copy of the list, not only the repository's:
  - Change `.github/allowed_signers` and `expectedSigners` in `tools/releasepolicy/policy.go` together.
  - Add each new key to the maintainer's GitHub account before adding it to DNS. The [consumer setup](docs/release-verification.md#set-up-the-verifier) rejects a list containing a key that is not on that account.
  - Update the [release verification guide](docs/release-verification.md#get-the-trusted-signer-file) wherever it states the number of keys. Its commands accept only Ed25519 keys, so change them before publishing a record for any other key type.
  - Update the TXT records at `_cpace-signers.the-sarge.com` before publishing a release signed by a new key, and delete the records of removed keys. Use one record per key in the exact form `v=cpace1 ssh-ed25519 <base64 key>`; one malformed record makes the guide's commands reject the whole list.
- If the domain registration or DNS hosting for `the-sarge.com` may be compromised, tell consumers not to rely on the signer records until control is restored and the records have been checked against `.github/allowed_signers`.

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

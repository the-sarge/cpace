# Contributing

This repository is an auditable draft implementation of
`draft-irtf-cfrg-cpace-21` for `CPACE-RISTR255-SHA512`. It has not had
independent cryptographic review and is not production-ready.

## Security Issues

Do not open a public issue for a vulnerability, suspected secret leak, private
exploit path, or embargoed finding. Follow `SECURITY.md` and report privately
by email or GitHub private vulnerability reporting.

Public issues are appropriate for non-sensitive bugs, documentation gaps,
external review questions, and release-readiness tracking.

## Contribution Scope

Current work focuses on `v0.x` maintenance under the [ADR-0011 roadmap hold](docs/adr/0011-post-256bit-ecc-roadmap.md). The public API and package profile remain frozen. Unless an accepted ADR explicitly authorizes the specific change, a review finding must establish the need for it and the maintainer must explicitly decide to reopen the policy first. Before proposing API, wire-format, protocol, dependency, or fuzz-harness changes, explain which release-readiness gap or review finding the change addresses.

Useful contributions include:

- documentation fixes that improve integration clarity;
- review findings against `docs/external-review-handoff.md`;
- tests or evidence that support the existing draft-21 profile;
- CI, dependency, or release-process fixes that preserve the repository's
  least-privilege and signed-release policy.

## Pull Requests

Keep pull requests narrow. A release-readiness PR should include:

- the gap or finding being closed;
- the exact commit, command, workflow, or review artifact used as evidence;
- residual risk or follow-up that remains;
- documentation updates when release posture changes.

Every commit must certify the Developer Certificate of Origin in `DCO` with a
`Signed-off-by` trailer. Use:

```sh
git commit -s
```

If you already made the latest commit, amend it with:

```sh
git commit --amend --no-edit -s
```

For a multi-commit PR, every commit needs its own signoff. GitHub web-based
commits are configured to add signoffs automatically.

Before running local validation, install Task and the other tools listed in the [README development section](README.md#development). `task check` needs more tools than `task quick`.

Run the appropriate local validation before opening a PR:

```sh
task docs:check
task quick
task check
```

For release-oriented changes, also follow `docs/ci-policy.md` and record
evidence in the relevant docs.

## Code Conventions

Follow `docs/code-conventions.md` for repository-wide Go naming, test diagnostics and helper roles, panic prefixes, shell strictness, and validation-tool package documentation.

## Tests For Major Changes

Major changes should add or update automated tests for the affected behavior.
This includes changes to the public API, protocol flow, parser/framing logic,
context or identity binding, key derivation, session lifecycle, dependencies,
toolchain, CI/release process, fuzz harnesses, and security-relevant
documentation claims.

If a major change cannot be covered directly by an automated test, the pull
request must explain why and include the substitute evidence used for review,
such as a workflow run, command transcript, fuzz result, or external review
artifact.

## Review Expectations

Treat CPace behavior, binary framing, context/identity binding, randomness,
memory handling, and release evidence as security-relevant. If a change affects
protocol behavior, parser/framing behavior, dependencies, toolchain, fuzz
harnesses, or package-profile docs, assume the release evidence needs to be
refreshed before any production-readiness claim.

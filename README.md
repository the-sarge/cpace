# CPace for Go

[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/the-sarge/cpace/badge)](https://scorecard.dev/viewer/?uri=github.com/the-sarge/cpace)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/12767/badge)](https://www.bestpractices.dev/projects/12767)

This repository implements `draft-irtf-cfrg-cpace-21` for the
`CPACE-RISTR255-SHA512` suite only.

Status: auditable draft implementation. This code has not had independent
cryptographic review and is not production-ready.

Cryptographic boundary: `CPACE-RISTR255-SHA512` is a classical 256-bit elliptic-curve PAKE built on Ristretto255 (the prime-order group over Edwards25519 of order `L = 2^252 + 27742317777372353535851937790883648493`, approximately `2^252` elements). It is not post-quantum and does not meet CNSA 1.0/2.0 requirements. See [docs/threat-model.md](docs/threat-model.md), [docs/security-assessment.md](docs/security-assessment.md), and [docs/integration-guidance.md](docs/integration-guidance.md) for the group assumptions, ECDLP failure modes, and outer hybrid-transport conditions.

Current work is routine `v0.x` maintenance under the accepted [ADR-0011](docs/adr/0011-post-256bit-ecc-roadmap.md) roadmap hold, not new policy design or `v1.0.0` release preparation. The public API and package-profile choices remain frozen unless a review finding or accepted ADR reopens a decision. ADR-0008 records the public-lifecycle thaw that shipped `Initiator.Close` and `Responder.Close`; ADR-0009 records the Caller input replacement that shipped role-local `Input` in v0.1.3. Those implementation authorizations are complete, and all unrelated public-surface and package-profile choices remain frozen. Before any production-readiness claim, both the ADR-0011 hold and the release bar in `docs/security-assessment.md` must be satisfied.

The public API exposes only an initiator-responder flow with mandatory explicit
key confirmation:

1. `Start` returns initiator state and message A.
2. `Respond` consumes message A and returns responder state and message B.
3. `Initiator.Finish` verifies message B and returns message C plus `Session`.
4. `Responder.Finish` verifies message C and returns `Session`.

`Respond` returning success is not authentication. Only successful
`Initiator.Finish` and `Responder.Finish` calls return authenticated sessions.
Treat message B as an unauthenticated protocol message until the finish calls
complete.

This module is a package-specific `cpace-go` profile over draft-21. It builds CI internally from the draft version, suite, protocol roles, caller-provided party identities, and caller context. It also owns its binary wire framing; applications should treat message bytes as opaque and versioned by this module. The current wire format prefix byte is `0xc1`.

Callers provide role-local `Input`. The initiator calls `Start` with `SelfID` set to the initiator identity and `PeerID` set to the responder identity; the responder calls `Respond` with `SelfID` set to the responder identity and `PeerID` set to the initiator identity. `Password`, `Context`, and `SessionID` are shared session values that both sides supply identically; `LocalAssociatedData` is each side's local associated data and may differ. Do not use only globally hardcoded role labels such as `"client"` and `"server"` for all users or deployments. Bind stable, application-meaningful party identities into `SelfID` and `PeerID`.

Provide a fresh, non-secret `SessionID` agreed by both parties for every
session. Empty session IDs are rejected by default because they weaken replay
and transcript separation properties; that failure wraps both `ErrInvalidInput`
and `ErrEmptySessionID`. `AllowEmptySessionID` exists only for draft-21
compatibility tests or deliberately compatible profiles that accept the weaker
empty-sid behavior. If an outer protocol negotiates PAKE versions, ciphersuites,
or whether CPace is used at all, that negotiation needs its own downgrade
protection; this package does not authenticate negotiation it never sees. See
`docs/integration-guidance.md` for outer negotiation and downgrade-protection
guidance.

`Initiator.Finish` and `Responder.Finish` are single-use calls. Passing a malformed message or a message that fails confirmation consumes the state and requires restarting the exchange. If an exchange might be abandoned after successful `Start` or `Respond`, call `Initiator.Close` or `Responder.Close` to release local single-use state secrets; it is safe to `defer` that close immediately after construction. `Close` after `Finish` is a no-op, and constructed value copies share the same terminal state.

`Session.TranscriptID` is the draft `CPaceSidOutput` for the confirmed CPace
transcript, not a complete channel binding for outer protocol negotiation.
`Session.Export` derives deterministic, domain-separated application key material from the confirmed ISK. It is not a source of fresh randomness; use specific labels and contexts for each exported key purpose. `Session.Close` performs best-effort cleanup of the session key material and makes future `Export` calls fail with `ErrSessionClosed`; non-secret metadata accessors remain available after close. `Session.PeerAssociatedData` returns the exact peer local associated data bound into the confirmed exchange. `Session.PeerID` returns the caller-configured peer identity that was bound into CI and confirmed by the exchange; it is not parsed from peer-controlled wire data.

Scalar randomness is always drawn from Go's `crypto/rand.Reader`. Callers do
not provide randomness to `Start` or `Respond`.

Input and wire fields have package-owned per-field caps: passwords and party IDs are limited to 4 KiB, context and session IDs to 1 KiB, and local associated data to 64 KiB. Valid package-owned message shapes are governed by those per-field caps and exact public-share/tag lengths; malformed framed inputs also hit a 128 KiB aggregate decoder backstop before field parsing proceeds. Local associated data should bind protocol context, not carry large payloads; represent large external artifacts with a digest, Merkle root, exporter, or other fixed-size commitment.

## Validation

Install the repository-pinned Task 3.53.1 with `scripts/go-tool.sh install task` using Go 1.27.4, and put `$(go env GOPATH)/bin` (or your configured `GOBIN`) on `PATH`. Confirm the selected tools with `go version` and `task --version`.

This repository uses `Taskfile.yml` as the local validation facade:

```sh
task quick
task check
task check:changed
task lint:golangci
task docs:check
task bench
FUZZTIME=30s PARALLEL=2 task fuzz
FUZZ_RACE=0 GOMAXPROCS=4 FUZZ_TEST_PARALLEL=2 FUZZTIME=8m PARALLEL=2 task fuzz
```

`task quick` and `task check` require the normal Go/tooling prerequisites plus `jq` for fuzz-registry validation; the full gate also runs release-helper smoke tests that validate CycloneDX SBOM JSON. `task lint:golangci` runs the curated `golangci-lint` analyzer set over the root module and is the single owner of `gosec`, `staticcheck`, and `go vet` coverage there; `task lint` and therefore `task check` now run it. `.golangci.yml` is a verbatim copy of the portfolio Go lint standard v1.0.0 and is not edited here; `task lint:config-check` pins it by sha256 and `task lint` (and therefore `task check`) fails on drift. `govulncheck` stays a separate lane because it queries the Go vulnerability database rather than analysing source, and the nested `tools/releasepolicy` and `tools/evidencebaseline` modules keep their own `go vet` plus Staticcheck lanes because they are outside the root `golangci-lint` run.

The fuzz-target registry lives in `.github/fuzz-targets.json` and records each target function, package, and OSS-Fuzz-compatible binary name; `go test ./...` includes a drift check that keeps it in sync with defined fuzz functions and `ossfuzz/build.sh`. GitHub-hosted pull-request CI is intentionally light because it runs untrusted fork code: every PR sets up Go, runs the release policy checker and its module tests, and runs `go vet` and Staticcheck for `tools/releasepolicy`; code changes also run `go test ./...` and the evidence baseline validator, while ordinary Markdown-only PRs skip root-module tests and other non-documentation checks unless evidence-document changes require evidence baseline validation. The required `SAST Gate` runs the curated `golangci-lint` set on every PR and uploads its SARIF to Code Scanning. Scheduled hosted lanes run `govulncheck` and a 5-minute-per-target fuzz regression pass as background signal. Run the full local gate, longer maintainer-machine fuzzing, and the vulnerability scan locally before release-oriented changes. The default fuzz lane keeps the race detector on for smoke runs; use `FUZZ_RACE=0` for longer campaigns after `task check` has already covered race-instrumented tests. See `docs/ci-policy.md` for the hosted and self-hosted runner threat model.

Release-readiness work should record exact evidence: commit SHA, command or
workflow, duration for fuzzing, target count, and residual risks. Dependency
review evidence lives in `docs/dependency-review.md`; fuzz campaign evidence
lives in `docs/fuzz-evidence.md`; security/spec audit evidence lives in
`docs/security-spec-audit.md`; Capslock capability-analysis evidence lives in
`docs/capslock-report.md`; local benchmark guidance lives in
`docs/performance.md`. External reviewer scope and review questions are
summarized in `docs/external-review-handoff.md`; security boundaries are
summarized in `docs/threat-model.md`. Downstream release verification
instructions live in `docs/release-verification.md`. Project governance,
security-gate, and VEX policies live in `docs/governance.md`,
`docs/security-gates.md`, and `docs/vex.md`.

Current pinned evidence baselines and freshness caveats are indexed in `docs/evidence-baseline.md`.

```go
initiator, msgA, err := cpace.Start(initCfg)
defer initiator.Close()
responder, msgB, err := cpace.Respond(respCfg, msgA)
defer responder.Close()
msgC, initSession, err := initiator.Finish(msgB)
defer initSession.Close()
respSession, err := responder.Finish(msgC)
defer respSession.Close()
key, err := initSession.Export([]byte("application key"), nil, 32)
```

Release policy: keep tags in the `v0.x` range until independent review is
complete and the release bar in `docs/security-assessment.md` is satisfied.
Use `docs/release-checklist.md` for future release candidates. See
`CONTRIBUTING.md` before opening public issues or pull requests; commits must
include DCO signoffs.

Roadmap hold: accepted [docs/adr/0011-post-256bit-ecc-roadmap.md](docs/adr/0011-post-256bit-ecc-roadmap.md) holds this module in `v0.x` prerelease on single-suite `CPACE-RISTR255-SHA512` and pauses `v1.0.0`, proactive external-review outreach (#29-#31), and independent audit commissioning (#32) until a superseding accepted ADR lifts the hold and resumes those paused activities under its re-entry triggers; routine non-production `v0.x` maintenance prereleases remain permitted using `docs/release-checklist.md` and the applicable exact-candidate evidence process.

## License

BSD-3-Clause. See `LICENSE`.

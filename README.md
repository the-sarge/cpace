# CPace for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/the-sarge/cpace.svg)](https://pkg.go.dev/github.com/the-sarge/cpace)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/the-sarge/cpace/badge)](https://scorecard.dev/viewer/?uri=github.com/the-sarge/cpace)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/12767/badge)](https://www.bestpractices.dev/projects/12767)

CPace is a balanced password-authenticated key exchange (PAKE). Two parties who share a password can authenticate each other and establish a session key over an untrusted channel without sending the password.

This Go implementation uses Ristretto255 and SHA-512 (`CPACE-RISTR255-SHA512`) and follows [draft-irtf-cfrg-cpace-21](https://www.ietf.org/archive/id/draft-irtf-cfrg-cpace-21.html). The [protocol tests](vectors_test.go) check the CPace core against the draft's [published test vectors](https://www.ietf.org/archive/id/draft-irtf-cfrg-cpace-21.html#appendix-B.3).

> **Not production-ready.** This is an auditable `v0.x` draft implementation without an independent cryptographic review. It is currently held in `v0.x` prerelease on single-suite `CPACE-RISTR255-SHA512` under [ADR-0011](docs/adr/0011-post-256bit-ecc-roadmap.md); the public API and package profile are frozen, and `v1.0.0` / audit commissioning are paused.

## Install

This checkout requires Go 1.27 or later. Run `go get` inside your Go module:

```sh
go get github.com/the-sarge/cpace
```

An unversioned `go get` can select a published `v0.x` prerelease tag (such as `v0.1.3`, which targets Go 1.26+ and predates unreleased `main` changes like the #308 key-confirmation reflection hardening in [CHANGELOG.md](CHANGELOG.md)). To try the Quickstart standalone, run `go mod init example.com/cpace-demo` in an empty directory, run `go get github.com/the-sarge/cpace`, save the example as `main.go`, and run `go run .`.

## Quickstart

This example runs both roles in one process, so it can check both `Finish` results directly. When the peers run separately, each sees only its own result.

Both sides supply the same `Password`, `Context`, and fresh, non-secret `SessionID` (agreed on out of band between separate peers), while setting `SelfID` and `PeerID` from their own perspective:

```go
package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"log"

	"github.com/the-sarge/cpace"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	password := []byte("correct horse battery staple")
	ctx := []byte("example-app/v1")
	sessionID := []byte(rand.Text()) // fresh, non-secret ID per exchange; separate peers must agree on this value

	// 1. Initiator starts the exchange and sends msgA to the responder.
	initiator, msgA, err := cpace.Start(cpace.Input{
		Password:            password,
		SelfID:              []byte("alice@example.com"),
		PeerID:              []byte("bob@example.com"),
		Context:             ctx,
		SessionID:           sessionID,
		LocalAssociatedData: []byte("initiator-hello"),
	})
	if err != nil {
		return err
	}
	defer initiator.Close()

	// 2. Responder consumes msgA and sends msgB.
	// A nil error from Respond does NOT authenticate the initiator yet.
	responder, msgB, err := cpace.Respond(cpace.Input{
		Password:            password,
		SelfID:              []byte("bob@example.com"),
		PeerID:              []byte("alice@example.com"),
		Context:             ctx,
		SessionID:           sessionID,
		LocalAssociatedData: []byte("responder-hello"),
	}, msgA)
	if err != nil {
		return err
	}
	defer responder.Close()

	// 3. Initiator verifies msgB, receives its authenticated session, and sends msgC.
	msgC, initSession, err := initiator.Finish(msgB)
	if err != nil {
		return err
	}
	defer initSession.Close()

	// 4. Responder verifies msgC and receives its authenticated session.
	respSession, err := responder.Finish(msgC)
	if err != nil {
		return err
	}
	defer respSession.Close()

	initKey, err := initSession.Export([]byte("application key"), nil, 32)
	if err != nil {
		return err
	}
	respKey, err := respSession.Export([]byte("application key"), nil, 32)
	if err != nil {
		return err
	}
	fmt.Println("keys match:", bytes.Equal(initKey, respKey))
	return nil
}
```

## Protocol flow

The API only exposes a three-message initiator-responder flow with mandatory explicit key confirmation:

```text
Initiator                                   Responder
    │                                           │
    │  Start(initInput) ─────── msgA ─────────▶ │
    │                                           │  Respond(respInput, msgA)
    │  ◀─────────────────────── msgB ────────── │  (initiator not yet authenticated)
    │  initiator.Finish(msgB)                   │
    │  (verifies B → initSession + msgC)        │
    │  ──────────────────────── msgC ─────────▶ │  responder.Finish(msgC)
    │                                           │  (verifies C → respSession)
```

`Respond` generates message B without authenticating the initiator. `Initiator.Finish` verifies B and returns the initiator's authenticated `Session` and message C. The initiator must send C to the responder. `Responder.Finish` verifies C and returns the responder's authenticated `Session`.

Treat the exchange as complete only when both `Finish` calls succeed. Sending C does not tell the initiator whether the responder finished successfully. If you need evidence that the responder accepted the connection, see [Exchange completion](docs/integration-guidance.md#exchange-completion).

This module implements a package-specific `cpace-go` profile over `draft-irtf-cfrg-cpace-21`. It constructs `CI` internally from the draft version, suite, protocol roles, party identities, and caller context, and owns its own binary wire framing (current prefix byte `0xc1`). Treat message bytes as opaque and versioned by this package. `Start` and `Respond` draw scalar randomness from `crypto/rand.Reader` and expose no per-call randomness parameter.

## Integration notes

### Identities and session inputs

Callers pass a role-local `Input`. `Start` treats `SelfID` as the initiator and `PeerID` as the responder; `Respond` treats `SelfID` as the responder and `PeerID` as the initiator. Bind stable, application-meaningful party identities into `SelfID` and `PeerID` — don't just hardcode `"client"` and `"server"` across all users or deployments.

`Password`, `Context`, and `SessionID` must match identically on both sides. `LocalAssociatedData` is per-side, transmitted in cleartext inside messages A and B, and may intentionally differ. Key confirmation proves both sides saw the exact bytes sent, not that those bytes match what an application expected: if you bind an outer commitment into `LocalAssociatedData`, compare `Session.PeerAssociatedData()` against the expected value and reject any mismatch before accepting the session.

Provide a fresh, non-secret `SessionID` agreed on by both parties for every exchange. Empty session IDs are rejected by default (wrapping both `ErrInvalidInput` and `ErrEmptySessionID`) because they weaken replay and transcript separation. `AllowEmptySessionID` exists only for draft-21 compatibility tests or profiles that deliberately accept that weaker behavior.

If an outer protocol negotiates PAKE versions, ciphersuites, or whether CPace runs at all, that negotiation needs its own downgrade protection — this package cannot authenticate negotiation it never sees. See [docs/integration-guidance.md](docs/integration-guidance.md) for outer negotiation and downgrade guidance.

### State and session lifecycle

`Initiator` and `Responder` are single-use. `Finish` consumes the state on both success and failure (including malformed messages or failed key confirmation), so any failure requires starting a fresh exchange. If your function owns the exchange, defer `initiator.Close()` or `responder.Close()` after a successful `Start` or `Respond` to release secrets if the exchange is abandoned. `Close` after `Finish` is a no-op, and value copies share the same terminal state.

Close each `Session` separately. If you use the session locally, defer `session.Close()` after a successful `Finish`. If you return it to a caller, [transfer ownership](docs/integration-guidance.md#session-lifecycle) with the session still open and close it on any error before transfer.

Once confirmed, a `Session` provides:

- `Export(label, context, length)` — derives deterministic, domain-separated key material from the confirmed ISK via HKDF-SHA512. It is not a source of fresh randomness; use distinct labels and contexts for each key purpose.
- `TranscriptID()` — returns the draft `CPaceSidOutput` for the confirmed CPace transcript; by itself it is not a complete channel binding for outer protocol negotiation (see [docs/integration-guidance.md](docs/integration-guidance.md)).
- `PeerAssociatedData()` — returns the peer's cleartext `LocalAssociatedData` bound into the confirmed exchange (compare against expected commitments yourself before accepting the session).
- `PeerID()` — returns the caller-configured peer identity bound into `CI` (copied from `Input`, never parsed from wire bytes).
- `Close()` — performs best-effort cleanup of session key material and causes future `Export` calls to fail with `ErrSessionClosed`. Non-secret metadata accessors stay readable after close.

### Input and wire limits

The package enforces size caps on `Input` fields and framed messages:

| Field | Cap | Notes |
| --- | --- | --- |
| `Password`, `SelfID`, `PeerID` | 4 KiB | Required, non-empty |
| `Context`, `SessionID` | 1 KiB | `SessionID` required unless `AllowEmptySessionID` is set |
| `LocalAssociatedData` | 64 KiB | Sent in cleartext; carry protocol context or a digest/commitment (verify `PeerAssociatedData()`), not large payloads |
| Aggregate decoder backstop | 128 KiB | Rejects oversized malformed frames before field parsing |

## Cryptographic boundary and roadmap hold

`CPACE-RISTR255-SHA512` is a classical 256-bit elliptic-curve PAKE built on Ristretto255 — the prime-order group over Edwards25519 of order `L = 2^252 + 27742317777372353535851937790883648493` (roughly `2^252` elements). It is **not** post-quantum and does not meet CNSA 1.0/2.0 requirements. Read [docs/threat-model.md](docs/threat-model.md), [docs/security-assessment.md](docs/security-assessment.md), and [docs/integration-guidance.md](docs/integration-guidance.md) for the group assumptions, ECDLP failure modes, and outer hybrid-transport requirements.

[ADR-0011](docs/adr/0011-post-256bit-ecc-roadmap.md) holds this module in `v0.x` on a single suite. It pauses `v1.0.0`, proactive external-review outreach (#29–#31), and independent audit commissioning (#32) until a superseding accepted ADR lifts the hold. A production-readiness claim needs both that ADR and the separate [release bar](docs/security-assessment.md#release-bar). Routine non-production `v0.x` maintenance prereleases remain permitted using [docs/release-checklist.md](docs/release-checklist.md) and exact-candidate evidence rules.

## Development

Local validation runs through [Task](Taskfile.yml). Install the repository-pinned Task binary and make sure `$(go env GOPATH)/bin` (or `GOBIN`) is on `PATH`:

```sh
scripts/go-tool.sh install task
```

Common targets (`cmark` is required by `task docs:check` and any target that runs it; `jq` is required by `task quick`, `task check`, and `task fuzz`; `task check` also requires `goimports`, `ast-grep`, and `govulncheck`, overridable via `GOIMPORTS`, `AST_GREP`, and `GOVULNCHECK`; `task check:changed` inherits the prerequisites of whichever checks it selects):

```sh
task quick              # fast local tests, formatting, docs, and helper checks
task check              # full local gate (tests, race, golangci-lint, govulncheck, release/evidence checks)
task check:changed      # select checks for branch changes, staged and unstaged edits, and untracked files
task docs:check         # whitespace check and Markdown parse (no link or syntax checks)
task bench              # benchmarks with allocation metrics
FUZZTIME=30s PARALLEL=2 task fuzz
FUZZ_RACE=0 GOMAXPROCS=4 FUZZ_TEST_PARALLEL=2 FUZZTIME=8m PARALLEL=2 task fuzz
```

See [docs/ci-policy.md](docs/ci-policy.md) for analyzer ownership, hosted PR gates, and longer fuzzing guidance, and [CONTRIBUTING.md](CONTRIBUTING.md) before opening issues or PRs (all commits require DCO signoffs via `git commit -s`).

## Documentation

- **Security and design:** [Threat model](docs/threat-model.md), [Security assessment](docs/security-assessment.md), [Integration guidance](docs/integration-guidance.md), [Spec matrix](docs/spec-matrix.md), [Security policy](SECURITY.md)
- **Verification and evidence:** [Evidence baseline](docs/evidence-baseline.md), [Fuzz evidence](docs/fuzz-evidence.md), [Security/spec audit](docs/security-spec-audit.md), [Dependency review](docs/dependency-review.md), [Capslock report](docs/capslock-report.md), [Performance](docs/performance.md), [External review handoff](docs/external-review-handoff.md)
- **Releases and governance:** [Release verification](docs/release-verification.md), [Release checklist](docs/release-checklist.md), [CI policy](docs/ci-policy.md), [Governance](docs/governance.md), [Security gates](docs/security-gates.md), [VEX policy](docs/vex.md), [Contributing](CONTRIBUTING.md)

## License

BSD-3-Clause. See [LICENSE](LICENSE).

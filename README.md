# cpace

[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/the-sarge/cpace/badge)](https://scorecard.dev/viewer/?uri=github.com/the-sarge/cpace)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/12767/badge)](https://www.bestpractices.dev/projects/12767)

A Go implementation of [CPace](https://www.ietf.org/archive/id/draft-irtf-cfrg-cpace-21.html) (`draft-irtf-cfrg-cpace-21`) for the `CPACE-RISTR255-SHA512` suite — a balanced password-authenticated key exchange (PAKE) that lets two parties sharing a password establish a session key without sending the password over the wire.

> **Not production-ready.** This is an auditable `v0.x` draft implementation without an independent cryptographic review. It is currently held in `v0.x` prerelease on single-suite `CPACE-RISTR255-SHA512` under [ADR-0011](docs/adr/0011-post-256bit-ecc-roadmap.md); the public API and package profile are frozen, and `v1.0.0` / audit commissioning are paused.

## Install

Requires Go 1.27 or later.

```sh
go get github.com/the-sarge/cpace
```

## Quickstart

Both sides supply the same `Password`, `Context`, and fresh `SessionID`, while setting `SelfID` and `PeerID` from their own perspective:

```go
package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/the-sarge/cpace"
)

func main() {
	password := []byte("correct horse battery staple")
	ctx := []byte("example-app/v1")
	sessionID := []byte("session-2026-01-01-a9f3") // fresh per exchange, agreed by both sides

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
		log.Fatal(err)
	}
	defer initiator.Close()

	// 2. Responder consumes msgA and sends msgB.
	// Respond succeeding does NOT authenticate the initiator yet.
	responder, msgB, err := cpace.Respond(cpace.Input{
		Password:            password,
		SelfID:              []byte("bob@example.com"),
		PeerID:              []byte("alice@example.com"),
		Context:             ctx,
		SessionID:           sessionID,
		LocalAssociatedData: []byte("responder-hello"),
	}, msgA)
	if err != nil {
		log.Fatal(err)
	}
	defer responder.Close()

	// 3. Initiator verifies msgB, receives an authenticated session, and sends msgC.
	msgC, initSession, err := initiator.Finish(msgB)
	if err != nil {
		log.Fatal(err)
	}
	defer initSession.Close()

	// 4. Responder verifies msgC and receives the matching authenticated session.
	respSession, err := responder.Finish(msgC)
	if err != nil {
		log.Fatal(err)
	}
	defer respSession.Close()

	initKey, err := initSession.Export([]byte("application key"), nil, 32)
	if err != nil {
		log.Fatal(err)
	}
	respKey, err := respSession.Export([]byte("application key"), nil, 32)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("keys match:", bytes.Equal(initKey, respKey))
}
```

## Protocol flow

The API only exposes a three-message initiator-responder flow with mandatory explicit key confirmation:

```text
Initiator                                  Responder
    │                                          │
    │  Start(initInput) ────── msgA ─────────▶ │
    │                                          │  Respond(respInput, msgA)
    │  ◀────────────────────── msgB ────────── │  (unauthenticated!)
    │  initiator.Finish(msgB)                  │
    │  ─────────────────────── msgC ─────────▶ │  responder.Finish(msgC)
    │  (authenticated Session)                 │  (authenticated Session)
```

`Respond` returning `nil` only means message A parsed and message B was generated — it does **not** authenticate the peer. Treat message B as unauthenticated until `Initiator.Finish` and `Responder.Finish` succeed.

This module implements a package-specific `cpace-go` profile over `draft-irtf-cfrg-cpace-21`. It constructs `CI` internally from the draft version, suite, protocol roles, party identities, and caller context, and owns its own binary wire framing (current prefix byte `0xc1`). Treat message bytes as opaque and versioned by this package. Scalar randomness is always read from `crypto/rand.Reader` and is not caller-injectable.

## Integration notes

### Identities and session inputs

Callers pass a role-local `Input`. `Start` treats `SelfID` as the initiator and `PeerID` as the responder; `Respond` treats `SelfID` as the responder and `PeerID` as the initiator. Bind stable, application-meaningful party identities into `SelfID` and `PeerID` — don't just hardcode `"client"` and `"server"` across all users or deployments.

`Password`, `Context`, and `SessionID` must match identically on both sides. `LocalAssociatedData` is per-side and may differ; each side's value is bound into the confirmed transcript and exposed to the peer via `Session.PeerAssociatedData`.

Provide a fresh, non-secret `SessionID` agreed on by both parties for every exchange. Empty session IDs are rejected by default (wrapping both `ErrInvalidInput` and `ErrEmptySessionID`) because they weaken replay and transcript separation. `AllowEmptySessionID` exists only for draft-21 compatibility tests or profiles that deliberately accept that weaker behavior.

If an outer protocol negotiates PAKE versions, ciphersuites, or whether CPace runs at all, that negotiation needs its own downgrade protection — this package cannot authenticate negotiation it never sees. See [docs/integration-guidance.md](docs/integration-guidance.md) for outer negotiation and downgrade guidance.

### State and session lifecycle

`Initiator` and `Responder` are single-use. `Finish` consumes the state on both success and failure (including malformed messages or failed key confirmation), so any failure requires starting a fresh exchange. Always `defer initiator.Close()` / `defer responder.Close()` right after `Start` or `Respond` so local secrets are cleared if an exchange is abandoned; `Close` after `Finish` is a no-op, and value copies share the same terminal state.

Once confirmed, a `Session` provides:

- `Export(label, context, length)` — derives deterministic, domain-separated key material from the confirmed ISK via HKDF-SHA512. It is not a source of fresh randomness; use distinct labels and contexts for each key purpose.
- `TranscriptID()` — returns the draft `CPaceSidOutput` for the confirmed CPace transcript (not a channel binding for outer protocol negotiation).
- `PeerAssociatedData()` — returns the peer's `LocalAssociatedData` bound into the confirmed exchange.
- `PeerID()` — returns the caller-configured peer identity bound into `CI` (copied from `Input`, never parsed from wire bytes).
- `Close()` — performs best-effort cleanup of session key material and causes future `Export` calls to fail with `ErrSessionClosed`. Non-secret metadata accessors stay readable after close.

### Input and wire limits

All inputs and framed messages enforce package-owned size caps:

| Field | Cap | Notes |
| --- | --- | --- |
| `Password`, `SelfID`, `PeerID` | 4 KiB | Required, non-empty |
| `Context`, `SessionID` | 1 KiB | `SessionID` required unless `AllowEmptySessionID` is set |
| `LocalAssociatedData` | 64 KiB | Carry protocol context or a digest/commitment, not large payloads |
| Aggregate decoder backstop | 128 KiB | Rejects oversized malformed frames before field parsing |

## Cryptographic boundary and roadmap hold

`CPACE-RISTR255-SHA512` is a classical 256-bit elliptic-curve PAKE built on Ristretto255 — the prime-order group over Edwards25519 of order `L = 2^252 + 27742317777372353535851937790883648493` (roughly `2^252` elements). It is **not** post-quantum and does not meet CNSA 1.0/2.0 requirements. Read [docs/threat-model.md](docs/threat-model.md), [docs/security-assessment.md](docs/security-assessment.md), and [docs/integration-guidance.md](docs/integration-guidance.md) for the group assumptions, ECDLP failure modes, and outer hybrid-transport requirements.

Under accepted [ADR-0011](docs/adr/0011-post-256bit-ecc-roadmap.md), this module stays in `v0.x` prerelease on single-suite `CPACE-RISTR255-SHA512` while `v1.0.0`, proactive external-review outreach (#29–#31), and independent audit commissioning (#32) are paused. Both the ADR-0011 hold and the release bar in [docs/security-assessment.md](docs/security-assessment.md) must be satisfied before any production-readiness claim. Routine non-production `v0.x` maintenance prereleases remain permitted using [docs/release-checklist.md](docs/release-checklist.md) and exact-candidate evidence rules.

## Development

Local validation runs through [Task](Taskfile.yml). Install the repository-pinned Task binary and make sure `$(go env GOPATH)/bin` (or `GOBIN`) is on `PATH`:

```sh
scripts/go-tool.sh install task
```

Common targets (full validation also requires `jq` for fuzz-registry checks):

```sh
task quick              # fast local tests, formatting, docs, and helper checks
task check              # full local gate (tests, race, golangci-lint, govulncheck, release/evidence checks)
task check:changed      # run checks matching your current git diff
task docs:check         # Markdown and whitespace checks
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

# Security Assessment

Status: maintained self-assessment for an auditable draft implementation. The original assessment was reviewed against commit `2e09774f171dde8c62763d6e35a258b0fef88801` on 2026-05-08. The current evidence status is indexed in `docs/evidence-baseline.md`; `docs/security-spec-audit.md` records the latest completed exact-candidate audit at frozen `v0.1.3` source commit `1f19e278112fa037890848ed6c086addeffdca4e` under Go 1.26.5, including the Go 1.26.4 to Go 1.26.5 vector comparison.

## Cryptographic Scope

Only `CPACE-RISTR255-SHA512` from `draft-irtf-cfrg-cpace-21` is implemented.
The public API exposes initiator-responder mode only and requires explicit key
confirmation before returning a `Session`.

`CPACE-RISTR255-SHA512` is a classical 256-bit elliptic-curve PAKE. It is not post-quantum and does not satisfy CNSA 1.0/2.0 requirements. It relies on prime-order DLP and CDH hardness in Ristretto255, which is equivalent to the corresponding problems on Edwards25519/Curve25519. The group has exact order `L = 2^252 + 27742317777372353535851937790883648493` (approximately `2^252` elements).

A hypothetical ECDLP advance leaves `SHA-512`, `HMAC-SHA512`, and `HKDF-SHA512` intact as standalone assumptions but still exposes CPace-derived keys. Given the required session inputs and transcript evidence, one applicable ECDLP computation recovers a past `ISK` when `Password` is known, or tests one candidate password offline. A recovered `Password` enables later impersonation and can also compromise the same pending responder exchange while its single-use state remains live before `Finish` or `Close`. The [threat model](threat-model.md#cryptographic-assumptions-classical-256-bit-ecc) gives the exact prerequisites for each case, and the [integration guidance](integration-guidance.md#classical-256-bit-ecc-and-post-quantum-limitations) covers outer transport and credential migration. [ADR-0011](adr/0011-post-256bit-ecc-roadmap.md) records the December 2026 public statements behind the roadmap hold.

This analysis postdates the historical `1f19e27` exact-candidate self-audit (`docs/security-spec-audit.md`). `docs/evidence-baseline.md` records it for coverage in the next applicable security/spec review.

## Secret-Dependent Behavior

The implementation delegates Ristretto255 group operations and scalar field
operations to `github.com/gtank/ristretto255 v0.2.0`, which documents constant
time operation except for explicitly variable-time APIs that this module does
not call.

Password handling follows the draft generator string padding rule. For short
passwords the first SHA-512 input block length is independent of password
length, but Go slice allocation and caller-side password handling are not
constant time.

The draft recommends, but does not require, a unique session identifier. This
package rejects an empty `SessionID` by default; callers must provide a fresh,
non-secret, parties-agree-on sid for every session. `AllowEmptySessionID`
preserves draft-21 compatibility for tests or deliberate compatibility profiles,
but empty sids weaken replay and transcript separation properties. Default
empty-sid failures wrap both `ErrInvalidInput` and `ErrEmptySessionID`.

Any outer application negotiation of PAKE version, ciphersuite, protocol mode,
or whether CPace is used needs downgrade protection outside this package. The
package authenticates only the inputs it is given and has no negotiation API.

Each party supplies role-local identities: the initiator uses `SelfID=initiator, PeerID=responder`, and the responder uses `SelfID=responder, PeerID=initiator`. If one side swaps those values, the CI values differ and confirmation fails. Role labels such as `"client"` and `"server"` are not enough as global identities for all users or deployments; callers should bind stable party identities.

Scalar randomness always comes from Go's `crypto/rand.Reader`; callers cannot inject a custom random reader through the public API. Scalar sampling masks the top four bits of byte 31 (clearing bits above group size 252), parses the result as a canonical Ristretto255 scalar, and rejects the zero scalar. Masking bounds every sampled value below `2^252`, and the Ristretto255 scalar order `L = 2^252 + 27742...` is greater than `2^252`, so a masked value can never fall in `[L, 2^252)`: that interval is empty, `SetCanonicalBytes` cannot reject a masked sample, and the canonical-decode retry branch is unreachable defense-in-depth kept in the same spirit as the post-multiply neutral-element check. The only reachable retry is the all-zero masked scalar, at probability `~2^-252` per attempt with the system random reader; the zero check creates a secret-dependent loop only for that case. Sampling failure after `maxScalarTries` retries wraps `ErrRandomness`. The package implements draft §8.3 bit-masking with a defensive retry loop; using the ristretto255 library's `SetUniformBytes` plus zero rejection/retry would be an allowed draft alternative, but it consumes 64 random bytes and reduces modulo the scalar order, changing deterministic behavior and defining a different package profile.

## Memory Handling

All mutable public inputs and received message fields are copied. The implementation clears selected owned byte-slice temporaries, derived generator elements, consumed scalar state, responder state, and Session key material on a best-effort basis.

`Initiator.Finish`/`Close` and `Responder.Finish`/`Close` are terminal operations over shared constructed state. `Finish` clears the core's persistent secret on success and every consuming failure; `Close` provides deterministic cleanup when an exchange is abandoned, is idempotent and nil-safe, and spends every constructed value copy because copies share terminal state. `Session.Close` clears the Session-owned ISK, is idempotent and nil-safe while caller-fabricated zero-value Sessions remain invalid, and makes future `Export` calls fail with `ErrSessionClosed`. The Go runtime does not guarantee secure zeroization, pinning, or avoidance of copies made by the compiler or garbage collector. This package does not claim resistance to a local memory disclosure adversary.

## Key Access

Raw `K`, scalar values, and ISK are not exposed through the public API. Exported
application material is derived from the confirmed ISK using HKDF-SHA512 and is
deterministic for a given label and context; it is not fresh randomness or a
randomness pool. A session is returned only after key confirmation succeeds.
`Respond` success alone does not authenticate the peer. `Session.PeerID` returns the caller-configured peer identity bound into CI, which the confirmed exchange proves both sides agreed on; it is copied from `Input`, not parsed from peer-controlled wire data. `Session.PeerAssociatedData` returns the peer associated data exactly as bound into the confirmed transcript: confirmation proves both sides saw the same transmitted `ADa`/`ADb` values, not that those values match any local expectation, so callers that bind outer commitments into associated data must compare `PeerAssociatedData` against the value they expected the peer to bind.

## Framing

The CPace draft leaves wire encoding to applications. This implementation uses a
package-owned binary framing with explicit version, suite, and role bytes plus
draft LEB128 length-value fields. Decoders reject trailing data, wrong
version/suite/role, malformed or non-canonical LEB128, oversized fields, invalid
point lengths, and invalid tag lengths.

Size limits for valid package-owned message shapes are per-field: passwords and party IDs are capped at 4 KiB, context and session IDs at 1 KiB, and local associated data at 64 KiB. Public-share and confirmation-tag fields are decoded with exact 32-byte and 64-byte limits. Malformed framed inputs also hit a 128 KiB aggregate decoder backstop before field parsing proceeds; this is an invalid-message throttle, not a replacement for the per-field valid-message caps. Local associated data is intended to bind outer protocol context; large external artifacts should normally be represented by a digest, Merkle root, exporter, or other fixed-size commitment.

Confirmation tags intentionally remain draft-compatible. This package does not
add extra role-label inputs to the draft-21 confirmation MACs.

## Error Surface

Peer-share rejections wrap `ErrAbort`, and the public API adds one of two exported sentinels for local triage: `ErrPeerShareEncoding` for a non-canonical Ristretto255 encoding and `ErrPeerShareIdentity` for an identity-element submission. Errors from `Respond` and `Initiator.Finish` retain `invalid initiator share` / `invalid responder share` role context. Malformed wire lengths are rejected by framing as `ErrMessage` and never surface as peer-share sentinels; the internal wrong-length branch of share decoding is defensive, `ErrAbort`-wrapped, and unreachable from the wire.

The finer rejection granularity is not a secret-dependent oracle: every classification is a function only of the encoded public wire bytes, with no secret input. The only secret-adjacent branch, the post-multiply neutral-element check, is unreachable for prime-order Ristretto255 and is kept as defense-in-depth behind an `ErrAbort`-wrapped error.

Internally `scalarMultVFY` returns nil with a typed error on failure instead of draft-21's function-level neutral-element return convention. The divergence is intentional and internal-only: protocol abort behavior is unchanged and the draft's invalid-share vectors, including the neutral-element case, are still rejected. Detailed peer-share errors are for local logs and metrics; integrations must not reflect them to the remote peer before confirmation (see `docs/integration-guidance.md`).

## Dependencies

- `github.com/gtank/ristretto255 v0.2.0`
- `filippo.io/edwards25519 v1.2.0` as an indirect dependency

Dependency evidence freshness is indexed in `docs/evidence-baseline.md`. The lane-specific dependency, vulnerability, and SAST/gosec summary lives in `docs/dependency-review.md`. Refresh those through the baseline module before any stronger release claim.

## Fuzzing

Fuzz evidence freshness is indexed in `docs/evidence-baseline.md`. The lane-specific long-fuzz summary, target count, raw-log links, and historical prerelease soak notes live in `docs/fuzz-evidence.md`. Refresh those through the baseline module before any stronger release claim.

## Release Bar

Do not mark a release production-ready until:

- official draft-21 Ristretto255/SHA-512 vectors pass
- `go test ./...` and `go test -race ./...` pass
- parser and protocol fuzz targets have completed a meaningful run
- every target in the fuzz-target registry (`.github/fuzz-targets.json`, with target function, package, and OSS-Fuzz-compatible binary name) has run for more than five minutes on release hardware or the manual long-fuzz workflow after the `go test ./...` drift check has passed
- `govulncheck -test ./...`, `gosec`, and `staticcheck ./...` pass
- this assessment and `docs/spec-matrix.md` are reviewed
- no critical or high independent review findings remain
- a superseding accepted ADR lifts the [ADR-0011](adr/0011-post-256bit-ecc-roadmap.md) roadmap hold under its re-entry triggers

If draft-21 is superseded, freeze this package as a draft-21 implementation and plan a separate compatibility update (because `DraftVersion` is bound into `CI`, any observable migration requires a separately accepted ADR per accepted `docs/adr/0011-post-256bit-ecc-roadmap.md`).

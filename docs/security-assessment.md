# Security Assessment

Status: maintained self-assessment for an auditable draft implementation. The original assessment was reviewed against commit `2e09774f171dde8c62763d6e35a258b0fef88801` on 2026-05-08. The current evidence status is indexed in `docs/evidence-baseline.md`; `docs/security-spec-audit.md` records the latest completed exact-candidate audit at frozen `v0.1.3` source commit `1f19e278112fa037890848ed6c086addeffdca4e` under Go 1.26.5, including the Go 1.26.4 to Go 1.26.5 vector comparison.

## Cryptographic Scope

Only `CPACE-RISTR255-SHA512` from `draft-irtf-cfrg-cpace-21` is implemented.
The public API exposes initiator-responder mode only and requires explicit key
confirmation before returning a `Session`.

`CPACE-RISTR255-SHA512` is a classical 256-bit elliptic-curve PAKE, not a post-quantum protocol. Ristretto255 is a prime-order group abstraction implemented over Edwards25519 (RFC 9496 §4) with exact order `L = 2^252 + 27742317777372353535851937790883648493` (a 253-bit integer, approximately `2^252` elements), so its prime-order DLP and CDH hardness is equivalent to the corresponding prime-order DLP and CDH problems on Edwards25519/Curve25519. On December 2, 2026, an ONCD/NSA/CISA joint statement reported that U.S. "Super Intelligence" (SI) companies disclosed discoveries impacting "some cryptography currently in use" (assessing no immediate and widespread threat), urged expeditious infrastructure upgrades, and noted accelerated post-quantum readiness building on Executive Order 14412, without naming specific algorithms; independent December 2, 2026 commentary (including Filippo Valsorda's analysis of the accompanying NSA PQC acceleration notice) argued that 256-bit elliptic curves may face classical weakening. A hypothetical ECDLP advance leaves `SHA-512`, `HMAC-SHA512`, and `HKDF-SHA512` intact as standalone symmetric primitive assumptions, while still exposing CPace-derived `ISK` and exported keys once `K` is recovered: one applicable ECDLP suffices for retrospective `ISK` recovery given `Password`, reconstructable `CI`/`sid`, both shares (`Ya`, `Yb`), and both associated-data values (`ADa`, `ADb`) (plus export parameters for a specific `Session.Export` output); one applicable ECDLP per candidate password suffices for offline guessing given reconstructable `CI`/`sid` and either a complete passive confirmation-bearing A/B transcript (or reconstructed initiator inputs) or a responder message B elicited by a probing initiator that knows the corresponding A (an A-only capture has no confirmation tag, repeated `CI`/`sid` can permit generator reuse, and actual cost is solver-dependent); and recovering `Password` enables both later impersonation and compromise of the same pending responder exchange while its single-use state remains live before `Finish` or `Close`. This package does not satisfy CNSA 1.0/2.0 or post-quantum requirements. This classical 256-bit ECC and non-PQ analysis postdates the historical `1f19e27` exact-candidate self-audit (`docs/security-spec-audit.md`) and is recorded in `docs/evidence-baseline.md` for coverage in the next applicable security/spec review. See `docs/threat-model.md` and `docs/integration-guidance.md` for the detailed failure cases and outer hybrid-transport conditions.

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
- `govulncheck -test ./...`, advisory `gosec`, and `staticcheck ./...` pass
- this assessment and `docs/spec-matrix.md` are reviewed
- no critical or high independent review findings remain
- any active roadmap hold is resolved: proposed `docs/adr/0011-post-256bit-ecc-roadmap.md` (`status: proposed`, pending `ras consider`) proposes holding `v0.x` and pausing `v1.0.0`, proactive outreach (#29-#31), and independent audit commissioning (#32); if accepted, resuming a production-ready release requires a superseding accepted ADR under its re-entry triggers in addition to every gate above

If draft-21 is superseded, freeze this package as a draft-21 implementation and
plan a separate compatibility update (because `DraftVersion` is bound into `CI`,
any observable migration requires a separately accepted ADR; see proposed
`docs/adr/0011-post-256bit-ecc-roadmap.md`).

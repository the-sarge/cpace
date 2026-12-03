# Threat Model

Status: review input for an auditable draft implementation. This document
describes the security boundaries this package is trying to maintain. It is not
an independent cryptographic review.

Reference implementation scope: `CPACE-RISTR255-SHA512` from
`draft-irtf-cfrg-cpace-21`, initiator-responder mode only, with mandatory
explicit key confirmation.

## Assets

- Password material supplied by callers.
- Ephemeral CPace scalar values and public shares.
- The CPace shared secret `K` and intermediate session key material.
- Confirmed session key material used by `Session.Export`.
- Exported application key material.
- Transcript/session metadata: identities, context, session ID, associated
  data, transcript ID, and peer metadata.
- Release evidence used by downstream consumers to judge prerelease quality.

## Trusted Computing Base

- Go runtime and compiler behavior.
- Go standard-library cryptographic primitives used by this package.
- `github.com/gtank/ristretto255` and its indirect dependency
  `filippo.io/edwards25519`.
- The package's parser/framing code, context-info construction, confirmation
  logic, exporter, and session lifecycle.
- Maintainer release process: signed annotated tags, protected `main`, protected
  `v*` tags, dependency review, fuzz evidence, and CI workflows.

## In-Scope Attackers

- Network attackers that can observe, replay, drop, reorder, or modify CPace
  messages.
- Malicious peers that send malformed, oversized, mismatched, reflected, or
  invalid-point protocol messages.
- Callers that accidentally misconfigure party identities, context, session ID,
  or associated data.
- Public contributors submitting untrusted pull-request code to hosted CI.
- Dependency or toolchain drift that changes release evidence or security
  assumptions.

## Out-Of-Scope Attackers And Non-Goals

- Local memory disclosure adversaries. The package does best-effort cleanup of
  owned key material, but the Go runtime does not provide secure zeroization,
  pinning, or copy avoidance guarantees.
- Compromised caller process, compromised operating system, or compromised
  random source.
- Authentication of outer application negotiation. If an application negotiates
  PAKE version, ciphersuite, protocol mode, or whether CPace is used at all,
  that negotiation needs its own downgrade protection.
- Multi-suite CPace support. This package intentionally implements only the
  Ristretto255/SHA-512 draft-21 suite.
- Post-quantum adversaries and classical cryptanalytic breaks or significant weakening of the Edwards25519/Curve25519 prime-order group (Ristretto255). `CPACE-RISTR255-SHA512` is a classical 256-bit-ECC PAKE; it does not provide post-quantum confidentiality, post-quantum PAKE security, or CNSA 1.0/2.0 compliance.
- Production-readiness claims before external review, independent cryptographic
  review, and exact-candidate evidence refresh are complete.

## Security Boundaries

### Cryptographic Assumptions (Classical 256-Bit ECC)

`CPACE-RISTR255-SHA512` relies on the prime-order Discrete Logarithm Problem (DLP) and Computational Diffie-Hellman (CDH) hardness of Ristretto255, a prime-order group abstraction implemented over Edwards25519 (RFC 9496 §4) with exact order `L = 2^252 + 27742317777372353535851937790883648493` (a 253-bit integer, approximately `2^252` elements). Its prime-order DLP and CDH hardness is equivalent to the corresponding prime-order DLP and CDH problems on Edwards25519/Curve25519; in `draft-irtf-cfrg-cpace-21`'s security model (§§10.4, 10.12), CPace's forward-security result with explicit key confirmation is proved under the strong CDH (`sCDH`) and strong simultaneous Diffie-Hellman (`sSDH`) assumptions. A hypothetical ECDLP advance leaves `SHA-512`, `HMAC-SHA512`, and `HKDF-SHA512` intact as standalone symmetric primitive assumptions, while CPace-derived `ISK` and exported keys are still exposed once the shared point `K` is recovered.

If an adversary can solve prime-order ECDLP in Ristretto255 (classically or with a quantum computer), three distinct failure cases apply:

- **Retrospective recovery (loss of forward secrecy):** Given the shared `Password`, reconstructable `CI` and `sid`, and both sides' transcript fields (`Ya`, `ADa`, `Yb`, `ADb`), one applicable ECDLP computation suffices to recover `K` and the `ISK`; reproducing a particular `Session.Export` output also requires the caller's application export parameters (`label`, `context`, and `length`).
- **Offline password guessing (loss of offline dictionary resistance):** Given reconstructable generator inputs (`CI` and `sid`) plus confirmation-bearing evidence with matching initiator fields — either a complete passive confirmation-bearing A/B transcript (or equivalent reconstructed initiator inputs `Ya`, `ADa` alongside `Yb`, `ADb`, `tagB` or `tagA`) or a single responder message B (`Yb`, `ADb`, `tagB`) elicited by a probing initiator that already knows the A (`Ya`, `ADa`) it sent (an A-only observation carries no confirmation tag, and isolated B without initiator inputs lacks `Ya` and `ADa`) — one applicable ECDLP computation per candidate password suffices to test each guess offline. Repeated `CI` and `sid` values across exchanges can permit reuse of candidate-generator work, and actual per-guess cost and batching depend on the solver (`draft-irtf-cfrg-cpace-21` §10.12).
- **Authentication and live responder-state exposure:** Solving ECDLP alone does not impersonate a peer without knowing `Password` because generator derivation depends on `Password`, but recovering `Password` via the offline attack above enables impersonation in later exchanges and can also compromise the **same pending responder exchange** if responder single-use state remains live before `Responder.Finish` or `Responder.Close` (message B delivers `Yb`, `ADb`, and `tagB` before message C is verified).

Outer transport protection depends on both key agreement and endpoint authentication (RFC 9846, RFC 10024, RFC 9954). Plaintext links expose wire shares and tags immediately; classical TLS links carry ciphertext that may be decrypted retrospectively if the session's outer protection is defeated; and an authenticated TLS 1.3 hop that actually negotiates a post-quantum hybrid key exchange (such as `X25519MLKEM768` per RFC 10024) before CPace messages are sent as 1-RTT application data (excluding classical fallback and 0-RTT early data per RFC 9846 §2.3) protects passively recorded ciphertext up to TLS termination — where later compromise of an endpoint signature key alone leaves an honestly completed hybrid session's ciphertext protected as long as its session keys and key agreement remain secure. For **active** protection, hybrid key agreement does not substitute for endpoint authentication: server authentication and independent initiator admission credentials (including their trust chains) must withstand the modeled adversary, and the initiator must be authorized for the specific CPace identity, credential, or pairing before `Respond`. See `docs/integration-guidance.md`.

### Protocol Inputs

The package authenticates only the inputs it is given: password, role-local party identities, context, session ID, local associated data, and wire messages. Callers are responsible for making outer negotiation results part of those inputs or protecting negotiation separately.

### Role-Local Identities

Each party supplies identities from its own point of view: the initiator uses `SelfID=initiator, PeerID=responder`, and the responder uses `SelfID=responder, PeerID=initiator`. If one side swaps those values, the context info differs and confirmation fails. Global role labels such as `client` and `server` are not enough as stable party identities for all users or deployments.

### Wire Framing

The CPace draft leaves wire encoding to applications. This package owns a
binary framing layer with a format byte, suite byte, role byte, LEB128
length-value fields, exact-sized public shares and tags, and per-field size
caps. Decoders reject malformed, non-canonical, oversized, trailing, wrong-role,
wrong-suite, and invalid-length inputs.

### Key-Confirmation Reflection

Both Finish paths reject an otherwise valid remote confirmation tag equal to the local tag with `ErrConfirmationFailed`. This addresses issue #308's forced equal-share/equal-AD case, where the baseline responder accepted its own B tag as C. No feasible way to force that condition with fresh production randomness was established, but identities, CI, and SessionID do not distinguish identical tag inputs within one session. Initiator confirmation is released only after peer verification and the equality check; all rejected Finish calls return no Session and consume state. See [the reflection analysis](key-confirmation-reflection.md) for the attacker model, A/B/C ordering, correctly framed regression attempts, compatibility change, concurrent-session limits, and stale release-evidence lanes.

### Session Outputs

`Session.TranscriptID` is the draft `CPaceSidOutput` for the confirmed CPace
exchange. It is not a complete channel binding for outer negotiation. Exported
keys come from `Session.Export`, which uses HKDF-SHA512 over the confirmed ISK
with caller-provided labels and context.

### Release Process

Required PR CI is intentionally narrow because public pull requests run
untrusted code on hosted runners. Security, fuzzing, static-analysis, and
release-validation workflows provide background and release evidence. Long
fuzzing remains maintainer-controlled evidence rather than a required PR gate.

## Attack Surface Analysis

Critical code paths and interactions:

- Public API and input validation: `Start`, `Respond`, `Initiator.Finish`, `Responder.Finish`, and `Session.Export` are the primary caller entry points. Validation rejects missing passwords, missing role-local identities, empty session IDs unless explicitly allowed, oversized fields, closed sessions, and malformed protocol messages.
- Context and identity binding: package-owned context-info construction binds the draft version, suite, protocol roles, caller-provided party identities, and caller context; the session ID is bound separately into the generator string, the ISK derivation, and the confirmation tags. Integration mistakes here can produce authentication failure or weak outer-channel binding, so docs require stable application identities and outer downgrade protection.
- Wire decoding and framing: message parsers handle attacker-controlled bytes.
  The framing layer uses a package format byte, suite byte, role byte,
  canonical length-value fields, exact public-share and tag lengths, per-field
  caps, and trailing-data rejection.
- Ristretto point and scalar handling: peer public shares and generated group
  elements cross the cryptographic boundary. Invalid points are rejected, scalar
  randomness comes from `crypto/rand.Reader`, and draft-21 scalar sampling is
  documented in the spec matrix.
- Key confirmation, exporter, and session lifecycle: confirmation tags
  authenticate the exchange before `Session` is returned. `Session.Export`
  derives domain-separated application key material, and `Session.Close`
  performs best-effort cleanup of session-owned key material.
- Dependency boundary: the implementation relies on Go, the standard library,
  `github.com/gtank/ristretto255`, and `filippo.io/edwards25519`. Dependency
  changes require refreshed dependency review, SCA handling, and release
  evidence before stronger release claims.
- CI and release pipeline: public PRs run untrusted code on hosted runners with
  read-only permissions. Release evidence depends on protected `main`,
  protected `v*` tags, DCO validation, signed annotated tags, SCA/SAST review,
  release validation, and maintainer-controlled long fuzz evidence.

## Review Focus

External reviewers should evaluate whether the package-owned context-info
construction, role-local identity input, binary framing, size caps,
empty-session-ID policy, scalar sampling profile, invalid-point handling,
exporter semantics, session lifecycle, and release evidence match the claims in
the public docs.

Independent cryptographic review remains required before any production-ready
claim.

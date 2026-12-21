# Integration Guidance

This package implements a CPace draft-21 initiator-responder exchange. It does
not implement an outer application protocol. Applications remain responsible
for negotiating whether CPace is used, which CPace package profile is used, and
what authenticated application channel or keys are built from the confirmed
session.

## Downgrade Protection

If an application negotiates PAKE usage, protocol versions, ciphersuites, application modes, or fallback authentication mechanisms outside this package, that negotiation needs its own downgrade protection. This package authenticates only the inputs it receives through `Input` and the CPace messages it parses. It cannot detect a stripped offer, a changed fallback choice, or an outer protocol mode it was never told about.

A typical integration should bind the agreed outer protocol state into CPace:

- include stable party identities in role-local `SelfID` and `PeerID`;
- include a versioned application/domain label and the negotiated CPace package
  profile in `Context`;
- include transcript hashes, negotiation hashes, channel identifiers, or other outer-protocol commitments in `LocalAssociatedData`, and verify the peer's view after your own `Finish` succeeds;
- use a fresh, parties-agree-on `SessionID` for each exchange;
- reject the connection unless both `Finish` calls succeed and your `Session.PeerAssociatedData()` checks pass. See [Exchange completion](#exchange-completion) for how to apply this rule when the peers run separately.

These bindings have different failure semantics. `Password`, `Context`, and `SessionID` are shared inputs that fail the exchange automatically on divergence: a `SessionID` mismatch is rejected by `Respond` as a session-id mismatch before responder key derivation or confirmation, while `Password` or `Context` divergence changes the derived keys and fails confirmation. `LocalAssociatedData` is role-local and transmitted in the clear: confirmation proves both sides saw the same transmitted `ADa`/`ADb` values, not that either value matches what the other side expected, so an exchange in which the two sides bound different outer commitments still completes. Commitments placed in `LocalAssociatedData` therefore protect the outer negotiation only if the application compares `Session.PeerAssociatedData` against the value the peer was expected to bind and rejects the session on mismatch; shared values that must fail the exchange automatically belong in `Context` or `SessionID`.

The exact binding format is application-owned. It should be deterministic,
versioned, and identical on both sides for the same session. Large artifacts
should normally be represented by a digest, Merkle root, exporter, or other
fixed-size commitment rather than placed directly in associated data.

## Role-Local Identities

Each side supplies identities from its own point of view. The initiator calls `Start` with `SelfID=initiator` and `PeerID=responder`; the responder calls `Respond` with `SelfID=responder` and `PeerID=initiator`. If one side swaps those values, the CI values differ and confirmation fails.

Do not use only global role labels such as `"client"` and `"server"` as identities across all users or deployments. Use stable, application-meaningful party identities. `Session.PeerID` returns the caller-configured peer identity that the confirmed exchange proved both sides agreed on; it is not parsed from wire data.

## Exchange completion

Each successful `Finish` verifies the peer's confirmation tag and returns an authenticated `Session` for the calling role. The exchange completes when both `Finish` calls succeed.

Before using your Session, compare `Session.PeerAssociatedData()` with any value you expect from the peer. Reject the connection on a mismatch. Both `Finish` calls can succeed even when the peer's associated data differs from what your application expects.

If you are the initiator, `Initiator.Finish` returns your Session and message C together. Send C so the responder can call `Responder.Finish`. A successful write does not establish that the responder received C or that `Responder.Finish` succeeded. The package never reports that result to the initiator.

If you are the responder, verifying C confirms that the initiator derived the same key. C does not tell you whether the initiator accepted the connection.

If you need evidence that the peer accepted the connection, obtain it through your application protocol. For example, the initiator can require an authenticated response bound to this exchange. The responder sends it only after `Responder.Finish` succeeds and its own application checks pass.

If the expected response never arrives, you cannot tell whether the responder accepted the connection. Wait for evidence of acceptance before performing any operation that depends on it.

If you abandon the exchange, close any Session you own. Closing the consumed initiator or responder state does not close its Session.

## Single-Use State Lifecycle

`Start` and `Respond` return single-use state that holds local secrets until `Finish` or `Close` consumes it. If your function keeps the state, defer `state.Close()` immediately after successful construction. Calling `Close` after `Finish` returns nil even if `Finish` failed.

If you hand off pending state, leave it open so the recipient can call `Finish` or close it if the exchange is abandoned. Close it yourself if the handoff fails.

Copies of constructed `Initiator` and `Responder` values share terminal state. A terminal operation on one copy spends the state for all copies: `Finish` after `Close` returns `ErrStateUsed`, while `Close` after `Finish` returns nil. Returned `Session` values own independent key material and still need their own `Close` when done.

## Session Lifecycle

The initiator and responder each receive a separate session. After a successful `Finish`, decide which function owns the session.

- If the function uses the session locally, defer `session.Close()` immediately.
- If the function returns a live session, leave it open on success. An unconditional deferred `Close` would run before the caller could use it. The caller takes responsibility for closing the session.
- If the function encounters an error before handing off the session, close it before returning the error.

Copies of a `Session` share key material and close state. Closing any copy disables `Export` on all copies while leaving non-secret metadata available. Cleanup is best effort. The package does not clear keys on garbage collection. See [ADR-0004](adr/0004-session-finalizer.md). When reviewing code, check that every successful `Finish` path closes the session or transfers ownership.

## Session Outputs

`Respond` does not authenticate the initiator. Each role receives its Session when its own `Finish` succeeds. `Initiator.Finish` verifies message B and `Responder.Finish` verifies message C.

`Session.TranscriptID` is the draft `CPaceSidOutput` for the confirmed CPace transcript. It is useful as a CPace transcript identifier, but it is not a complete channel binding for outer negotiation unless the outer negotiation was already bound into `Input.Context` or `Input.LocalAssociatedData`.

Use `Session.Export` with domain-specific labels and contexts for application
keys. Exported bytes are deterministic key material from the confirmed ISK, not
fresh randomness.

## Error Triage

Peer public-share rejections from `Respond` and `Initiator.Finish` always satisfy `errors.Is(err, ErrAbort)`, and two exported sentinels refine the cause for local triage: `ErrPeerShareEncoding` reports 32 bytes that are not a canonical Ristretto255 encoding (a buggy or malicious peer), and `ErrPeerShareIdentity` reports an encoded identity element (almost certainly an active attacker probing for a forced neutral-element shared secret). The error message keeps the role context — `invalid initiator share` from `Respond`, `invalid responder share` from `Initiator.Finish` — so logs distinguish which share was rejected.

Malformed wire lengths never surface as peer-share sentinels. Framing decodes public-share fields with an exact 32-byte limit and rejects any other length with `ErrMessage` before a share reaches point decoding.

The peer-share sentinels are local observability signals for logs and metrics. Do not reflect the detailed rejection cause to the remote peer before confirmation; keep remote-facing failure responses generic so the error channel does not become a probing surface.

## Classical 256-Bit ECC And Post-Quantum Limitations

This package implements only `CPACE-RISTR255-SHA512`, a classical 256-bit elliptic-curve PAKE over Ristretto255 (exact prime order `L = 2^252 + 27742317777372353535851937790883648493`, approximately `2^252` elements; prime-order DLP and CDH hardness equivalent to Edwards25519/Curve25519). It is not post-quantum and does not meet CNSA 1.0/2.0 or post-quantum cryptographic policy requirements.

If an adversary can solve prime-order ECDLP in Ristretto255, classically or with a quantum computer, a recorded exchange can become vulnerable in two ways. Given the password and the other required session inputs and transcript evidence, that adversary can recover the session key. Without the password, they can use confirmation-bearing evidence and the required session inputs to test guesses offline. An initiator that takes part in the exchange can collect that confirmation-bearing evidence from a single message B. A recovered password enables later impersonation and can also compromise the same pending responder exchange while responder single-use state remains live before `Responder.Finish` or `Responder.Close`.

Higher-entropy secrets increase guessing cost, while short PINs or pairing codes are especially vulnerable if per-guess ECDLP becomes practical. The [threat model](threat-model.md#cryptographic-assumptions-classical-256-bit-ecc) lists the exact evidence each attack needs.

Integrators deploying or evaluating this package should apply these boundaries:

- **Distinguish plaintext links, classical TLS, and authenticated 1-RTT hybrid TLS 1.3.** On plaintext links (for example, unencrypted first-contact device pairing), CPace wire shares and confirmation tags are immediately visible. On classical TLS links, wire messages travel as classical ciphertext that may still be decrypted retrospectively if the session's outer protection is defeated. Outer post-quantum confidentiality for passively recorded traffic applies only across an authenticated TLS 1.3 hop (RFC 9846) up to TLS termination, only when the handshake actually negotiates the required hybrid group (such as `X25519MLKEM768` per RFC 10024), and only when CPace messages are sent as 1-RTT application data after negotiation completes — exclude classical fallback and 0-RTT early data from that assurance (the 0-RTT restriction per RFC 9846 §2.3 bounds the current handshake's protection; resumption PSK strength depends on how the PSK was originally established). For passive recorded traffic, later compromise of a signature key alone leaves an honestly completed hybrid session's ciphertext protected, assuming its session keys and key agreement remain secure.
- **For active protection, require adversary-resistant endpoint authentication and per-pairing initiator authorization before `Respond`.** Hybrid TLS key agreement does not substitute for endpoint authentication (RFC 10024 §4.3, RFC 9846 §4.5, RFC 9954 §1.3). Server-only TLS authentication with open client admission still allows an unauthenticated peer to invoke `Respond` and receive message B (`Yb`, `ADb`, `tagB`). Where active defense against the modeled adversary matters, require server authentication and independent initiator admission credentials (including their trust chains) that withstand that adversary's capabilities, and authorize the initiator for the specific CPace identity, credential, or pairing before admitting it to `Respond`.
- **Recognize unencrypted bootstrap limits.** When CPace runs on plaintext links without an outer hybrid-encrypted transport, one-time codes can limit later reuse after invalidation and higher-entropy secrets increase guessing cost, but neither prevents exposure of an already-delivered message B or live pending responder state against a sufficiently capable solver.
- **Protect outer negotiation and isolate replacement credentials by profile across migrations.** Binding only the selected suite into `Input.Context` can miss stripped offers, and binding full negotiation inside CPace still relies on the authenticator verifying it. Bind both the relevant offers and the selected outcome as described in [Downgrade Protection](#downgrade-protection), and enforce a minimum acceptable protocol or authenticate negotiation independently where fallback authentication can fail. Whenever prior use of a weaker profile may have exposed the existing password under the modeled threat — both while a weak fallback remains reachable concurrently and after cutover once the weaker profile is retired (because pre-cutover recordings can survive retirement) — provision **fresh replacement credential material independent of the old password** (not derived solely from it), require **enrollment authorization that remains trustworthy even if the old password is compromised**, and ensure **credential delivery is protected against the modeled adversary**. In addition, isolate credentials by profile so the stronger profile accepts **only** its own replacement credential (rejecting the legacy credential) and the weaker profile **cannot access or use** the replacement credential or its verifiers; during any concurrent overlap, enforce profile-scoped credential lookup and acceptance or disable legacy authentication for each migrated account rather than rotating in place in a shared credential store.

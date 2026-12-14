// Package cpace implements CPace, a balanced password-authenticated key
// exchange (PAKE) using Ristretto255 and SHA-512.
//
// Two parties who share a password can authenticate each other and derive
// application keys over an untrusted channel without sending the password.
//
// This implementation of [draft-irtf-cfrg-cpace-21] has not undergone
// independent cryptographic review and is not production-ready.
//
// # Exchange
//
// The package supports only the CPACE-RISTR255-SHA512 suite and requires
// explicit key confirmation. Send the three messages as opaque bytes.
// The cpace-go profile defines its own wire format and channel identifier.
//
//  1. The initiator calls [Start] and sends message A.
//  2. The responder calls [Respond] with A and sends message B. At this
//     point the responder has not authenticated the initiator.
//  3. [Initiator.Finish] verifies B and returns message C and the initiator's
//     [Session]. The initiator must send C to the responder.
//  4. [Responder.Finish] verifies C and returns the responder's session.
//
// # Inputs
//
// Each party supplies an [Input] with its own identity in SelfID and the
// other party's identity in PeerID. The initiator's SelfID must match the
// responder's PeerID and vice versa. The package binds the identities to
// their roles and the shared context.
//
// Both parties must agree on Password, Context, and a fresh, non-secret
// SessionID for each exchange. Empty session IDs are rejected by default.
// Reserve AllowEmptySessionID for draft compatibility tests or profiles
// that explicitly accept weaker replay and transcript separation.
//
// LocalAssociatedData travels in cleartext and may differ between parties.
// Check [Session.PeerAssociatedData] against any expected value before using
// the session. If an outer protocol negotiates versions, cipher suites, or
// whether to use CPace, it must provide its own downgrade protection.
//
// [Start] and [Respond] draw scalar randomness from [crypto/rand.Reader].
// Password, SelfID, and PeerID are limited to 4 KiB each, Context and
// SessionID to 1 KiB each, and LocalAssociatedData to 64 KiB per party.
//
// # Keys and cleanup
//
// Use [Session.Export] with distinct labels for different key purposes.
// [Session.PeerID] returns a copy of the peer identity supplied in [Input].
//
// [Initiator] and [Responder] are single-use. Finish consumes the state
// even on failure. If your function keeps the state, defer [Initiator.Close]
// or [Responder.Close] after successful construction. If you hand off
// pending state, leave it open for the recipient to finish or close.
// Close it yourself if the handoff fails. Both Close methods are nil-safe
// and idempotent. Copies share the same state.
//
// You must call [Session.Close] when done with each session. Close performs
// best-effort key cleanup and disables further exports across all copies of
// the session. Non-secret metadata remains available. The package does not
// clear keys on garbage collection. See [ADR-0004].
//
// [draft-irtf-cfrg-cpace-21]: https://www.ietf.org/archive/id/draft-irtf-cfrg-cpace-21.html
// [ADR-0004]: https://github.com/the-sarge/cpace/blob/main/docs/adr/0004-session-finalizer.md
package cpace

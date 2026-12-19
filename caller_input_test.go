package cpace

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestCallerInputHandoffTransfersOwnershipToNormalizedInput(t *testing.T) {
	cfg := testInitiatorInput()
	cfg.LocalAssociatedData = []byte("AD")
	caller, err := acceptInput(cfg)
	if err != nil {
		t.Fatal(err)
	}
	contextStorage := caller.context

	normalized := caller.handoff(initiatorInputRole)
	caller.wipe()
	defer normalized.wipe()

	if !bytes.Equal(normalized.password, []byte("password")) {
		t.Fatalf("normalized password got %q want %q", normalized.password, "password")
	}
	if !bytes.Equal(normalized.initiatorID, []byte("initiator")) {
		t.Fatalf("normalized initiator ID got %q want %q", normalized.initiatorID, "initiator")
	}
	if !bytes.Equal(normalized.responderID, []byte("responder")) {
		t.Fatalf("normalized responder ID got %q want %q", normalized.responderID, "responder")
	}
	if !bytes.Equal(normalized.sid, []byte("sid")) {
		t.Fatalf("normalized session ID got %q want %q", normalized.sid, "sid")
	}
	if !bytes.Equal(normalized.ad, []byte("AD")) {
		t.Fatalf("normalized associated data got %q want %q", normalized.ad, "AD")
	}
	wantCI := buildCI([]byte("initiator"), []byte("responder"), []byte("context"))
	if !bytes.Equal(normalized.ci, wantCI) {
		t.Fatalf("normalized CI got %x want %x", normalized.ci, wantCI)
	}
	if !allZero(contextStorage) {
		t.Fatalf("caller context storage was not wiped: %q", contextStorage)
	}
	if caller.password != nil || caller.selfID != nil || caller.peerID != nil || caller.context != nil || caller.sid != nil || caller.localAD != nil {
		t.Fatalf("caller input retained handed-off references: %#v", caller)
	}
}

func TestCallerInputHandoffMapsResponderRole(t *testing.T) {
	caller, err := acceptInput(testResponderInput())
	if err != nil {
		t.Fatal(err)
	}
	normalized := caller.handoff(responderInputRole)
	defer normalized.wipe()

	if !bytes.Equal(normalized.initiatorID, []byte("initiator")) {
		t.Fatalf("normalized initiator ID got %q want %q", normalized.initiatorID, "initiator")
	}
	if !bytes.Equal(normalized.responderID, []byte("responder")) {
		t.Fatalf("normalized responder ID got %q want %q", normalized.responderID, "responder")
	}
}

func TestNormalizedInputWipeClearsEveryField(t *testing.T) {
	input := testInitiatorInput()
	input.LocalAssociatedData = []byte("AD")
	ni, err := normalizeStartInput(input)
	if err != nil {
		t.Fatal(err)
	}
	fields := []struct {
		name    string
		storage []byte
	}{
		{"password", ni.password},
		{"initiator ID", ni.initiatorID},
		{"responder ID", ni.responderID},
		{"CI", ni.ci},
		{"session ID", ni.sid},
		{"associated data", ni.ad},
	}
	for _, field := range fields {
		if allZero(field.storage) {
			t.Fatalf("%s storage was empty or cleared before wipe", field.name)
		}
	}

	ni.wipe()

	for _, field := range fields {
		if !allZero(field.storage) {
			t.Fatalf("%s storage was not cleared by wipe", field.name)
		}
	}
}

// passwordObservingReader records whether password was already cleared when
// randomness was first requested, then fails the read.
type passwordObservingReader struct {
	password       []byte
	reads          int
	clearedAtFirst bool
}

func (r *passwordObservingReader) Read([]byte) (int, error) {
	if r.reads == 0 {
		r.clearedAtFirst = allZero(r.password)
	}
	r.reads++
	return 0, io.ErrUnexpectedEOF
}

// Checking during the read, not after the constructor returns, rejects a clear
// that is deferred or moved below scalar sampling.
func TestCoreConstructorsClearPasswordBeforeRandomness(t *testing.T) {
	_, msgA, err := startTestInitiator(testInitiatorInput())
	if err != nil {
		t.Fatal(err)
	}
	a, err := decodeMessageA(msgA)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		normalize func() (normalizedInput, error)
		construct func(normalizedInput, io.Reader) error
	}{
		{
			name:      "initiator",
			normalize: func() (normalizedInput, error) { return normalizeStartInput(testInitiatorInput()) },
			construct: func(ni normalizedInput, random io.Reader) error {
				_, _, err := newInitiatorCore(ni, random)
				return err
			},
		},
		{
			name:      "responder",
			normalize: func() (normalizedInput, error) { return normalizeRespondInput(testResponderInput()) },
			construct: func(ni normalizedInput, random io.Reader) error {
				_, _, _, err := newResponderCore(ni, a.ya, a.ada, random)
				return err
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ni, err := tc.normalize()
			if err != nil {
				t.Fatal(err)
			}
			defer ni.wipe()
			if allZero(ni.password) {
				t.Fatal("password storage was empty or cleared before construction")
			}
			random := &passwordObservingReader{password: ni.password}
			if err := tc.construct(ni, random); !errors.Is(err, ErrRandomness) {
				t.Fatalf("constructor err got %v want ErrRandomness", err)
			}
			if random.reads == 0 {
				t.Fatal("constructor failed without requesting randomness")
			}
			if !random.clearedAtFirst {
				t.Fatal("password storage was still live when randomness was requested")
			}
		})
	}
}

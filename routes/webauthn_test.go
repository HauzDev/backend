package routes_test

// Autenticador de passkey em software (ES256, atestação "none").

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

type authenticator struct {
	t       testing.TB
	key     *ecdsa.PrivateKey
	id      []byte
	handle  []byte
	counter uint32
}

func newAuthenticator(t testing.TB) *authenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 32)
	rand.Read(id)
	return &authenticator{t: t, key: key, id: id}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (a *authenticator) clientData(kind string, options any) []byte {
	challenge, _ := field(options, "publicKey.challenge").(string)
	if challenge == "" {
		a.t.Fatalf("opções sem challenge: %v", options)
	}
	raw, _ := json.Marshal(M{"type": kind, "challenge": challenge, "origin": "https://localhost"})
	return raw
}

func (a *authenticator) authData(flags byte, attested []byte) []byte {
	a.counter++
	rp := sha256.Sum256([]byte("localhost"))
	out := append(rp[:], flags)
	out = binary.BigEndian.AppendUint32(out, a.counter)
	return append(out, attested...)
}

// register responde às opções de navigator.credentials.create.
func (a *authenticator) register(options any) M {
	a.t.Helper()
	userID, _ := field(options, "publicKey.user.id").(string)
	a.handle, _ = base64.RawURLEncoding.DecodeString(userID)
	pub, err := a.key.PublicKey.ECDH()
	if err != nil {
		a.t.Fatal(err)
	}
	point := pub.Bytes() // 0x04 || x || y
	cose, _ := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	attested := make([]byte, 16) // AAGUID zerado
	attested = binary.BigEndian.AppendUint16(attested, uint16(len(a.id)))
	attested = append(append(attested, a.id...), cose...)
	object, _ := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": a.authData(0x45, attested)})
	return M{"id": b64(a.id), "rawId": b64(a.id), "type": "public-key", "response": M{
		"clientDataJSON": b64(a.clientData("webauthn.create", options)), "attestationObject": b64(object),
	}}
}

// assert responde às opções de navigator.credentials.get.
func (a *authenticator) assert(options any) M {
	a.t.Helper()
	client := a.clientData("webauthn.get", options)
	data := a.authData(0x05, nil)
	clientHash := sha256.Sum256(client)
	digest := sha256.Sum256(append(append([]byte{}, data...), clientHash[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		a.t.Fatal(err)
	}
	return M{"id": b64(a.id), "rawId": b64(a.id), "type": "public-key", "response": M{
		"clientDataJSON": b64(client), "authenticatorData": b64(data), "signature": b64(sig), "userHandle": b64(a.handle),
	}}
}

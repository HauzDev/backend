package db_tables

import (
	"reflect"
	"testing"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// Falha se a biblioteca ganhar um campo que as colunas não guardam.
func TestPasskeyCredentialRoundTrip(t *testing.T) {
	yes, n := true, uint(6)
	c := webauthn.Credential{
		ID: []byte("id"), PublicKey: []byte("pk"), AttestationType: "basic_full", AttestationFormat: "packed",
		Transport:     []protocol.AuthenticatorTransport{"usb", "nfc"},
		Flags:         webauthn.CredentialFlags{UserPresent: true, UserVerified: true, BackupEligible: true, BackupState: true},
		Authenticator: webauthn.Authenticator{AAGUID: []byte("a"), SignCount: 7, CloneWarning: true, Attachment: "platform"},
		Attestation:   webauthn.CredentialAttestation{ClientDataHash: []byte("h"), AuthenticatorData: []byte("d"), PublicKeyAlgorithm: -7, Object: []byte("o")},
	}
	c.Extensions.RK, c.Extensions.PRFEnabled, c.Extensions.LargeBlobSupported = &yes, &yes, &yes
	c.Extensions.HMACSecret, c.Extensions.CredBlobSet = &yes, &yes
	c.Extensions.CredProtect, c.Extensions.MinPinLength = "userVerificationRequired", &n

	ext := reflect.ValueOf(c.Extensions)
	for i := range ext.NumField() {
		if ext.Type().Field(i).IsExported() && ext.Field(i).IsZero() {
			t.Fatalf("extensão sem cobertura: %s", ext.Type().Field(i).Name)
		}
	}
	var p Passkey
	p.SetCredential(&c)
	if got := p.Credential(); !reflect.DeepEqual(got, c) {
		t.Fatalf("%+v\n%+v", got, c)
	}
}

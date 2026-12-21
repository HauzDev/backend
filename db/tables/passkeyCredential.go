package db_tables

import (
	"crypto/sha256"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// SetCredential copia a credencial para as colunas da passkey. O clientDataJSON original não é
// guardado, só o hash dele, que é o que a verificação da atestação usa.
func (p *Passkey) SetCredential(c *webauthn.Credential) {
	p.CredentialID, p.PublicKey = c.ID, c.PublicKey
	p.AttestationType, p.AttestationFormat = c.AttestationType, c.AttestationFormat
	p.Transports = nil
	for _, t := range c.Transport {
		p.Transports = append(p.Transports, string(t))
	}
	p.UserPresent, p.UserVerified = c.Flags.UserPresent, c.Flags.UserVerified
	p.BackupEligible, p.BackupState = c.Flags.BackupEligible, c.Flags.BackupState
	p.AAGUID, p.SignCount = c.Authenticator.AAGUID, c.Authenticator.SignCount
	p.CloneWarning, p.Attachment = c.Authenticator.CloneWarning, string(c.Authenticator.Attachment)
	p.AttestationClientDataHash = c.Attestation.ClientDataHash
	if len(p.AttestationClientDataHash) == 0 && len(c.Attestation.ClientDataJSON) > 0 {
		hash := sha256.Sum256(c.Attestation.ClientDataJSON)
		p.AttestationClientDataHash = hash[:]
	}
	p.AttestationAuthData = c.Attestation.AuthenticatorData
	p.AttestationAlgorithm = c.Attestation.PublicKeyAlgorithm
	p.AttestationObject = c.Attestation.Object
	p.ExtResidentKey = c.Extensions.RK
	p.ExtCredProtect = string(c.Extensions.CredProtect)
	p.ExtMinPinLength = c.Extensions.MinPinLength
	p.ExtPRFEnabled = c.Extensions.PRFEnabled
	p.ExtLargeBlobSupported = c.Extensions.LargeBlobSupported
	p.ExtHMACSecret, p.ExtCredBlobSet = c.Extensions.HMACSecret, c.Extensions.CredBlobSet
}

// Credential remonta a credencial a partir das colunas.
func (p *Passkey) Credential() webauthn.Credential {
	c := webauthn.Credential{
		ID: p.CredentialID, PublicKey: p.PublicKey,
		AttestationType: p.AttestationType, AttestationFormat: p.AttestationFormat,
		Flags: webauthn.CredentialFlags{UserPresent: p.UserPresent, UserVerified: p.UserVerified, BackupEligible: p.BackupEligible, BackupState: p.BackupState},
		Authenticator: webauthn.Authenticator{AAGUID: p.AAGUID, SignCount: p.SignCount, CloneWarning: p.CloneWarning,
			Attachment: protocol.AuthenticatorAttachment(p.Attachment)},
		Attestation: webauthn.CredentialAttestation{ClientDataHash: p.AttestationClientDataHash, AuthenticatorData: p.AttestationAuthData,
			PublicKeyAlgorithm: p.AttestationAlgorithm, Object: p.AttestationObject},
	}
	for _, t := range p.Transports {
		c.Transport = append(c.Transport, protocol.AuthenticatorTransport(t))
	}
	c.Extensions.RK = p.ExtResidentKey
	c.Extensions.CredProtect = protocol.CredentialProtectionPolicy(p.ExtCredProtect)
	c.Extensions.MinPinLength = p.ExtMinPinLength
	c.Extensions.PRFEnabled = p.ExtPRFEnabled
	c.Extensions.LargeBlobSupported = p.ExtLargeBlobSupported
	c.Extensions.HMACSecret, c.Extensions.CredBlobSet = p.ExtHMACSecret, p.ExtCredBlobSet
	return c
}

package db_enums

// VerificationType é o selo de um perfil. Vazio: sem verificação. Só Admin ou Dono concedem.
type VerificationType string

const (
	VerificationNone             VerificationType = ""
	VerificationUser             VerificationType = "USER"              // Usuário verificado
	VerificationOrganization     VerificationType = "ORGANIZATION"      // Organização verificada
	VerificationPlatformOfficial VerificationType = "PLATFORM_OFFICIAL" // Organização oficial da plataforma
	VerificationImportantTech    VerificationType = "IMPORTANT_TECH"    // Organização importante para a programação/computação
	VerificationGovernment       VerificationType = "GOVERNMENT"        // Governo ou órgão governamental
	VerificationApp              VerificationType = "APP_VERIFIED"      // App verificado (só pelo /moderation/apps/:id/verification)
)

// ValidFor diz se o selo pode ser dado a um perfil pessoal ou de organização.
func (v VerificationType) ValidFor(organization bool) bool {
	switch v {
	case VerificationUser:
		return !organization
	case VerificationOrganization, VerificationPlatformOfficial, VerificationImportantTech, VerificationGovernment:
		return organization
	}
	return false
}

// ValidForCommunity diz se o selo pode ser dado a uma comunidade.
func (v VerificationType) ValidForCommunity() bool { return v.ValidFor(true) }

// RequestStatus é o estado de um pedido analisado por um Admin.
type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "PENDING"
	RequestStatusApproved RequestStatus = "APPROVED"
	RequestStatusRejected RequestStatus = "REJECTED"
)

func (s RequestStatus) Valid() bool {
	return s == RequestStatusPending || s == RequestStatusApproved || s == RequestStatusRejected
}

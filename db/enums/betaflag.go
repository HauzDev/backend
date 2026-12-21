package db_enums

// BetaFlag é um recurso em teste liberado por perfil. Fica escondida: só o dono do perfil a vê
// (GET /user/profile) e só Admin dá ou tira (/moderation/.../beta-flags).
type BetaFlag string

const (
	BetaFlagChatEnabled BetaFlag = "CHAT_ENABLED" // Chat liberado para o perfil
)

// AllBetaFlags lista todas as flags existentes.
var AllBetaFlags = []BetaFlag{BetaFlagChatEnabled}

func (f BetaFlag) Valid() bool {
	for _, known := range AllBetaFlags {
		if f == known {
			return true
		}
	}
	return false
}

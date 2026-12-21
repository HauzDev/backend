package api_errors

const (
	NeedsLogin           = 1
	NeedsCaptcha         = 2
	NeedsOTP             = 3
	Ratelimited          = 4
	MissingArgs          = 5
	ServerError          = 6
	NeedsProfile         = 7
	InvalidOrganization  = 8
	InvalidCommunity     = 9
	AutoModeratorBlocked = 10
	InvalidPost          = 11
	Forbidden            = 12
	NoOrganizationPerm   = 13
	NoCommunityPerm      = 14
	AccountBanned        = 15 // Conta suspensa ou banida
	InviteRequired       = 16 // O convite da conta foi revogado: entre com e-mail, senha e um novo convite
	NoPlatformPerm       = 17
	Suspended            = 18 // Organização ou comunidade suspensa pela plataforma
	EmailNotVerified     = 19 // Confirme o e-mail antes de entrar
	BlockedByAuthor      = 20 // O autor da postagem bloqueou você
	InvalidApp           = 23 // App inexistente
	TermsRequired        = 22 // Aceite a versão atual dos Termos e da Política de Privacidade
	LimitReached         = 21 // Limite de comunidades (500) ou organizações (100) do perfil/usuário
)

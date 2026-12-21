package user_profile_github_integration

const (
	githubNotFound         = 1001 // Integração não existe (ou não é sua)
	githubInvalidSignature = 1002 // Assinatura X-Hub-Signature-256 ausente ou incorreta
	githubWrongRepository  = 1003 // O evento é de outro repositório
	githubLimit            = 1004 // Limite de integrações por perfil
	maxGithubIntegrations  = 20
)

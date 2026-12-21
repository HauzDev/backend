package shared

import (
	"log"

	"hauz.dev/api/extra"
)

// SendSocialLinkNotice avisa que a conta passou a aceitar login por outra plataforma.
// Falha de envio não desfaz o vínculo: só é registrada.
func SendSocialLinkNotice(email, platform string) {
	err := SendMail(email, extra.Email{
		Subject: "Uma nova forma de entrar foi adicionada à sua conta na Hauz.dev",
		Title:   "Novo login vinculado",
		Paragraphs: []string{
			"Uma conta de " + platform + " foi vinculada à sua conta na Hauz.dev e agora também pode ser usada para entrar.",
			"Foi você? Então não precisa fazer nada.",
			"Não reconhece? Recupere sua senha: isso remove os logins vinculados e encerra todas as sessões.",
		},
	})
	if err != nil {
		log.Println("Erro avisando o vínculo de login:", err)
	}
}

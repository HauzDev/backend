package shared

import (
	"log"

	"hauz.dev/api/extra"
)

// SendEmailChangedNotice avisa o endereço antigo que a conta passou a usar outro e-mail.
// Falha de envio não desfaz a troca: só é registrada.
func SendEmailChangedNotice(oldEmail, newEmail string) {
	err := SendMail(oldEmail, extra.Email{
		Subject: "O e-mail da sua conta na Hauz.dev foi alterado",
		Title:   "O e-mail da sua conta mudou",
		Paragraphs: []string{
			"O e-mail da sua conta na Hauz.dev agora é " + newEmail + ".",
			"Foi você? Então não precisa fazer nada.",
			"Não reconhece essa mudança? Sua conta pode estar em risco: fale com o suporte o quanto antes.",
		},
	})
	if err != nil {
		log.Println("Erro avisando a troca de e-mail:", err)
	}
}

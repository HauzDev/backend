// Package user_account_common reúne o que as rotas de /user/account (em qualquer subpasta) compartilham.
package user_account_common

import (
	"sync"

	"hauz.dev/api/extra"
)

var DummyHash = sync.OnceValue(func() string {
	hash, _ := extra.PasswordHash("senha-que-ninguem-usa")
	return hash
})

// ActionFinishLogin conclui o login depois do segundo fator (senha, passkey ou OAuth). payload: shared.UserPayload
const ActionFinishLogin = "account.finish_login"

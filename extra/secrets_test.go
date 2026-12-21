package extra_test

import (
	"strings"
	"testing"

	"hauz.dev/api/extra"
)

func TestSecrets(t *testing.T) {
	t.Setenv("SECRETS_KEY", strings.Repeat("ab", 32))
	sealed, err := extra.EncryptSecret("segredo")
	if err != nil || !extra.SecretEncrypted(sealed) || strings.Contains(sealed, "segredo") {
		t.Fatal(sealed, err)
	}
	if plain, err := extra.DecryptSecret(sealed); err != nil || plain != "segredo" {
		t.Fatal(plain, err)
	}
	if plain, err := extra.DecryptSecret("antigo"); err != nil || plain != "antigo" {
		t.Fatal(plain, err)
	}
	t.Setenv("SECRETS_KEY", strings.Repeat("cd", 32))
	if _, err := extra.DecryptSecret(sealed); err == nil {
		t.Fatal("chave errada deveria falhar")
	}
}

func TestProductionConfig(t *testing.T) {
	defer func() { extra.IsProduction = false }()
	extra.IsProduction = true
	t.Setenv("TURNSTILE_SECRET_KEY", "")
	if extra.CheckProductionConfig() == nil {
		t.Fatal("deveria recusar")
	}
	extra.IsProduction = false
	if err := extra.CheckProductionConfig(); err != nil {
		t.Fatal(err)
	}
}

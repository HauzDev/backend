package user_profile_github_integration

import (
	"context"
	"strconv"
	"time"

	"hauz.dev/api/extra"
)

// Por quanto tempo uma entrega já publicada é reconhecida como repetida.
const githubDedupeTTL = 30 * 24 * time.Hour

// githubDeliveryKey identifica a entrega pelo corpo assinado. O X-GitHub-Delivery não serve:
// não é coberto pela assinatura, então quem reenviar pode trocá-lo.
func githubDeliveryKey(integrationID uint64, event string, payload []byte) string {
	return "github:delivery:" + strconv.FormatUint(integrationID, 10) + ":" + event + ":" + extra.Sha256(string(payload))
}

// claimGithubDelivery reserva a entrega; false se ela já foi publicada (ou está sendo).
func claimGithubDelivery(key string) (bool, error) {
	cx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return extra.Redis().SetNX(cx, key, 1, githubDedupeTTL).Result()
}

// releaseGithubDelivery libera a entrega que falhou, para o GitHub poder reenviar.
func releaseGithubDelivery(key string) {
	cx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	extra.Redis().Del(cx, key)
}

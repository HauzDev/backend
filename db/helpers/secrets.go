package db_helpers

import (
	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
)

// EncryptGithubSecrets cifra os secrets de integrações gravados antes da cifra existir.
func EncryptGithubSecrets(db *gorm.DB) error {
	var list []_db.GithubIntegration
	if err := db.Where("secret_token NOT LIKE 'enc:%'").Find(&list).Error; err != nil {
		return err
	}
	for _, g := range list {
		sealed, err := extra.EncryptSecret(g.SecretToken)
		if err != nil {
			return err
		}
		if !extra.SecretEncrypted(sealed) {
			return nil // sem SECRETS_KEY (desenvolvimento)
		}
		if err := db.Model(&_db.GithubIntegration{}).Where("id = ?", g.ID).Update("secret_token", sealed).Error; err != nil {
			return err
		}
	}
	return nil
}

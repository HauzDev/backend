package user_me_passkeys

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const actionPasskeyDelete = "me.passkey_delete" // payload: passkeyDeletePayload

type passkeyDeletePayload struct {
	UserID    uint64 `json:"user_id"`
	PasskeyID uint64 `json:"passkey_id"`
}

// DELETE /v1/user/me/passkeys/:id
// Remove a passkey e encerra todas as sessões abertas com ela (inclusive a atual, se for o caso).
func deletePasskey(c *gin.Context) {
	passkeyID, ok := shared.ParamID(c, "id", passkeyNotFound)
	if !ok {
		return
	}

	var authed *tables.User
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		owns, err := db_helpers.UserOwnsPasskey(passkeyID, user.ID, tx)
		if err != nil {
			return err
		}
		if !owns {
			return shared.Err(http.StatusNotFound, passkeyNotFound)
		}
		authed = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionPasskeyDelete, passkeyDeletePayload{UserID: authed.ID, PasskeyID: passkeyID})
}

func init() {
	pending.Register(actionPasskeyDelete, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p passkeyDeletePayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			return db_helpers.DeletePasskey(p.UserID, p.PasskeyID, tx)
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}

// Package communities_name_common reúne o que as rotas de /communities/:name (em qualquer subpasta) compartilham.
package communities_name_common

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// Viewer é quem pede e a comunidade da rota.
type Viewer struct {
	User      *tables.User
	Profile   *tables.Profile // nil: visitante
	Community *tables.Community
}

// LoadViewer acha a comunidade da rota e confere que quem pede pode ver os dados dela.
func LoadViewer(c *gin.Context, orgID *uint64, tx *gorm.DB) (*Viewer, error) {
	name := strings.TrimSpace(c.Param("name"))
	if !extra.ValidateCommunityName(name) {
		return nil, shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
	}
	v := &Viewer{}
	var err error
	if v.User, err = db_helpers.GetAuthedUserFromContext(c, tx); err != nil {
		return nil, err
	}
	if v.User != nil && v.User.ID != 0 {
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(v.User, orgID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return nil, err
		}
		v.Profile = actor.Profile
	}
	if v.Community, err = db_helpers.GetCommunityByName(name, tx); err != nil {
		return nil, err
	}
	if v.Community == nil || v.Community.ID == 0 {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
	}
	ok, err := db_helpers.CanProfileAccessCommunityMetadata(v.Community, v.Profile, tx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, shared.Err(http.StatusForbidden, api_errors.Forbidden)
	}
	return v, nil
}

// Channels são os canais que quem pede vê.
func (v *Viewer) Channels(tx *gorm.DB) ([]*tables.CommunityChannel, error) {
	var member *tables.CommunityMember
	if v.Profile != nil {
		var err error
		if member, err = db_helpers.ViewerMember(v.Community, v.Profile, tx); err != nil {
			return nil, err
		}
	}
	return db_helpers.ListCommunityChannels(v.Community, member, tx)
}

func (v *Viewer) ProfileID() uint64 {
	if v.Profile == nil {
		return 0
	}
	return v.Profile.ID
}

const MaxChannelName = 100

// Canal não existe ou não é visível.
const ChannelNotFound = 1001

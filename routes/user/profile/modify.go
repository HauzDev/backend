package user_profile_route_group

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/db"
)

// nullableString diferencia campo ausente (Set=false), null (Null=true) e texto.
type nullableString struct {
	Set   bool
	Null  bool
	Value string
}

func (n *nullableString) UnmarshalJSON(b []byte) error {
	n.Set = true
	if bytes.Equal(b, []byte("null")) {
		n.Null = true
		return nil
	}
	return json.Unmarshal(b, &n.Value)
}

type modify_profile_req struct {
	extra.OptionalOrg
	Username *string        `json:"username"`
	Name     nullableString `json:"name"`
	Bio      *string        `json:"bio"`
	Pronouns *string        `json:"pronouns"`
	socials_req
}

var multiSpace = regexp.MustCompile(`\s{2,}`)

func normalizeText(s string) string {
	return multiSpace.ReplaceAllString(strings.TrimSpace(s), " ")
}

func nameValue(v any) *string {
	if s, ok := v.(string); ok {
		return &s
	}
	return nil
}

// PATCH /v1/user/profile
// Com organization_id edita o perfil da organização e deixa o registro na auditoria dela.
func modifyProfile(c *gin.Context) {
	var body modify_profile_req
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var updated *_db.Profile
	err := GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermProfileEdit, tx)
		if err != nil {
			return err
		}
		profile := actor.Profile

		updates := map[string]interface{}{}
		if body.Username != nil {
			// Username tem rota própria (PATCH /user/profile/username): senha, captcha e passkey.
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		if body.Name.Set {
			if body.Name.Null {
				updates["name"] = nil
			} else {
				name := normalizeText(body.Name.Value)
				if strings.ContainsAny(name, "\n\t") || utf8.RuneCountInString(name) > 50 {
					return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
				}
				if name == "" {
					updates["name"] = nil
				} else {
					updates["name"] = name
				}
			}
		}
		if body.Bio != nil {
			bio := normalizeText(*body.Bio)
			if utf8.RuneCountInString(bio) > 160 {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
			updates["bio"] = bio
		}
		if body.Pronouns != nil {
			pronouns := normalizeText(*body.Pronouns)
			if utf8.RuneCountInString(pronouns) > 30 {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
			updates["pronoun"] = pronouns
		}
		if !body.socials_req.apply(updates) {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		if len(updates) == 0 {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}

		details := _db.AuditDetails{}
		if body.Name.Set {
			details.Name = nameValue(updates["name"])
			details.OldName = profile.Name
		}
		if body.Bio != nil {
			bio, _ := updates["bio"].(string)
			details.Bio, details.OldBio = &bio, &profile.Bio
		}
		if body.Pronouns != nil {
			pr, _ := updates["pronoun"].(string)
			details.Pronouns, details.OldPronouns = &pr, &profile.Pronoun
		}
		if err := db_helpers.UpdateProfileFields(profile.ID, updates, tx); err != nil {
			return err
		}
		if actor.Organization != nil {
			if err := db_helpers.OrganizationAudit(tx, actor.Organization.ID, user.ID, db_enums.OrganizationAuditProfileUpdated, details); err != nil {
				return err
			}
		}
		updated, err = db_helpers.GetProfileByID(profile.ID, tx)
		if err != nil || updated == nil {
			return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

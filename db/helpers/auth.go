package db_helpers

import (
	"net/http"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"

	. "hauz.dev/api/db/tables"
	. "hauz.dev/api/extra/errorz"
)

func ValidateSessionToken(token extra.SessionToken, expected []extra.SessionTokenType, data *gorm.DB) (bool, *extra.SessionToken) {
	var database = getReadDB(data)

	var satisfiesExpected bool = false
	for _, t := range expected {
		if token.Type == t {
			satisfiesExpected = true
			break
		}
	}
	if !satisfiesExpected {
		return false, nil
	}

	if token.Type == extra.SessionTokenTypeUser {
		if token.UserId == nil || token.Id == 0 || token.Token == "" {
			return false, nil
		}
		usr_session, err := GetUserSession(*token.UserId, token.Id, token.Token, database)
		if err != nil || usr_session == nil {
			return false, nil
		}
		return true, &token
	}

	// Se não houver validação específica para o tipo de token, considere-o inválido
	return false, nil
}

type AuthUOOT string

var (
	AuthUOOTNone AuthUOOT = "None"
	AuthUOOTUser AuthUOOT = "User"
	AuthUOOTOrg  AuthUOOT = "Organization"
)

type AuthUserOrOrgType struct {
	Type               *AuthUOOT
	Profile            *Profile
	HasProfilePerms    *bool
	Organization       *Organization
	OrganizationMember *OrganizationMember
}

func GetProfileFromUserOrOrganizationWithPerm(user *User, org_id *uint64, org_perm db_enums.OrganizationRolePerm, data *gorm.DB) (*AuthUserOrOrgType, error) {
	var db = getReadDB(data)
	var truh bool = true
	if user == nil {
		return nil, &TypedTxErr{Status: http.StatusUnauthorized, Code: api_errors.NeedsLogin}
	}
	if org_id == nil {
		profile, err := GetProfileByUser(user, db)
		if err != nil {
			return nil, err
		}
		if profile == nil {
			return nil, &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NeedsProfile}
		}
		return &AuthUserOrOrgType{Type: &AuthUOOTUser, Profile: profile, HasProfilePerms: &truh, Organization: nil, OrganizationMember: nil}, nil
	} else {
		org, err := GetOrganizationByID(*org_id, db)
		if err != nil {
			return nil, err
		}
		if org == nil {
			return nil, &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.InvalidOrganization}
		}
		member, err := GetOrganizationMemberByUserAndOrganization(user, org, db)
		if err != nil {
			return nil, err
		}
		if member == nil || member.Status != "accepted" {
			return nil, &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.Forbidden}
		}
		if org.IsSuspended() && !member.Staff {
			return nil, &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.Suspended}
		}
		if org_perm != 0 && !UserHaveOrganizationPerm(user, org, org_perm, db) {
			return nil, &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoOrganizationPerm}
		}
		profile, err := GetProfileByOrganization(org, db)
		if err != nil {
			return nil, err
		}
		if profile == nil {
			return nil, &TypedTxErr{Status: http.StatusNotFound, Code: api_errors.InvalidOrganization}
		}
		allowed := true
		return &AuthUserOrOrgType{Type: &AuthUOOTOrg, Profile: profile, HasProfilePerms: &allowed, Organization: org, OrganizationMember: member}, nil
	}
}

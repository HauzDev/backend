// Package orgaccess guarda a regra comum de visibilidade (allow/block list) de membros e cargos.
package orgaccess

import (
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const MaxEntries = 100

// List: mode "all" (sem restrição), "allow" ou "block". Em comunidades vale Names; em canais, IDs.
type List struct {
	Mode  string   `json:"mode"`
	Names []string `json:"names,omitempty"`
	IDs   []uint64 `json:"ids,omitempty"`
}

// Body: parte ausente (nula) não é alterada.
type Body struct {
	Communities *List `json:"communities"`
	Channels    *List `json:"channels"`
}

type Response struct {
	Communities List `json:"communities"`
	Channels    List `json:"channels"`
}

func validMode(m string) bool {
	return m == "all" || m == tables.OrgAccessModeAllow || m == tables.OrgAccessModeBlock
}

// Valid confere o formato do corpo antes de abrir transação.
func (b Body) Valid() bool {
	for _, l := range []*List{b.Communities, b.Channels} {
		if l != nil && (!validMode(l.Mode) || len(l.Names) > MaxEntries || len(l.IDs) > MaxEntries) {
			return false
		}
	}
	return b.Communities != nil || b.Channels != nil
}

// Read devolve as listas configuradas diretamente para o membro/cargo.
func Read(tx *gorm.DB, orgID uint64, subject string, subjectID uint64) (*Response, error) {
	resp := &Response{Communities: List{Mode: "all", Names: []string{}}, Channels: List{Mode: "all", IDs: []uint64{}}}
	mode, ids, err := db_helpers.OrgAccessList(orgID, subject, subjectID, tables.OrgAccessTargetCommunity, tx)
	if err != nil {
		return nil, err
	}
	resp.Communities.Mode = mode
	if len(ids) > 0 {
		if err := func() (err error) { resp.Communities.Names, err = db_helpers.ListCommunityNamesByIDs(ids, tx); return }(); err != nil {
			return nil, err
		}
	}
	mode, ids, err = db_helpers.OrgAccessList(orgID, subject, subjectID, tables.OrgAccessTargetChannel, tx)
	if err != nil {
		return nil, err
	}
	resp.Channels.Mode, resp.Channels.IDs = mode, ids
	return resp, nil
}

// Apply grava as listas. Quem já é restrito só concede "allow" dentro do que ele mesmo alcança.
func Apply(tx *gorm.DB, caller *tables.User, orgID uint64, subject string, subjectID uint64, body Body) error {
	own, err := db_helpers.GetOrgAccess(orgID, caller.ID, tx)
	if err != nil {
		return err
	}
	if db_helpers.IsStaffAdmin(caller) {
		own = &db_helpers.OrgAccess{}
	}
	check := func(set *db_helpers.AccessSet, l *List, ids []uint64) error {
		if !set.Restricted() {
			return nil
		}
		if l.Mode != tables.OrgAccessModeAllow {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}
		for _, id := range ids {
			if !set.Can(id) {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
		}
		return nil
	}

	type change struct {
		target string
		mode   string
		ids    []uint64
	}
	var changes []change
	details := tables.AuditDetails{}
	if l := body.Communities; l != nil {
		ids := []uint64{}
		if l.Mode != "all" {
			seen := map[uint64]bool{}
			for _, name := range l.Names {
				community, err := db_helpers.GetCommunityByName(strings.TrimSpace(name), tx)
				if err != nil {
					return err
				}
				if community == nil {
					return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
				}
				if !seen[community.ID] {
					seen[community.ID] = true
					ids = append(ids, community.ID)
				}
			}
		}
		if err := check(&own.Communities, l, ids); err != nil {
			return err
		}
		changes = append(changes, change{tables.OrgAccessTargetCommunity, l.Mode, ids})
		details.Communities = l.Names
		details.CommunitiesMode = &l.Mode
	}
	if l := body.Channels; l != nil {
		ids := []uint64{}
		if l.Mode != "all" {
			seen := map[uint64]bool{}
			for _, id := range l.IDs {
				exists, err := db_helpers.CommunityChannelExists(id, tx)
				if err != nil {
					return err
				}
				if !exists {
					return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
				}
				if !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
		}
		if err := check(&own.Channels, l, ids); err != nil {
			return err
		}
		changes = append(changes, change{tables.OrgAccessTargetChannel, l.Mode, ids})
		details.ChannelsMode = &l.Mode
		for _, id := range ids {
			details.Channels = append(details.Channels, strconv.FormatUint(id, 10))
		}
	}
	for _, ch := range changes {
		if err := db_helpers.SetOrgAccessPolicy(orgID, subject, subjectID, ch.target, ch.mode, ch.ids, tx); err != nil {
			return err
		}
	}
	if subject == tables.OrgAccessSubjectMember {
		details.TargetUserID = &subjectID
	} else {
		details.RoleID = &subjectID
	}
	return db_helpers.OrganizationAudit(tx, orgID, caller.ID, db_enums.OrganizationAuditAccessChanged, details)
}

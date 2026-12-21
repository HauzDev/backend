package db_helpers

import (
	"reflect"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

// RuleState são as regras de um escopo e se quem pergunta já aceitou a versão atual.
type RuleState struct {
	Version  uint64     `json:"version"`
	Rules    []_db.Rule `json:"rules"`
	Accepted bool       `json:"accepted"` // sem regras conta como aceito
}

// GetRuleState lê as regras da comunidade (channelID 0) ou do canal. profileID 0: visitante.
func GetRuleState(communityID, channelID, profileID uint64, data *gorm.DB) (*RuleState, error) {
	db := getReadDB(data)
	var set _db.CommunityRuleSet
	if err := db.Where("community_id = ? AND channel_id = ?", communityID, channelID).Limit(1).Find(&set).Error; err != nil {
		return nil, err
	}
	state := &RuleState{Version: set.Version, Rules: set.Rules, Accepted: len(set.Rules) == 0}
	if state.Rules == nil {
		state.Rules = []_db.Rule{}
	}
	if state.Accepted || profileID == 0 {
		return state, nil
	}
	var n int64
	err := db.Model(&_db.CommunityRuleAcceptance{}).
		Where("community_id = ? AND channel_id = ? AND profile_id = ? AND version = ?", communityID, channelID, profileID, set.Version).
		Count(&n).Error
	state.Accepted = n > 0
	return state, err
}

// RulesPending informa se falta aceitar as regras da comunidade ou do canal para escrever nele.
func RulesPending(communityID, channelID, profileID uint64, data *gorm.DB) (bool, error) {
	for _, scope := range []uint64{0, channelID} {
		state, err := GetRuleState(communityID, scope, profileID, data)
		if err != nil || !state.Accepted {
			return err == nil, err
		}
	}
	return false, nil
}

// SaveRules troca as regras; a versão só sobe quando o conteúdo muda. Devolve se mudou.
func SaveRules(communityID, channelID uint64, rules []_db.Rule, data *gorm.DB) (bool, error) {
	db := getWriteDB(data)
	var set _db.CommunityRuleSet
	if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("community_id = ? AND channel_id = ?", communityID, channelID).Limit(1).Find(&set).Error; err != nil {
		return false, err
	}
	if (len(rules) == 0 && len(set.Rules) == 0) || reflect.DeepEqual(rules, set.Rules) {
		return false, nil
	}
	next := _db.CommunityRuleSet{CommunityID: communityID, ChannelID: channelID, Version: set.Version + 1, Rules: rules, UpdatedAt: time.Now()}
	return true, db.Clauses(clause.OnConflict{UpdateAll: true}).Omit("Community").Create(&next).Error
}

// AcceptRules registra o aceite da versão informada.
func AcceptRules(communityID, channelID, profileID, version uint64, data *gorm.DB) error {
	return getWriteDB(data).Clauses(clause.OnConflict{UpdateAll: true}).Omit("Community", "Profile").
		Create(&_db.CommunityRuleAcceptance{CommunityID: communityID, ChannelID: channelID, ProfileID: profileID, Version: version, AcceptedAt: time.Now()}).Error
}

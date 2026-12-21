package communities_name_rules_routes_group

import (
	"strings"
	"unicode/utf8"

	tables "hauz.dev/api/db/tables"
)

const (
	maxRules           = 30
	maxSubrules        = 20
	maxRuleTitle       = 120
	maxRuleDescription = 1000
)

// cleanRules apara os textos e confere os limites; nested diz se ainda cabem subregras.
func cleanRules(rules []tables.Rule, nested bool) ([]tables.Rule, bool) {
	limit := maxRules
	if !nested {
		limit = maxSubrules
	}
	if len(rules) > limit {
		return nil, false
	}
	out := []tables.Rule{}
	for _, rule := range rules {
		rule.Title, rule.Description = strings.TrimSpace(rule.Title), strings.TrimSpace(rule.Description)
		if rule.Title == "" || utf8.RuneCountInString(rule.Title) > maxRuleTitle || utf8.RuneCountInString(rule.Description) > maxRuleDescription {
			return nil, false
		}
		if len(rule.Subrules) > 0 {
			if !nested {
				return nil, false
			}
			sub, ok := cleanRules(rule.Subrules, false)
			if !ok {
				return nil, false
			}
			rule.Subrules = sub
		} else {
			rule.Subrules = nil
		}
		out = append(out, rule)
	}
	return out, true
}

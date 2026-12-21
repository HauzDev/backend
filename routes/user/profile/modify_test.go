package user_profile_route_group

import "testing"

func TestNormalizeText(t *testing.T) {
	if normalizeText("  a   b \n\n c ") != "a b c" {
		t.Errorf("normalizeText: %q", normalizeText("  a   b \n\n c "))
	}
}

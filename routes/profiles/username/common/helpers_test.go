package profiles_username_common

import (
	"strings"
	"testing"

	tables "hauz.dev/api/db/tables"
)

func TestFollowStatusAndAckText(t *testing.T) {
	if FollowStatus(nil) != nil || FollowStatus(&tables.ProfileFollow{Status: "pending"}) != "pending" {
		t.Error("FollowStatus")
	}
	for text, want := range map[string]bool{"": false, "  ": false, " a ": true, strings.Repeat("é", 500): true, strings.Repeat("é", 501): false} {
		if _, ok := ValidAckText(text); ok != want {
			t.Errorf("ValidAckText(%.10q) = %v", text, ok)
		}
	}
}

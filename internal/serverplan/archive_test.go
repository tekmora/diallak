package serverplan

import (
	"slices"
	"testing"
)

// archivePlan plans the definition for a server that still shows the channel general outside every
// category and has no Archive. A raised run adds MANAGE_CHANNELS to the bot's role.
func archivePlan(t *testing.T, raised bool) Result {
	t.Helper()
	def := loadDef(t)
	s := snapshotOf(t, def)
	s.Categories = slices.DeleteFunc(s.Categories, func(c Category) bool { return c.Name == "Archive" })
	for i := range s.Channels {
		if s.Channels[i].Name == "general" {
			s.Channels[i].Category, s.Channels[i].Access = "", nil
		}
	}
	if raised {
		s.Caller.Permissions = append(slices.Clone(s.Caller.Permissions), "MANAGE_CHANNELS")
		for i := range s.Roles {
			if s.Roles[i].Name == s.Caller.Role {
				s.Roles[i].Permissions = slices.Clone(s.Caller.Permissions)
			}
		}
	}
	res, err := Plan(def, s)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	return res
}

func TestPlan_Positive_RaisedRunArchivesGeneral(t *testing.T) {
	res := archivePlan(t, true)
	if len(res.Refused) != 0 {
		t.Errorf("refused %+v, want none", res.Refused)
	}
	var got []string
	for _, c := range res.Changes {
		got = append(got, string(c.Action)+" "+c.Object)
	}
	// The bot sees general through @everyone alone. Its own entry comes first, or the entry that takes
	// the view from @everyone would hide the channel from the bot before the run is through.
	want := []string{
		"create-category categories[archive]",
		"move-channel channels[general]",
		"set-access channels[general].access[bot]",
		"set-access channels[general].access[everyone]",
		"set-access channels[general].access[moderator]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("changes = %q, want %q", got, want)
	}
}

func TestPlan_Negative_OwnModeDoesNotArchive(t *testing.T) {
	res := archivePlan(t, false)
	for _, object := range []string{"categories[archive]", "channels[general]"} {
		if !slices.ContainsFunc(res.Refused, func(r Refusal) bool {
			return r.Object == object && r.Reason == ReasonOutsideOwnChanges
		}) {
			t.Errorf("%s is not refused as %s: %+v", object, ReasonOutsideOwnChanges, res.Refused)
		}
	}
}

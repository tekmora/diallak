package serverdef

import (
	"slices"
	"testing"
)

func TestArchiveAccess_Positive_CommittedSet(t *testing.T) {
	def := valid(t)
	// The rule finds its channels by this id. Under another one it would check nothing.
	if got := channelOf(t, def, "general").Category; got != archiveCategoryID {
		t.Errorf("general is in category %q, want %q", got, archiveCategoryID)
	}
	for _, f := range Validate(def) {
		if f.Code == CodeArchiveAccess {
			t.Errorf("unexpected archive-access finding on the committed definition: %+v", f)
		}
	}
}

func removeEntry(role string) func(t *testing.T, def *Definition) {
	return func(t *testing.T, def *Definition) {
		ch := channelOf(t, def, "general")
		ch.Access = slices.DeleteFunc(ch.Access, func(a Access) bool { return a.Role == role })
	}
}

func allowOnGeneral(role, right string) func(t *testing.T, def *Definition) {
	return func(t *testing.T, def *Definition) {
		acc := accessOf(channelOf(t, def, "general"), role)
		acc.Allow = append(acc.Allow, right)
		acc.Deny = without(acc.Deny, right)
	}
}

func TestArchiveAccess_Negative_MembersReachTheChannel(t *testing.T) {
	const everyone, interest = "channels[general].access[everyone]", "channels[general].access[interest-home-lab]"
	runPlanted(t, []plantedCase{
		{"the view no longer denied", func(t *testing.T, def *Definition) {
			acc := accessOf(channelOf(t, def, "general"), "everyone")
			acc.Deny = without(acc.Deny, "VIEW_CHANNEL")
		}, CodeArchiveAccess, everyone, "visible"},
		{"no entry for every member", removeEntry("everyone"), CodeArchiveAccess, everyone, "visible"},
		{"the view for an interest role", allowOnGeneral("interest-home-lab", "VIEW_CHANNEL"),
			CodeArchiveAccess, interest, "visible"},
		{"writing without the view for an interest role", allowOnGeneral("interest-home-lab", "SEND_MESSAGES"),
			CodeArchiveAccess, interest, "allows SEND_MESSAGES"},
		{"writing without the view for every member", allowOnGeneral("everyone", "SEND_MESSAGES"),
			CodeArchiveAccess, everyone, "allows SEND_MESSAGES"},
	})
}

func TestArchiveAccess_Negative_ModeratorWrites(t *testing.T) {
	const path = "channels[general].access[moderator]"
	cases := []plantedCase{
		{"no entry for the moderators", removeEntry("moderator"), CodeArchiveAccess, path, "SEND_MESSAGES"},
	}
	for _, right := range []string{
		"CREATE_PRIVATE_THREADS", "SEND_POLLS", "SEND_VOICE_MESSAGES", "USE_EXTERNAL_APPS", "PIN_MESSAGES",
		"CONNECT",
	} {
		cases = append(cases, plantedCase{right + " allowed", allowOnGeneral("moderator", right),
			CodeArchiveAccess, path, ": " + right})
	}
	for _, right := range []string{
		"SEND_MESSAGES", "SEND_MESSAGES_IN_THREADS", "CREATE_PUBLIC_THREADS", "ADD_REACTIONS",
	} {
		cases = append(cases, plantedCase{right + " no longer denied", func(t *testing.T, def *Definition) {
			acc := accessOf(channelOf(t, def, "general"), "moderator")
			acc.Deny = without(acc.Deny, right)
		}, CodeArchiveAccess, path, ": " + right})
	}
	runPlanted(t, cases)
}

func TestArchiveAccess_Boundary_OnlyUnderArchive(t *testing.T) {
	def := valid(t)
	channelOf(t, def, "general").Category = "community"
	allowOnGeneral("everyone", "VIEW_CHANNEL")(t, def)
	for _, f := range Validate(def) {
		if f.Code == CodeArchiveAccess {
			t.Errorf("archive-access finding on a channel outside Archive: %+v", f)
		}
	}
	runPlanted(t, []plantedCase{
		{"a second channel moved in as it is", func(t *testing.T, def *Definition) {
			channelOf(t, def, "lounge").Category = "archive"
		}, CodeArchiveAccess, "channels[lounge].access[everyone]", "visible"},
		// The rules find the category by its id. The entry they require is refused anywhere else, so
		// a rename does not switch them off unnoticed.
		{"the category id renamed", func(t *testing.T, def *Definition) {
			for i := range def.Categories {
				if def.Categories[i].ID == "archive" {
					def.Categories[i].ID = "attic"
				}
			}
			channelOf(t, def, "general").Category = "attic"
		}, CodeBotRights, "channels[general].access[bot]", "VIEW_CHANNEL beyond"},
	})
}

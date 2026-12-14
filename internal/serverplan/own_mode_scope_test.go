package serverplan

import (
	"slices"
	"testing"

	"github.com/tekmora/diallak/internal/serverdef"
)

// hubSetupSnapshot returns a server as the definition gives it, except that
// both supporter roles and the bot's entry on announcements are missing: the
// state the own-mode hub plan of 2026-11-21 refused three changes on.
func hubSetupSnapshot(t *testing.T) *Snapshot {
	t.Helper()
	def := loadDef(t)
	s := snapshotOf(t, def)
	s.Roles = slices.DeleteFunc(s.Roles, func(r Role) bool {
		return r.Name == "Ko-fi supporter" || r.Name == "Patreon supporter"
	})
	s.Caller.Position -= 2
	removeChannelRoleAccess(s, "announcements", s.Caller.Role)
	return s
}

// TestPlan_OwnMode_Positive_DeclaredRolesAndAccess: in own mode the plan
// creates the roles and writes the entries the definition declares.
func TestPlan_OwnMode_Positive_DeclaredRolesAndAccess(t *testing.T) {
	def := loadDef(t)
	res, err := Plan(def, hubSetupSnapshot(t))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if res.Raised {
		t.Fatalf("Raised = true, want own mode")
	}
	if len(res.Refused) != 0 {
		t.Fatalf("refused %d, want 0: %+v", len(res.Refused), res.Refused)
	}
	var got []string
	for _, c := range res.Changes {
		got = append(got, c.Action+" "+c.Object)
	}
	want := []string{
		"create-role roles[supporter-ko-fi]",
		"create-role roles[supporter-patreon]",
		"set-access channels[announcements].access[bot]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("changes = %v, want %v", got, want)
	}
}

// TestPlan_OwnMode_Negative_UndeclaredRefused: a change on a role, a channel
// or an entry the definition does not declare stays outside own changes.
func TestPlan_OwnMode_Negative_UndeclaredRefused(t *testing.T) {
	def := loadDef(t)
	ctx := newPlanContext(def, snapshotOf(t, def), nil)
	cases := []candidate{
		{action: ActionCreateRole, object: "roles[not-declared]", roleID: "not-declared"},
		{action: ActionCreateRole, object: "roles[]"},
		// moderator holds no entry on announcements in the definition.
		{action: ActionSetAccess, object: "channels[announcements].access[moderator]", channelID: "announcements", roleID: "moderator"},
		{action: ActionSetAccess, object: "channels[not-declared].access[bot]", channelID: "not-declared", roleID: "bot"},
		{action: ActionSetAccess, object: "channels[announcements].access[]", channelID: "announcements"},
	}
	for _, c := range cases {
		if got := ctx.checkShapeRefusal(c); got != ReasonOutsideOwnChanges {
			t.Errorf("%s %s: reason %q, want %q", c.action, c.object, got, ReasonOutsideOwnChanges)
		}
	}
}

// TestPlan_OwnMode_Negative_PermissionsOrderChannelsRefused: rights and order
// of roles, and channel or category creation and moves, stay outside own
// changes even for declared objects.
func TestPlan_OwnMode_Negative_PermissionsOrderChannelsRefused(t *testing.T) {
	def := loadDef(t)
	ctx := newPlanContext(def, snapshotOf(t, def), nil)
	cases := []candidate{
		{action: ActionSetRolePermissions, object: "roles[moderator]", roleID: "moderator"},
		{action: ActionSetRoleDisplay, object: "roles[notify-releases]", roleID: "notify-releases"},
		{action: ActionSetRoleOrder, object: "role_order"},
		{action: ActionCreateCategory, object: "categories[staff]"},
		{action: ActionCreateChannel, object: "channels[announcements]", channelID: "announcements"},
		{action: ActionMoveChannel, object: "channels[announcements]", channelID: "announcements"},
	}
	for _, c := range cases {
		if got := ctx.checkShapeRefusal(c); got != ReasonOutsideOwnChanges {
			t.Errorf("%s %s: reason %q, want %q", c.action, c.object, got, ReasonOutsideOwnChanges)
		}
	}
}

// TestPlan_OwnMode_Boundary_CreatedRoleOutOfOrder: a declared role whose
// place in the order is above the roles at the bottom is created, and the
// order step it then needs is refused.
func TestPlan_OwnMode_Boundary_CreatedRoleOutOfOrder(t *testing.T) {
	def := loadDef(t)
	s := snapshotOf(t, def)
	s.Roles = slices.DeleteFunc(s.Roles, func(r Role) bool { return r.Name == "Supporter" })
	s.Caller.Position--
	res, err := Plan(def, s)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(res.Changes) != 1 || res.Changes[0].Object != "roles[supporter]" {
		t.Errorf("changes = %+v, want create-role roles[supporter] alone", res.Changes)
	}
	if len(res.Refused) != 1 || res.Refused[0].Action != ActionSetRoleOrder || res.Refused[0].Reason != ReasonOutsideOwnChanges {
		t.Errorf("refused = %+v, want set-role-order outside-own-changes alone", res.Refused)
	}
}

// TestPlan_OwnMode_Negative_LaterChecksStillRefuse: admitting a declared role
// in own mode does not skip the checks after it. A role that grants
// ADMINISTRATOR stays made-by-hand, and a bot without the right a change
// needs stays lacks-right (ADR-0034).
func TestPlan_OwnMode_Negative_LaterChecksStillRefuse(t *testing.T) {
	t.Run("operator role missing is made by hand", func(t *testing.T) {
		def := loadDef(t)
		s := snapshotOf(t, def)
		s.Roles = slices.DeleteFunc(s.Roles, func(r Role) bool { return r.Name == "Operator" })
		res, err := Plan(def, s)
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}
		assertOwnModeRefusedAs(t, res, "roles[operator]", ReasonMadeByHand)
	})
	t.Run("bot without MANAGE_ROLES lacks the right to create", func(t *testing.T) {
		def := loadDef(t)
		s := hubSetupSnapshot(t)
		drop := func(perms []string) []string {
			return slices.DeleteFunc(slices.Clone(perms), func(p string) bool { return p == "MANAGE_ROLES" })
		}
		s.Caller.Permissions = drop(s.Caller.Permissions)
		for i := range s.Roles {
			if s.Roles[i].Name == s.Caller.Role {
				s.Roles[i].Permissions = drop(s.Roles[i].Permissions)
			}
		}
		res, err := Plan(def, s)
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}
		assertOwnModeRefusedAs(t, res, "roles[supporter-ko-fi]", ReasonLacksRight)
	})
}

func assertOwnModeRefusedAs(t *testing.T, res Result, object, reason string) {
	t.Helper()
	if res.Raised {
		t.Fatalf("Raised = true, want own mode")
	}
	for _, c := range res.Changes {
		if c.Object == object {
			t.Errorf("%s planned as change %+v, want refused %s", object, c, reason)
		}
	}
	for _, ref := range res.Refused {
		if ref.Object == object {
			if ref.Reason != reason {
				t.Errorf("%s refused as %q, want %q", object, ref.Reason, reason)
			}
			return
		}
	}
	t.Errorf("%s not refused, want %s: %+v", object, reason, res.Refused)
}

// TestCompare_Boundary_EmptyDeclaredEntry: a declared entry that allows and
// denies nothing matches a channel without that entry, so own mode does not
// plan it on every run; an entry on the server that sets bits still differs.
func TestCompare_Boundary_EmptyDeclaredEntry(t *testing.T) {
	def := deepCopy(t, loadDef(t))
	for i := range def.Channels {
		if def.Channels[i].ID == "announcements" {
			def.Channels[i].Access = append(def.Channels[i].Access, serverdef.Access{Role: "moderator"})
		}
	}
	s := snapshotOf(t, def)
	res, err := Plan(def, s)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(res.Changes) != 0 || len(res.Refused) != 0 {
		t.Errorf("plan for an empty declared entry: changes %+v, refused %+v; want neither", res.Changes, res.Refused)
	}

	for i := range s.Channels {
		if s.Channels[i].Name == "announcements" {
			s.Channels[i].Access = append(s.Channels[i].Access, Access{Role: "Moderator", Allow: []string{"VIEW_CHANNEL"}})
		}
	}
	res, err = Plan(def, s)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if !slices.ContainsFunc(res.Changes, func(c Change) bool { return c.Object == "channels[announcements].access[moderator]" }) {
		t.Errorf("server entry with bits against an empty declared entry: changes %+v, refused %+v; want set-access", res.Changes, res.Refused)
	}
}

package serverdef

import "fmt"

func (v *validator) checkTicketThreadReader() {
	for _, ch := range v.def.Channels {
		if !ch.PrivateThreads {
			continue
		}
		p := fmt.Sprintf("channels[%s]", ch.ID)
		for _, r := range v.def.Roles {
			if r.Kind == "operator" || r.Kind == "moderator" {
				continue
			}
			eff := granted(v.def, r.ID, ch.ID)
			if _, ok := eff["MANAGE_THREADS"]; ok {
				v.add(CodeTicketThreadReader, fmt.Sprintf("%s.access[%s]", p, r.ID),
					"non-moderator role has effective MANAGE_THREADS in ticket channel")
			}
		}
	}
}

func (v *validator) checkTicketShape() {
	for _, ch := range v.def.Channels {
		if !ch.PrivateThreads {
			continue
		}
		p := fmt.Sprintf("channels[%s]", ch.ID)
		if ch.Type != "text" {
			v.add(CodeTicketShape, p+".type", "ticket channel must have type text")
		}
		if ch.Opens != "start" {
			v.add(CodeTicketShape, p+".opens", "ticket channel must have opens start")
		}
		eff := Effective(v.def, everyoneID(v.def), ch.ID)
		if _, ok := eff["VIEW_CHANNEL"]; !ok {
			v.add(CodeTicketShape, p+".access["+everyoneID(v.def)+"]", "everyone must have VIEW_CHANNEL in tickets")
		}
		if _, ok := eff["CREATE_PRIVATE_THREADS"]; !ok {
			v.add(CodeTicketShape, p+".access["+everyoneID(v.def)+"]",
				"everyone must have CREATE_PRIVATE_THREADS in tickets")
		}
		if _, ok := eff["SEND_MESSAGES_IN_THREADS"]; !ok {
			v.add(CodeTicketShape, p+".access["+everyoneID(v.def)+"]",
				"everyone must have SEND_MESSAGES_IN_THREADS in tickets")
		}
		if _, ok := granted(v.def, everyoneID(v.def), ch.ID)["SEND_MESSAGES"]; ok {
			v.add(CodeTicketShape, p+".access["+everyoneID(v.def)+"]", "everyone must not have SEND_MESSAGES in tickets")
		}
	}
}

// checkModeratorVisibility refuses a channel that a moderator role cannot see: moderators own
// most channels and cannot moderate what they do not see.
func (v *validator) checkModeratorVisibility() {
	for _, r := range v.def.Roles {
		if r.Kind != "moderator" {
			continue
		}
		for _, ch := range v.def.Channels {
			if _, ok := Effective(v.def, r.ID, ch.ID)["VIEW_CHANNEL"]; !ok {
				v.add(CodeModeratorVisibility, fmt.Sprintf("channels[%s].access[%s]", ch.ID, r.ID),
					"a moderator role cannot see the channel")
			}
		}
	}
}

func (v *validator) checkStaffVisibility() {
	for _, ch := range v.def.Channels {
		if !ch.Staff {
			continue
		}
		p := fmt.Sprintf("channels[%s]", ch.ID)
		for _, r := range v.def.Roles {
			if r.Kind == "operator" || r.Kind == "moderator" || r.Kind == "bot" {
				continue
			}
			eff := Effective(v.def, r.ID, ch.ID)
			if _, ok := eff["VIEW_CHANNEL"]; ok {
				v.add(CodeStaffVisibility, fmt.Sprintf("%s.access[%s]", p, r.ID),
					"staff channel visible to unauthorized role")
			}
		}
	}
}

// archiveWriteRights are the rights with which a role adds something to a channel or pins in it.
// CONNECT stands for every voice right: none of them works without it.
var archiveWriteRights = []string{
	"SEND_MESSAGES", "SEND_MESSAGES_IN_THREADS", "CREATE_PUBLIC_THREADS", "CREATE_PRIVATE_THREADS", "ADD_REACTIONS",
	"SEND_POLLS", "SEND_VOICE_MESSAGES", "USE_EXTERNAL_APPS", "PIN_MESSAGES", "CONNECT",
}

// checkArchiveAccess keeps an archived channel closed: a moderator reads it and adds nothing, every
// other role but the operator does not see it. checkBotArchiveChannels holds the bot's part.
func (v *validator) checkArchiveAccess() {
	for i := range v.def.Channels {
		ch := &v.def.Channels[i]
		if ch.Category != archiveCategoryID {
			continue
		}
		for _, r := range v.def.Roles {
			p := fmt.Sprintf("channels[%s].access[%s]", ch.ID, r.ID)
			switch r.Kind {
			case "operator", "bot":
			case "moderator":
				v.checkArchiveModerator(r.ID, ch.ID, p)
			default:
				v.checkArchiveMember(r.ID, ch, p)
			}
		}
	}
}

func (v *validator) checkArchiveModerator(roleID, channelID, path string) {
	rights := granted(v.def, roleID, channelID)
	for _, right := range archiveWriteRights {
		if _, ok := rights[right]; ok {
			v.add(CodeArchiveAccess, path, "a moderator can write in the archived channel: "+right)
		}
	}
}

// checkArchiveMember also refuses an entry that allows a right without the view: a moderator who
// holds the role as well would get that right in the channel.
func (v *validator) checkArchiveMember(roleID string, ch *Channel, path string) {
	if _, ok := Effective(v.def, roleID, ch.ID)["VIEW_CHANNEL"]; ok {
		v.add(CodeArchiveAccess, path, "archived channel visible to a role other than operator, moderator or bot")
	}
	acc := findAccess(ch.Access, roleID)
	if acc == nil {
		return
	}
	for _, right := range acc.Allow {
		if right != "VIEW_CHANNEL" {
			v.add(CodeArchiveAccess, path, "entry in archived channel allows "+right)
		}
	}
}

func (v *validator) checkFirstAnswer() {
	for _, ch := range v.def.Channels {
		p := fmt.Sprintf("channels[%s]", ch.ID)
		if ch.Type != "forum" && len(ch.Tags) > 0 {
			v.add(CodeFirstAnswer, p+".tags", "non-forum channel must not carry tags")
		}
		if ch.Type == "forum" && len(ch.Tags) > MaxForumTags {
			v.add(CodeFirstAnswer, p+".tags", "forum channel exceeds 20 tags limit")
		}
		if !ch.FirstAnswer {
			continue
		}
		if ch.Type != "forum" {
			v.add(CodeFirstAnswer, p+".type", "first_answer channel must be forum")
		}
		v.checkFirstAnswerTagsAndBot(p, ch)
	}
}

func (v *validator) checkFirstAnswerTagsAndBot(path string, ch Channel) {
	optInCount := 0
	for _, tag := range ch.Tags {
		if tag.OptIn {
			optInCount++
			if tag.Moderated {
				v.add(CodeFirstAnswer, fmt.Sprintf("%s.tags[%s]", path, tag.Name),
					"opt_in tag must have moderated false")
			}
		}
	}
	if optInCount != 1 {
		v.add(CodeFirstAnswer, path+".tags", "first_answer forum must have exactly one opt_in tag")
	}
	botRole := findRoleByKind(v.def.Roles, "bot")
	if botRole != nil {
		eff := Effective(v.def, botRole.ID, ch.ID)
		needed := []string{"VIEW_CHANNEL", "READ_MESSAGE_HISTORY", "SEND_MESSAGES_IN_THREADS"}
		for _, perm := range needed {
			if _, ok := eff[perm]; !ok {
				v.add(CodeFirstAnswer, fmt.Sprintf("%s.access[%s]", path, botRole.ID),
					fmt.Sprintf("bot missing %s in first_answer forum", perm))
			}
		}
	}
}

func findRoleByKind(roles []Role, kind string) *Role {
	for i := range roles {
		if roles[i].Kind == kind {
			return &roles[i]
		}
	}
	return nil
}

func (v *validator) checkVoiceClosed() {
	for _, ch := range v.def.Channels {
		if ch.Type != "voice" {
			continue
		}
		p := fmt.Sprintf("channels[%s].access[%s]", ch.ID, everyoneID(v.def))
		eff := granted(v.def, everyoneID(v.def), ch.ID)
		if _, ok := eff["CONNECT"]; ok {
			v.add(CodeVoiceClosed, p, "everyone must not have effective CONNECT in voice channel")
		}
		if _, ok := eff["USE_VAD"]; ok {
			v.add(CodeVoiceClosed, p, "everyone must not have effective USE_VAD in voice channel")
		}
	}
}

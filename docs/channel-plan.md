# Channel plan

This page is the channel and category plan of the replan of 2026-11-19, step 2
([product](product.md)). It compares the hub as it was read with
[`server/definition.json`](../server/definition.json) and names every channel
it keeps, adds, moves or retires.

**Nothing is applied to the server yet.** The definition holds step 2 of the
[order of application](#order-of-application): the category Archive, `general`
under it and the narrower limit on the bot's entry. The comparison below is
with the definition as it was at the read, before that step. A change of the
definition goes through the one apply path of
[ADR-0010](adr/0010-bot-rights-and-apply-path.md) only after it was judged.
The path creates, moves and sets access, and it deletes nothing
([Applying the server definition](server-apply.md), "What a plan holds").

## In short

- **The hub already had the shape of the definition at the read.** All six
  categories and 15 of its 16 channels were there; the sixteenth, `tickets`, is
  hidden from the bot by design. One channel was there that the definition did
  not hold: `general`.
- **The decided shape stays.** A product gets a tag in the support forum, not
  a channel. Topic areas and language rooms open at a threshold
  ([Server definition](server-definition.md), "In short").
- **Four changes.**
  1. One chat room: the server's system messages go to `lounge`, and
     `general` moves to a new category, Archive.
  2. The support forum is where rule-based answers appear (replan step 3).
     Each automated answer offers the `tickets` channel.
  3. Every channel gets its topic from the purpose the definition gives it;
     today no channel has a topic.
  4. Archive holds what is retired. `general` there is read-only, visible to
     moderators and to the bot with view only, and never deleted by this plan.
- **Order:** create, then move, then archive. A deletion needs its own
  decision and is not part of this plan.

## The read

The hub was read on 2026-11-19 at 15:56 UTC through the bot that is connected
to it, with three read requests (server, roles, channels) and no write. The
read kept names and permission entries only, no id and no member data; it is
kept outside this repository (SHA-256 `dbbd0043e506`).

A read through Discord's channel list returns only the channels the reading
bot can view. A channel the bot cannot see is therefore "not returned", not
"absent".

<!-- markdownlint-disable MD013 -->
| Category | Channel | Type | In the definition | Read |
| :--- | :--- | :--- | :--- | :--- |
| (none) | `general` | text | no | returned; the server's system channel |
| Start | `rules` | text | yes | returned; members cannot write |
| Start | `announcements` | announcement | yes | returned; members cannot write |
| Community | `support` | forum | yes | returned |
| Community | `lounge` | text | yes | returned |
| Community | `tickets` | text | yes | not returned; the definition denies the bot the view |
| Areas | `home-lab`, `media-video`, `games`, `ai-news-tools` | text | yes | returned; each visible to its interest role and moderators |
| Languages | `espanol`, `francais`, `deutsch`, `italiano` | text | yes | returned; each visible to its language role and moderators |
| Events | `Events` | voice | yes | returned; members cannot connect |
| Staff | `mod-queue`, `mod-log` | text | yes | returned; moderators only |
| ? | `moderator-only` | ? | no | not returned |
| ? | `cauda-alerts` | ? | no | not returned |
<!-- markdownlint-enable MD013 -->

No channel carries a topic. The forum tags were not part of the read.

### Differences besides `general`

The read shows three more differences from the definition. A plan run will list
them next to the steps below, and each is judged with them:

- **`tickets` is hidden.** Compare reports `channel-not-visible` for
  `channels[tickets]` with the detail `hidden from the bot by the definition`.
  This is expected because the definition denies the bot the view. The plan
  holds no step for it: only the detail `missing or hidden` leads to a create
  step. Accept the line only when the detail is exactly
  `hidden from the bot by the definition`. A `missing or hidden` detail for
  `tickets` is outside the lists and stops the unit.
- **`announcements` lacks the bot's entry.** The definition lets the bot's
  role view and write there, for releases and advisories; the hub has only the
  entry that keeps members from writing. A plan run holds a `set-access` step
  for it.
- **Three roles have other names or are missing.** The hub's bot role is
  called "Bots"; the definition calls it "Diallak". Compare reports a
  `role-name` difference for a person to settle. "Ko-fi supporter" and
  "Patreon supporter" are missing, so a plan run holds a `create-role` step
  for each. Apply creates them hidden, with no rights and nothing attached,
  as [ADR-0024](adr/0024-supporter-roles-from-funding-platforms.md) decides;
  the operator then maps the Ko-fi and Patreon integrations to them.

## The target layout

"Rule answers" says whether a rule-based answer of replan step 3 appears in
the channel. "Projects" says which projects the channel serves; "all" means
every project in [Projects](#projects).

<!-- markdownlint-disable MD013 -->
| Category | Channel | Type | Purpose | Who writes | Projects | Rule answers | Change |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Start | `rules` | text | The server rules with links to the code of conduct, the privacy notice and the imprint | operator | all | no | topic |
| Start | `announcements` | announcement | Own releases and security advisories | bot, operator | all | no | topic |
| Community | `lounge` | text | One relaxed room for everything around the projects; receives the system messages | members | all | only to `/ask` | topic, system messages |
| Community | `support` | forum | Questions, one post each | members | each by its tag | yes, on posts that carry the tag "Automated answer" | topic, project tags |
| Community | `tickets` | text | The private path to the operator, one private thread each | nobody in the channel; members in their own thread | all | no; every automated answer points here | topic |
| Areas | four topic rooms | text | As the definition states | members with the interest role | all | only to `/ask` | topic |
| Languages | four language rooms | text | Social rooms; support stays in English | members with the language role | all | only to `/ask` | topic |
| Events | `Events` | voice | Scheduled events only | members, during an event | all | no | none |
| Staff | `mod-queue` | text | Cases the platform's filter flagged | bot | all | no | topic |
| Staff | `mod-log` | text | The trail of moderator actions | bot | all | no | topic |
| Archive (new) | `general` | text | Retired; kept for its history | nobody | none | no | moved, read-only |
<!-- markdownlint-enable MD013 -->

`/ask` answers wherever a member uses it, visible only to that member
(`automation[ask-command]` in the definition). The bot does not answer chat
it was not asked in: an answer nobody asked for is noise in a room meant for
people.

### Archive

The new category holds what the hub no longer uses, so that nothing has to be
deleted to tidy up. The access entry of `general`: `@everyone` may not view;
moderators may view and read the history, and may not write; the bot's role
may view only, with no history, writing or deleting, so `Remove message`
deletes no member's message there. A moderator can still add to a reaction
that is already on a message, because Discord asks only for the history right
there ([Create Reaction][create-reaction]). The bot's view entry lets the read
return `general`. Archive has no access entry of its own, so
`@everyone`'s base view lets the read return it too. Compare checks the move
and entry, and no later plan proposes a second Archive. A channel moved here
keeps its messages.

[create-reaction]: https://docs.discord.com/developers/resources/message#create-reaction

### Channels this plan does not touch

- `moderator-only` and `cauda-alerts` were named in an earlier list and not
  returned by the read. Either they are gone or the reading bot cannot see
  them. They stay as they are until a read that can see them says what they
  are; `cauda-alerts` belongs to the cluster's own bot, not to this
  definition.
- No product channel is added. A product gets a channel only as an area,
  once it passes a threshold.

## Projects

The support forum carries one tag per project. A project here is every
public, active product repository of the fleet's organisations, since the
hub's invite goes into each of their READMEs (replan step 5). A tag also names
the documentation that rule-based answers for that project quote from (step
3): the repository's `docs/` folder on its default branch, or its README where
it has no `docs/` folder.

<!-- markdownlint-disable MD013 -->
| Tag | Repository | Default branch | Docs source for rule answers |
| :--- | :--- | :--- | :--- |
| Diallak | [tekmora/diallak](https://github.com/tekmora/diallak) | `main` | `docs/` |
| Epitrop | [tekmora/epitrop](https://github.com/tekmora/epitrop) | `main` | `docs/` |
| Amussis | [plurano/amussis](https://github.com/plurano/amussis) | `main` | `docs/` |
| Horistes | [plurano/horistes](https://github.com/plurano/horistes) | `main` | `docs/` (decision records only) |
| Saeptum | [plurano/saeptum](https://github.com/plurano/saeptum) | `main` | `docs/` (decision records only) |
| Tornus | [plurano/tornus](https://github.com/plurano/tornus) | `main` | `docs/` (decision records only) |
| Cistula | [plurano/cistula](https://github.com/plurano/cistula) | `main` | `docs/` (decision records only) |
| Peritia | [plurano/peritia](https://github.com/plurano/peritia) | `main` | `docs/` (decision records and research only) |
| VMAFx | [vidiko/vmafx](https://github.com/vidiko/vmafx) | `master` | `docs/` |
| Pelorus | [vidiko/pelorus](https://github.com/vidiko/pelorus) | `master` | `docs/` |
| SnatchArr | [lusoris/SnatchArr](https://github.com/lusoris/SnatchArr) | `main` | `docs/` |
| Rhizomorph | [lusoris/rhizomorph](https://github.com/lusoris/rhizomorph) | `main` | `docs/` |
| Embodied | [lusoris/embodied](https://github.com/lusoris/embodied) | `main` | `docs/` |
<!-- markdownlint-enable MD013 -->

The forge was read on 2026-11-19: all 13 are public and none is archived. The
two VMAFx repositories moved to the vidiko organisation; their old addresses
redirect (forge read 2026-11-20). Forks and supporting repositories give no tag
of their own; they fold into the tag of the product they serve (the vidiko
organisation's patch, contribution and Homebrew tap repositories into VMAFx). A
private or parked repository gets no tag. A product without a release gets its
row and its tag with its first release; `vidiko/alveus` and `vidiko/torcul` have
none yet (forge read 2026-11-21). The definition carries the 13 tags, and
`TestDefinition_Positive_SupportForumHasAProductTagPerRepository` fails when one
is missing. Every trigger repository in `rules/triggers.json` is one of these
13, and `TestRuleTable_Positive_TriggerRepositoriesInChannelPlan` fails when one
is not.

A forum holds at most 20 tags (Discord API documentation, channel resource,
`available_tags`, read at commit `9b737ec51ee8`). The definition gives the
forum 18 (one "Automated answer", four languages, 13 projects), so two are
left. The validator refuses a 21st (`MaxForumTags` in
`internal/serverdef/serverdef.go`).

## Order of application

The undo steps below name what a person restores and what stays.

1. **System messages to `lounge`.** The operator sets the server's system
   messages channel by hand, once, before `general` is hidden; otherwise
   join messages would land in a channel nobody sees. The apply path has no
   action for it. The operator also looks whether `general` is a default
   channel of the server's onboarding and takes it out there. The hub does not
   use onboarding, and neither the compare nor the plan reads it, but Discord
   may refuse to hide a channel that onboarding shows to every member.
2. **Definition change.** One pull request adds the category Archive and the
   channel `general` under it with the access entry above. The same pull request
   extends `botChannelCeiling` in `internal/serverdef/validate_bot.go` to allow
   the bot's role entry `VIEW_CHANNEL` and nothing else in a channel under
   Archive. Its tests show that this view entry passes there, that a second
   right such as `READ_MESSAGE_HISTORY` is refused in that entry, and that the
   same view entry is refused on a plain text channel outside Archive. The
   validator also refuses a channel under Archive whose bot entry does not
   allow the view or does not deny `MANAGE_MESSAGES`
   (`checkBotArchiveChannels`).
3. **Compare and plan.** Both runs, and the apply, use an image built from a
   commit that holds this definition, because the definition is built into the
   binary. Before the plan, a compare run lists every
   difference, among them entries on `general` for single members or other
   roles; the plan prints its steps only. The operator writes down the channel
   id of `general` and every permission entry it has, outside this repository,
   because the plan names channels by name and apply replaces the entries of
   the three roles. This record is made once, before the first plan; every
   later start of the unit keeps it.

   The plan run of the cluster's run templates then reads the hub and
   prints the plan and its digest: `create-category` for Archive,
   `move-channel` for `general`, one `set-access` line for each of its three
   entries (the bot, `@everyone`, the moderator role), and the steps for the
   differences listed under [The read](#differences-besides-general). A plan
   line that is in neither list stops the unit, and so does a compare line that
   none of these steps settles and The read does not list. So does a plan
   that lacks the line for something the compare still shows as open on Archive
   or `general`. A compare that lists `general` as `channel-extra` came from an
   image without this definition: the operator puts the right image in place.
   Every other line that stopped the unit is settled by a person, on the server
   or by a change of the definition. After each stop the operator switches
   **Manage Channels** off again if it is on, and the unit starts again with the
   compare. Nothing open on Archive and `general` means that the server already
   matches there; the plan then holds no line for them.

   Before this run the operator switches **Manage Channels** on for the bot's
   role: with its four own rights the bot creates no category and moves no
   channel, and the plan refuses both
   ([Applying the server definition](server-apply.md)). A plan with a refusal
   is not applied. The plan holds the bot's own entry on `general` before the
   entry that hides the channel from `@everyone`, so the bot sees the channel
   until the run is through.
4. **Judgement.** The plan, its digest and the compare output are judged
   before the run that applies the plan, and the server owner confirms the
   digest and that `general` still has the channel id written down.
5. **Apply.** The apply run takes that digest and nothing else. After it the
   operator switches **Manage Channels** off again on the bot's role, and does
   the same when the unit stops at step 3, when the plan is refused or not
   approved, or when the apply fails. After a failed apply, some steps may be
   done. The unit starts again with the compare and keeps the record from
   step 3; the new plan holds only what is still missing.
6. **Compare.** A compare run afterward shows no difference for Archive and
   `general`, and the channel under Archive has the id written down. The read
   returns both: `general` through the bot's view entry and Archive through
   `@everyone`'s base view. The bot role's `role-name` difference under
   [The read](#differences-besides-general) remains until a person settles it.
   The expected `tickets` line remains too.
7. **By hand.** Channel topics and the forum's project tags, because apply
   does not write them ([Applying the server definition](server-apply.md),
   "How a plan is applied"). Before changing the tags, the operator writes
   down the forum's live tag list, with names and order. A later apply action
   can take this over.

Undoing (keep this version of the list at hand, because the reverts below take
it out of the page):

- The operator sets the system messages channel back by hand.
- Revert the pull request that added the `archive-access` check, then the
  definition pull request, both in one change: the check and its tests use the
  category and the channel, so the code does not build with the second revert
  alone. Every later compare, plan and apply uses an image built from the
  reverted commit; an older one would plan the move to Archive again. A later
  apply run takes back none of
  the server changes listed below: the reverted definition does not describe
  the old state of `general`. The bot's `announcements` entry stays: the
  definition required it before this change and still requires it after the
  revert.
- Move `general` back into no category by hand. Set each of its permission
  entries back to what was written down before the plan, and remove an entry
  only where there was none.
- Undo the funding integration mappings by hand. The empty category Archive
  and the two created roles stay unless a separate decision deletes them;
  apply deletes nothing.
- Clear the channel topics set by hand, since the read found none, and restore
  the forum tags by hand from the saved list.

## Open points

- **Docs source of five libraries.** The `docs/` folders of Horistes,
  Saeptum, Tornus, Cistula and Peritia hold decision records only, so a rule
  answer for them would quote a decision record. Whether their README serves
  instead is open until their first trigger is written.
- **Two tags left.** A new product repository past the 18th tag needs a
  decision on which tags to merge.
- **The two unseen channels.** `moderator-only` and `cauda-alerts`, until a
  read can see them.
- **Topics and tags as data.** Whether the apply path learns to set channel
  topics, forum tags and the system channel, or these stay a hand step.
- **The bot role's name.** The server calls the bot's role "Bots"; the
  definition calls it "Diallak". The naming step, set aside for now, settles
  the name once for both.

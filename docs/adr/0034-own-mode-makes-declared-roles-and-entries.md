# ADR-0034: Own mode makes declared roles and entries

- **Status**: Accepted
- **Date**: 2026-12-14
- **Authors**: Maintainers
- **Supersedes in part**:
  [ADR-0031](0031-a-person-sets-the-bot-entry-on-rules.md)

## Context

The own-mode hub plan of 2026-11-21 refused three changes as
`outside-own-changes`: creating the roles `supporter-ko-fi` and
`supporter-patreon`, and the bot role's entry on `announcements`. The
[planner](../../internal/serverplan/plan.go) then admitted in own mode only the
invite, the server settings, and the entry of an area's role on that area's
channel. Every other change needed a raised run or a person. The operator
decided on 2026-12-14 that the bot makes these changes itself.

## Decision

In own mode, the planner also admits two actions, each only for an object the
[definition](../../server/definition.json) declares:

- `create-role` for a role the definition holds.
- `set-access` for an entry the definition holds on that channel.

The other checks still run after this one. A role that grants `ADMINISTRATOR`
is still `made-by-hand`. A right the bot does not hold at the step is still
`lacks-right`. The bot never gives a right it does not hold.

These stay outside own changes: `set-role-permissions`, `set-role-display`,
`set-role-order`, `create-category`, `create-channel` and `move-channel`. A
created role lands below every role on the server. For a missing role whose
place in `role_order` is higher, the plan holds its creation and refuses the
order step it then needs
(`TestPlan_OwnMode_Boundary_CreatedRoleOutOfOrder`). A plan with a refusal is
not applied, so no role is created: a person creates that role by hand at its
place, then plans again.

## Supersedes

The records stand otherwise. This record replaces this statement:

- ADR-0031, "Consequences": "The bot's entry on `announcements` remains
  refused in own mode until a person sets it as the definition gives it."

## Consequences

The own-mode plan for the hub creates both supporter roles at the bottom of
the list, in the definition's order: Ko-fi supporter above Patreon supporter,
both without rights. It writes the bot's entry on `announcements`: allow View
Channel and Send Messages, deny nothing
(`TestPlan_OwnMode_Positive_DeclaredRolesAndAccess`). The apply keeps plan,
then judge, then apply. A change on an object the definition does not declare
stays refused (`TestPlan_OwnMode_Negative_UndeclaredRefused`). Rights, display
and order of a role stay refused too
(`TestPlan_OwnMode_Negative_PermissionsOrderChannelsRefused`).

## Alternatives considered

- **A person makes the roles and the entry by hand.** This was the hand card of
  2026-11-21. Rejected by the operator on 2026-12-14: the bot already holds the
  rights the changes need.
- **Raise the bot role for one run.** Rejected: a raised run admits every
  change the definition holds, and a missed switch-off leaves an extra right
  ([ADR-0031](0031-a-person-sets-the-bot-entry-on-rules.md)).

## Open points

None.

## Decided in this record

In own mode, the bot creates the roles and writes the channel entries the
definition declares. Rights, display and order of a role, and channels and
categories, stay outside own changes.

## References

- [ADR-0031](0031-a-person-sets-the-bot-entry-on-rules.md).
- [Planner](../../internal/serverplan/plan.go),
  [definition](../../server/definition.json), and
  [A server the bot is already on](../server-apply.md#a-server-the-bot-is-already-on).
- Operator decision of 2026-12-14 (paraphrased; ledger id
  `diallak-bot-does-hub-setup-20261214`).

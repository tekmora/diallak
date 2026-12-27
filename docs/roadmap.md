# Roadmap

The full scope of version 0.10, what stays out and the replan of 2026-11-19 are
in the [product definition](product.md).

## What 0.10 adds, and what comes after

- **Thanks to supporters (0.10):** a cosmetic role from the funding platforms
  and a public credit in plain text
  ([issue 196](https://github.com/tekmora/diallak/issues/196)). The credit is
  on a page the operator keeps outside the repository, names only with the
  supporter's consent, release notes link it and never name anyone
  ([issue 125](https://github.com/tekmora/diallak/issues/125)). Nothing is
  sold: the perks are a thank-you only, there is no priority support, and
  early builds are announced to everybody.
- **Wishes and polls (after 0.10):** they belong to a shared core the projects
  plan to use from every channel, and the bot will be its Discord adapter. The
  core does not exist yet; wishes and polls ship in the first minor release after
  it does.
- **Tickets** stay with the operator: the bot does not read the ticket threads.

## Decisions so far

<!-- markdownlint-disable MD013 -->
| Topic | Decision |
| :--- | :--- |
| Language and library | Go with disgo |
| Server | One hub server; the guild is configuration, not code |
| Auto-answers, version 1 | No AI model: a trigger table answers common questions from the projects' documentation, cited excerpts answer the rest, and every answer names the ticket channel ([ADR-0028](adr/0028-version-1-answers-without-a-model.md)). |
| Model path | Built and off: the guardrail policy, the receipt and the embeddings ([ADR-0013](adr/0013-guardrail-policy-and-receipt.md), [ADR-0022](adr/0022-embeddings-for-paraphrased-questions.md)) stay in the code, unused in version 1 |
| Discord application | The existing bot application and its token are reused |
| Community questions | GitHub Discussions for searchable answers, the hub for live chat; the bot links them |
| Moderation | The platform's AutoMod filters spam and obvious abuse, people decide unclear cases, and the bot does not read messages for moderation ([ADR-0005](adr/0005-moderation-and-escalation.md)) |
| Compliance | Discord's developer terms and policy, GDPR, and the transparency duty of EU AI Act Art. 50; the role under that act is assessed in [ADR-0006](adr/0006-ai-act-role.md) |
<!-- markdownlint-enable MD013 -->

The target state of the server itself, its roles, channels and permissions, is
data with a validator: [Server definition](server-definition.md).
It has not been applied to a server. The commands that read the server,
compare it, plan the changes and apply one plan are built and were never run
against Discord: [Applying the server definition](server-apply.md). The plan for
the hub's channels and categories, from a read of the hub, is
[Channel plan](channel-plan.md); none of it is applied.

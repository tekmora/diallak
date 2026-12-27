---
hide:
  - navigation
  - toc
---
<!-- markdownlint-disable MD013 MD033 MD041 -->

<div class="vx-hero" markdown>

<div class="vx-hero__intro" markdown>

# Diallak

Diallak is the community bot of the
[Lusoris Discord hub](https://discord.gg/xrNmh56vb7), written in Go with disgo.
It serves that one server only and answers from the projects' documentation
without an AI model.

[Try it](getting-started.md){ .md-button .md-button--primary }
[What it does](product.md){ .md-button }

</div>

<div class="vx-hero__command" markdown>

Run the retrieval evaluation without a Discord token

```bash
go test -v ./internal/eval -run TestSnatchArrEval
```

</div>

</div>

**Status: built, not live.** The functions of version 0.10 are built and tested
against a fake Discord only; the new channel layout is still planned. The
supporter roles stay off until a deployment switches them on; see the
[product definition](product.md) and the [roadmap](roadmap.md).

## Start here

<div class="vx-steps" markdown>

1. **[Run the evaluation](getting-started.md)** locally in about one second with
   Go alone and no Discord token.
2. **[Read the scope](product.md)** to see what version 0.10 contains and what
   stays out.
3. **[Configure the bot](configuration.md)** with its required variables, secret
   files and documentation directory.
4. **[Deploy and verify](hosting.md)** the signed container image and follow the
   [live test](live-test.md) at cutover.

</div>

## What it does

<div class="grid cards" markdown>

- **[Answers from the docs](rule-answers.md):** `/ask` and opted-in support
  forum posts reply with fixed rule text or cited excerpts, with no AI model in
  version 1.
- **[Bug reports](adr/0001-architecture-and-boundaries.md):** `/bug` returns a
  prefilled new-issue link for the member to submit under their own GitHub
  account, without calling GitHub.
- **[Areas](adr/0011-area-roles-from-member-choice.md):** `/areas` lets each
  member choose and drop their own interest, language and notification roles.
- **[Moderation](moderator-guide.md):** Moderators act only with
  `Remove message` and `/timeout` and give a reason, and the bot keeps a 90-day
  trail.
- **[News and discussions](adr/0019-news-posts.md):** The bot posts own
  releases and security advisories as they happen, daily feed digests per area
  and new Q&A or Ideas discussions.

</div>

## How an answer is made

![Answer flow from question through trigger table and excerpts to reply or refusal](assets/answer-path.light.svg#only-light)
![Answer flow from question through trigger table and excerpts to reply or refusal](assets/answer-path.dark.svg#only-dark)

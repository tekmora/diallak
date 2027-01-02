---
hide:
  - navigation
  - toc
---
<!-- markdownlint-disable MD013 MD033 MD041 -->

<div class="vx-hero" markdown>

<div class="vx-hero__intro" markdown>

# Try Diallak locally

Diallak answers questions with links to project documentation. The bot is
**not live in the [Lusoris Discord hub](https://discord.gg/xrNmh56vb7) yet**.
Try the local search without a bot token or an AI model.

[Run the evaluation](getting-started.md#run-the-evaluation){ .md-button .md-button--primary }
[How answers work](rule-answers.md){ .md-button }

</div>

<div class="vx-hero__art" markdown>

![Diallak, answers with sources: the harbour information booth](assets/brand/hero.png)

</div>

</div>

**Stable image.** [Version 0.4.2](https://github.com/tekmora/diallak/releases/tag/v0.4.2)
answers `/ask` from project documentation. Copy the digest from the release,
[verify the image](verify-release.md) and follow its
[hosting guide](https://github.com/tekmora/diallak/blob/v0.4.2/docs/hosting.md).
The two SBOM files list the software in the Linux images for AMD64 and ARM64.

**Current source.** The stable image predates `/areas`, `/bug`, moderation
commands, news posts, discussion announcements, rule-based answers and first
answers in the support forum. To try those features, check out
[`main`](https://github.com/tekmora/diallak/tree/main) and run
`go build -o bin/diallak ./cmd/diallak` from the repository root, then
[configure the bot](configuration.md). Where that guide runs `diallak`,
run `./bin/diallak` from the repository root instead.

[Version 0.10](product.md#version-010) covers work that is not in 0.4.2,
and the [roadmap](roadmap.md) lists what comes next. Testing
has used a [simulated Discord server](https://github.com/tekmora/diallak/blob/main/internal/discord/run_gateway_test.go).
The [live trial](live-test.md) and channel migration are still ahead.
Supporter roles [stay off by default](product.md#version-010).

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

## What the current source supports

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

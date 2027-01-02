<!-- markdownlint-disable MD013 MD033 MD041 -->
<div align="center">

# Diallak

Diallak is a Discord bot that answers questions with links to project documentation.

**The bot is not live in the Lusoris Discord yet.** You can try it locally.

[![Latest release](https://img.shields.io/github/v/release/tekmora/diallak?style=for-the-badge&labelColor=111a35)](https://github.com/tekmora/diallak/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/tekmora/diallak/ci.yml?branch=main&label=CI&style=for-the-badge&labelColor=111a35)](https://github.com/tekmora/diallak/actions/workflows/ci.yml)
[![Licence: EUPL-1.2](https://img.shields.io/badge/licence-EUPL--1.2-3b82f6?style=for-the-badge&labelColor=111a35)](LICENSE)

<picture>
  <source media="(max-width: 600px)" srcset="docs/assets/brand/readme-phone.png">
  <img src="docs/assets/brand/readme.png" width="100%" alt="Diallak, answers with sources. A harbour information booth with an open book and a service bell.">
</picture>

[Try it locally](#try-it) | [Documentation](https://tekmora.github.io/diallak/) | [Discord hub](https://discord.gg/xrNmh56vb7) | [Releases](https://github.com/tekmora/diallak/releases)

</div>
<!-- markdownlint-enable MD013 MD033 MD041 -->

Try the [SnatchArr evaluation](docs/getting-started.md) without a Discord
token. The bot is written in [Go](https://go.dev/) with
[disgo](https://github.com/disgoorg/disgo). It finds answers in a local index
and runs without an AI model.

**Stable image.** [Version 0.4.2](https://github.com/tekmora/diallak/releases/tag/v0.4.2)
answers `/ask` from project documentation. Copy the digest from the release,
[verify the image](docs/verify-release.md) and follow its
[hosting guide](https://github.com/tekmora/diallak/blob/v0.4.2/docs/hosting.md).
The two SBOM files list the software in the Linux images for AMD64 and ARM64.

**Current source.** The stable image predates `/areas`, `/bug`, moderation
commands, news posts, discussion announcements, rule-based answers and first
answers in the support forum. To try those features, check out
[`main`](https://github.com/tekmora/diallak/tree/main) and run
`go build -o bin/diallak ./cmd/diallak` from the repository root, then
[configure the bot](docs/configuration.md). Where that guide runs `diallak`,
run `./bin/diallak` from the repository root instead.

[Version 0.10](docs/product.md#version-010) covers work that is not in 0.4.2,
and the [roadmap](docs/roadmap.md) lists what comes next. Testing
has used a [simulated Discord server](internal/discord/run_gateway_test.go).
The [live trial](docs/live-test.md) and channel migration are still ahead.
Supporter roles [stay off by default](docs/product.md#version-010).

## What the current source supports

- **Answers from the docs:** `/ask` and opted-in forum posts reply from rules
  or cited excerpts, without a model ([rule answers](docs/rule-answers.md)).
- **Bug reports:** `/bug` returns a prefilled GitHub issue link for the member
  to submit ([design record](docs/adr/0001-architecture-and-boundaries.md)).
- **Areas:** `/areas` lets members pick interest, language and notification
  roles ([design record](docs/adr/0011-area-roles-from-member-choice.md)).
- **Moderation:** moderators act with `Remove message` and `/timeout`, with a
  90-day trail ([moderator guide](docs/moderator-guide.md)).
- **News and discussions:** posts releases and advisories at once, daily area
  digests and new discussions ([design record](docs/adr/0019-news-posts.md)).

## How an answer is made

<!-- markdownlint-disable MD013 -->
```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'fontFamily': 'ui-sans-serif, Segoe UI, Helvetica, Arial, sans-serif', 'fontSize': '15px', 'primaryColor': '#111a35', 'primaryTextColor': '#e2e8f0', 'primaryBorderColor': '#3b82f6', 'lineColor': '#3b82f6', 'edgeLabelBackground': '#111a35', 'tertiaryColor': '#0b1020'}}}%%
flowchart TD
  classDef input fill:#0b1020,stroke:#06b6d4,stroke-width:2px,color:#e2e8f0
  classDef step fill:#111a35,stroke:#3b82f6,stroke-width:2px,color:#e2e8f0
  classDef decide fill:#111a35,stroke:#8b5cf6,stroke-width:2px,color:#e2e8f0
  Q["Question from<br/>/ask or an opted-in<br/>forum post"]:::input
  T{"Trigger table<br/>matches?"}:::decide
  E{"Excerpts<br/>found?"}:::decide
  R["Fixed documentation text"]:::step
  N["/ask: refusal naming<br/>the tickets channel.<br/>Forum: no reply"]:::step
  X["Cited<br/>excerpts"]:::step
  Q --> T
  T -->|no| E
  T -->|yes| R
  E -->|no| N
  E -->|yes| X
```
<!-- markdownlint-enable MD013 -->

## Try it

Run the retrieval evaluation locally with Go alone and no Discord token:

```bash
git clone https://github.com/tekmora/diallak.git
cd diallak
go test -v ./internal/eval -run TestSnatchArrEval
```

It asks a fixed question set against the documentation of SnatchArr in about
one second and prints `answerable: 29/32 hits`, `off_topic: 6/6 refused`,
`undocumented: 5/6 refused` and `paraphrase: 2/12 hits`.

Running the bot needs a Discord application: see
[docs/configuration.md](docs/configuration.md) and
[docs/hosting.md](docs/hosting.md).

## What it will not do

- It serves one server only, the Lusoris Discord hub, and is not a product for
  other servers.
- It carries no functions of any private infrastructure.
- It does not train on messages. Text from Discord is used to answer the
  request at hand and is never used for model training or evaluation data.

## Documentation

<!-- markdownlint-disable MD013 -->
| Page | What it answers |
| :--- | :--- |
| [Getting started](https://tekmora.github.io/diallak/getting-started/) | How to run the retrieval evaluation locally and what a deployment needs |
| [Configuration](https://tekmora.github.io/diallak/configuration/) | Environment variables, defaults, corpus manifest, health probes and command registration |
| [Hosting](https://tekmora.github.io/diallak/hosting/) | Container image, volumes, outbound hosts, probes and resource limits |
| [Server definition](https://tekmora.github.io/diallak/server-definition/) | Declarative roles, channels, permissions and validator rules |
| [Moderator guide](https://tekmora.github.io/diallak/moderator-guide/) | Moderation commands, timeout bounds, escalation and trail retention |
| [Product and roadmap](https://tekmora.github.io/diallak/product/) | Version 1 scope, replan, [roadmap](https://tekmora.github.io/diallak/roadmap/) and [decision records](https://tekmora.github.io/diallak/adr/) |
| [Verifying a release](https://tekmora.github.io/diallak/verify-release/) | Checking image signatures, build provenance and SBOM attestations |
<!-- markdownlint-enable MD013 -->

## The name

The bot is called **Diallak** (dee-AHL-lak), from Greek *diallaktes*, the
impartial mediator. Tekmora (TEK-mo-ra), the family the name belongs to, comes
from Greek *tekmor*, a set goal and the sign that shows the way to it. The
repository was first named `discord-bot`; its old address redirects.

## Contribute

See [CONTRIBUTING.md](CONTRIBUTING.md) and
[docs/development.md](docs/development.md). Run the repository gate
`make verify-all` before opening a pull request.

## Legal

The [imprint](docs/compliance/imprint.md) and the
[privacy notice](docs/compliance/privacy-notice.md) are drafts. They are filled
and published before the public launch; the
[compliance documents](docs/compliance/README.md) list what has to happen
first.

## Licence

Code: [EUPL-1.2](LICENSE). Documentation text, which is this file and everything
under [`docs/`](docs/): [CC BY-SA 4.0](LICENSES/CC-BY-SA-4.0.txt).
Fonts under [`docs/assets/fonts/`](docs/assets/fonts/) are
[OFL-1.1](LICENSES/OFL-1.1.txt); the stylesheet, the brand images under
[`docs/assets/brand/`](docs/assets/brand/) and the build requirements under
`docs/` are EUPL-1.2, like the code.
[`REUSE.toml`](REUSE.toml) states the licence of every path, and `reuse lint`
checks it.

## Checks and community

<!-- markdownlint-disable MD013 -->
[![Security](https://img.shields.io/github/actions/workflow/status/tekmora/diallak/security.yml?branch=main&label=Security&style=for-the-badge&labelColor=111a35)](https://github.com/tekmora/diallak/actions/workflows/security.yml)
[![Community: Discord hub](https://img.shields.io/badge/community-Discord_hub-8b5cf6?style=for-the-badge&labelColor=111a35)](https://discord.gg/xrNmh56vb7)
<!-- markdownlint-enable MD013 -->

## Governance

<!-- praetor:readme-governance:start -->
[![HISS Adopted][praetor-hiss-badge]][praetor-hiss-agents]

Praetor manages this repository's declared governance policy. This managed
block records adoption state; it is not a verification certificate.

**Verification**: `make verify-all` runs the repository's configured
verification cascade.

**HISS Audit**: `praetorctl audit` enforces policy, generated-surface
integrity, and the debt ratchet.

**Context Sync**: `praetorctl compile-context --verify` verifies every
generated agent context against `AGENTS.md`.

**Debt Baseline**: `.standards-baseline.json` anchors the debt ratchet at
0 recorded infractions; audit forbids growth.

[praetor-hiss-badge]: https://img.shields.io/badge/Standards-HISS%20Adopted-blue
[praetor-hiss-agents]: https://github.com/tekmora/diallak/blob/HEAD/AGENTS.md
<!-- praetor:readme-governance:end -->

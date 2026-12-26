# Configuration

The bot reads its settings from the environment and fails closed when one is
missing or malformed ([`internal/config`](../internal/config/config.go)).
What a deployment needs beyond these settings (image, network, resources, the
documentation directory) is in [Hosting](hosting.md).

<!-- markdownlint-disable MD013 -->
| Variable | Required | Meaning |
| :--- | :--- | :--- |
| `DIALLAK_TOKEN_FILE` | yes | Path of the file that holds the bot token |
| `DIALLAK_GUILD_ID` | yes | Id of the one server the bot serves |
| `DIALLAK_CORPUS_DIR` | yes | Absolute path of the documentation directory |
| `DIALLAK_MODEL_BASE_URL` | with the alias | Base URL of an OpenAI-compatible endpoint |
| `DIALLAK_MODEL_ALIAS` | with the base URL | Name the endpoint routes on, never a model name |
| `DIALLAK_MODEL_POLICY` | with the model endpoint | Name of the gateway policy every chat reply must name |
| `DIALLAK_MODEL_GUARDRAIL` | no, with the model endpoint | Name of the gateway guardrail the bot masks each question with before the model sees it; off when unset |
| `DIALLAK_MODEL_KEY_FILE` | no | Path of the file that holds the endpoint's credential |
| `DIALLAK_EMBED_BASE_URL` | with the alias | Base URL of an OpenAI-compatible on-premises embedding endpoint |
| `DIALLAK_EMBED_ALIAS` | with the base URL | Name the embedding endpoint routes on, never a model name |
| `DIALLAK_EMBED_KEY_FILE` | no | Path of the file that holds the embedding endpoint's credential |
| `DIALLAK_SUPPORT_CHANNEL` | no | Wording for where a person helps, put into every reply; default "the support channel" |
| `DIALLAK_TICKETS_CHANNEL` | no | Wording for where a person can open a ticket; default "the tickets channel" |
| `DIALLAK_HEALTH_ADDR` | no | Listen address "host:port" for health probes; off by default |
| `DIALLAK_FORUM_CHANNEL_ID` | with the tag | Id of the support forum whose new opted-in posts get a first reply; the forum answer is off without it |
| `DIALLAK_FORUM_OPT_IN_TAG_ID` | with the forum | Id of the forum's tag "Automated answer"; only a post that carries it from its creation is read |
| `DIALLAK_NEWS_STATE_FILE` | no | Absolute path of the file in which the news function keeps what it has posted; the news function is off without it |
| `DIALLAK_NEWS_GITHUB_TOKEN_FILE` | no, with the state file | Path of the file that holds a read-only GitHub token, sent only to `api.github.com` for the advisory reads; without it those reads go unauthenticated |
| `DIALLAK_DISCUSSIONS_APP_CLIENT_ID` | with the key file and the state file | Client ID of the GitHub App that reads Discussions; the bridge is off without it |
| `DIALLAK_DISCUSSIONS_APP_KEY_FILE` | with the client ID and the state file | Path of the file that holds the app's private key; sent nowhere, it signs the app's short-lived tokens |
| `DIALLAK_TRAIL_RETENTION` | no | How long a line of the moderation trail stays, as a Go duration from `24h` to `8760h`; default 90 days |
| `DIALLAK_SUPPORTER_ROLES` | no | `on` switches on the supporter function, which gives and takes "Supporter" from the funding platforms' roles and asks Discord for the members intent; off when unset ([ADR-0024](adr/0024-supporter-roles-from-funding-platforms.md), [ADR-0027](adr/0027-members-intent-for-supporter-roles.md)) |
| `DIALLAK_SUPPORTER_GRACE` | no, with the supporter switch | How long a member keeps "Supporter" after holding neither platform role, as a Go duration from `24h` to `2160h`; default 72 hours |
<!-- markdownlint-enable MD013 -->

Version 1 refuses model and embedding variables
([ADR-0028](adr/0028-version-1-answers-without-a-model.md)); deployments
leave them unset. Common questions use fixed documentation rules, then cited
excerpts that say no model wrote them, then a refusal as ADR-0003 says
([ADR-0003](adr/0003-answer-pipeline.md)). Rule answers, excerpt answers
and refusals name the tickets channel. See [rule answers](rule-answers.md).
The model path below stays built and tested for a later record.

In a later version, with the model variables set the bot sends the endpoint one
small request at start ([ADR-0012](adr/0012-model-state.md)):

- **The endpoint refuses it**, for example with status 401 or 404 for a wrong
  key or an unknown alias: the bot ends with exit code 1 and names the four
  model variables.
- **The reply does not name the policy** of `DIALLAK_MODEL_POLICY` in its
  header `x-litellm-applied-policies`: the bot ends with exit code 1, as for a
  refused key.
- **The endpoint is away**, with a server error, status 408 or 429, or no reply
  within 10 seconds: the bot starts and answers with excerpts. It sends a
  member's question to the endpoint again at most once every 30 seconds until
  one succeeds.

The same check runs on every later reply. A reply that does not name the
policy is discarded, the member gets the excerpts, and the bot sends no
further question to the endpoint until it is restarted
(`TestAsk_Negative_ReplyWithoutThePolicyEndsInExcerpts`). The name is compared
exactly, among at most 64 entries of the header.

## Optional settings

Each of these has a built-in default. A value outside its range stops the start
with a message that names the variable
([`internal/config`](../internal/config/config.go)).

<!-- markdownlint-disable MD013 -->
| Variable | What it sets | Default | Range |
| :--- | :--- | :--- | :--- |
| `DIALLAK_TOP_PASSAGES` | How many documentation passages a reply rests on at most | `3` | `1` to `10` |
| `DIALLAK_MIN_SCORE` | How well a passage must match the question to count as a source | `0.20` | above `0`, at most `1` |
| `DIALLAK_QUESTION_MAX_CHARS` | Longest question the bot accepts, in characters | `500` | `1` to `500` |
| `DIALLAK_EXCERPT_CHARS` | Longest excerpt shown per source, in characters | `400` | `50` to `1000` |
| `DIALLAK_REPLY_MAX_CHARS` | Longest reply, in characters; Discord allows 2000 | `1900` | `500` to `2000` |
| `DIALLAK_MAX_CONCURRENT_ASKS` | How many questions are answered at the same time; one more gets the busy reply | `4` | `1` to `64` |
| `DIALLAK_ASK_TIMEOUT` | Time one question may take in total | `60s` | `1s` to `10m` |
| `DIALLAK_MODEL_TIMEOUT` | Time one request to the model endpoint may take | `45s` | `1s` to `5m`, and below the ask timeout |
| `DIALLAK_EMBED_TIMEOUT` | Time one request to the embedding endpoint may take | `10s` | `1s` to `60s` |
| `DIALLAK_EMBED_MIN_SIMILARITY` | Minimum cosine similarity for a passage to match semantically; the default is measured for embeddinggemma | `0.75` | above `0`, at most `1` |
| `DIALLAK_SOURCE_LINK_TEMPLATE` | Shape of the link to a source | `https://github.com/{repository}/blob/{revision}/{path}` | an `https://` address that holds each of the three placeholders once, after the host, at most 200 characters |
<!-- markdownlint-enable MD013 -->

The question limit also sets the length the `/ask` command accepts, so a change
needs the registration step below to reach the server. Where each default comes
from is stated at its constant: most are chosen, not measured; the score comes
from the evaluation in
[`internal/eval`](../internal/eval/testdata/snatcharr/README.md).

## The documentation directory

The deployment fills the directory; the bot fetches nothing. It holds one
checkout per source and a `manifest.json` that names each source and the
revision it was taken from
([`internal/corpus`](../internal/corpus/manifest.go)):

```json
{
  "version": 1,
  "sources": [
    {
      "directory": "snatcharr",
      "repository": "lusoris/SnatchArr",
      "revision": "9e70c2e03d22d535a9f89c628807aab5813829a6",
      "paths": ["README.md", "docs/**/*.md"]
    }
  ]
}
```

The revision appears in every citation. The bot refuses a path or a symbolic
link that leaves the directory.

## Starting the bot

```bash
diallak
```

It loads the documentation and the server definition, reads the server's roles
and channels and its own user, connects to Discord and answers `/ask`,
`/areas`, `/bug`, `Remove message` and `/timeout` until it receives a
termination signal. With the two forum variables set it also replies to each
new post in that forum that carries the opt-in tag, with a fixed rule answer or
cited excerpts and never with the model. It posts nothing when no source
matches. The forum answer needs the right to read message content, switched on
in Discord's developer portal; without it the start stops. A reply is visible
only to the member who asked and can never mention anyone. A failed read stops
the start. Once a day it deletes its own lines of the moderation trail that are
older than `DIALLAK_TRAIL_RETENTION`.

## Health checks

When `DIALLAK_HEALTH_ADDR` is configured, the bot starts an HTTP listener for
deployment health and readiness probes
([`internal/health`](../internal/health),
[ADR-0007](adr/0007-health-listener.md)). The listener is off by default.

- `GET /healthz` reports process liveness and answers `200 ok` while the server
  runs.
- `GET /readyz` reports readiness. It answers `503 not ready` until the Discord
  gateway connection opens, then `200 ready`, and `503 not ready` again once
  shutdown begins.
- `GET /modelz` reports the model's state and always answers 200: `model: not
  configured`, `model: ready` or `model: not ready`
  ([ADR-0012](adr/0012-model-state.md)).

Readiness means the gateway opened and the bot is not shutting down; it does
not follow later reconnects and it does not follow the model: a bot whose model
is not ready still answers with excerpts.

## Commands are registered by hand

```bash
diallak -register-commands
```

This sets the server's command list for the application to `/ask`, `/areas`,
`/bug`, `Remove message` and `/timeout` and exits. It
needs the same environment as a normal start. Starting the bot never registers
or changes a command.

The application is shared with the bot that runs today
([ADR-0001](adr/0001-architecture-and-boundaries.md)), so this step
replaces that bot's commands in the server. It belongs to the cutover and is
the operator's act.

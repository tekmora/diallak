# Getting started

You can run Diallak's retrieval evaluation locally with Go alone. It needs no
Discord token, no running server and no AI model.

## Run the evaluation

Clone the repository and run the SnatchArr evaluation test:

```bash
git clone https://github.com/tekmora/diallak.git
cd diallak
go test -v ./internal/eval -run TestSnatchArrEval
```

The test finishes in about one second. It indexes the pinned documentation of
SnatchArr under
[`internal/eval/testdata/snatcharr`](../internal/eval/testdata/snatcharr/README.md)
and runs a fixed question set against it. The output reports these lines:

```text
answerable: 29/32 hits
off_topic: 6/6 refused
undocumented: 5/6 refused
paraphrase: 2/12 hits
```

- `answerable`: questions the documentation answers directly.
- `off_topic`: questions unrelated to the project, which the bot must refuse.
- `undocumented`: questions about the project that the documentation does not
  cover.
- `paraphrase`: documented facts asked in everyday words without the
  documentation's terms.

## What a real deployment needs

Diallak is built for one server, the
[Lusoris Discord hub](https://discord.gg/xrNmh56vb7). The functions of version
0.10 are built and tested against a fake Discord only, and the new channel layout
is still planned; the bot is not live yet.

Running the bot against Discord requires three parts:

1. **Settings and corpus.** Set `DIALLAK_TOKEN_FILE`, `DIALLAK_GUILD_ID` and
   `DIALLAK_CORPUS_DIR`, populate the documentation directory with pinned
   checkouts and a `manifest.json`, and register the slash commands once with
   `diallak -register-commands`. Every variable, default and range is in
   [Configuration](configuration.md).
2. **Container and network.** Run one replica of the signed release image as
   user `65532:65532` on a read-only root filesystem, pinned by digest and
   verified before start ([Verifying a release](verify-release.md)). Outbound
   hosts, volumes, probes and resource limits are in [Hosting](hosting.md).
3. **Cutover check.** After the server definition is applied and the commands
   are registered, verify `/areas`, `/bug`, moderation, news, the Discussions
   bridge and resource usage with the protocol in
   [Live test](live-test.md).

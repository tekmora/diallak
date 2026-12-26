# Releasing

Every pull request adds one changelog fragment under
[`changelog.d`](../changelog.d):

```bash
sh .config/lefthook/engine.sh changelog new --type=fixed \
  --title="Refuse a long question"
```

The wrapper runs the engine this repository pins. A `praetorctl` on the path
can be another version, so commands that write into the repository go through
the wrapper.

A release is cut in three steps:

1. On a branch, `sh .config/lefthook/engine.sh release --version=vX.Y.Z
   --date=YYYY-MM-DD` renders the fragments into `CHANGELOG.md`. The branch is
   merged like any other change.
2. The merged commit on `main` is tagged `vX.Y.Z`, and the tag is pushed.
3. The tag starts [`release.yml`](../.github/workflows/release.yml). It refuses
   a version that has no section in `CHANGELOG.md`, builds the container image
   `ghcr.io/tekmora/diallak:X.Y.Z`, and publishes the release. Its notes are
   the changelog section, followed by the image by tag and by digest, and the
   credits note linking the page from variable `CREDITS_URL` when it is set.
   There is no `latest` tag.

The image is built in a reusable workflow of its own
([`release-image.yml`](../.github/workflows/release-image.yml)) for
`linux/amd64` and `linux/arm64`. The workflow also signs it with cosign,
attests its build provenance and writes one SBOM per platform; both are
attached to the release. How to verify them is in
[verifying a release](verify-release.md).

A release candidate is cut for a test before a version: the merged commit
on `main` is tagged `vX.Y.Z-rc.N`, with no changelog step. The workflow builds
`ghcr.io/tekmora/diallak:X.Y.Z-rc.N` only and publishes a prerelease that never
becomes the latest release. Its notes are the fragments in `changelog.d/` that
are not yet in `CHANGELOG.md`
([`release-candidate-notes.sh`](../.github/scripts/release-candidate-notes.sh)),
followed by the image by tag and by digest, and the credits note.

Merging to `main` releases nothing; only a pushed tag does. A deployment may
set repository variable `CREDITS_URL` (the https URL of the live credits page)
and repository secret `SUPPORTER_NAMES` (the supporter names to refuse in
release notes, one name per line; blank lines and lines starting with `#` are
skipped, so a list with no supporters yet is the single line `# none`). Unset
`CREDITS_URL` publishes notes without the credits note; unset `SUPPORTER_NAMES`
checks against an empty list.

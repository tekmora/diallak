# Verifying a release

The first image is 0.1.1. Version 0.1.0 has a tag and a changelog section, but
no release page and no image: its package carried a `latest` tag by mistake and
was removed before it was public.

Each image is signed by the release workflow at its own tag and carries build
provenance. Both commands were tried against 0.1.1. They fail when the identity
names another tag or the main branch, and when another repository is named:

<!-- markdownlint-disable MD013 -->
```bash
cosign verify ghcr.io/tekmora/diallak:0.1.1 \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity https://github.com/tekmora/diallak/.github/workflows/release-image.yml@refs/tags/v0.1.1

gh attestation verify oci://ghcr.io/tekmora/diallak:0.1.1 --repo tekmora/diallak
```
<!-- markdownlint-enable MD013 -->

The package is public, so `cosign verify` needs no login. `gh attestation
verify` asks GitHub for the attestation and needs a GitHub login
(`gh auth login`), but none to the registry.

For another version, replace `0.1.1` in all three places. A deployment pins the
image by digest. From 0.1.2 on, the release page of a version names its digest;
the one of 0.1.1 is in [Hosting](hosting.md).

The two SBOM files on a release page carry build provenance of their own from
0.2.0 on (step `Attest the SBOM files` in
[`release-image.yml`](../.github/workflows/release-image.yml)). For a
downloaded file:

```bash
gh attestation verify diallak-X.Y.Z-linux-amd64.spdx.json --repo tekmora/diallak
```

The command looks the file up by its SHA-256, so a changed file is a file
without an attestation. Tried against 0.2.0 on 2026-10-11:

- Both files are accepted, also when the command names the workflow and the
  tag (`--signer-workflow tekmora/diallak/.github/workflows/release-image.yml
  --source-ref refs/tags/v0.2.0`).
- A copy with one byte added is refused with exit code 1 and `HTTP 404`.
- Either file is refused the same way when another repository is named.
- The files of 0.1.2 are refused the same way.

The attestation says that the release workflow of this repository wrote the
file in the run of that version's tag. It does not name the image digest.

The SBOM files of 0.1.1 and 0.1.2 carry no signature and no attestation. Their
only check is the SHA-256 the release page shows.

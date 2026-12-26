# The one golangci-lint pin. The Makefile includes this file; CI installs and
# runs the linter through the Makefile, so both read the version from here.
# The checksum is that of the release's linux-amd64 tarball.
GOLANGCI_LINT_VERSION := 2.15.0
GOLANGCI_LINT_SHA256 := 9b7fe6a6bf6334b98decf8d86b11415ea7889afdabdd1959fdce23af2a9ebcea

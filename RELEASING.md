# Releasing Anypay CLI

This document describes how to cut a new release of the Go CLI and how users can verify releases.

## Prerequisites

- Maintainer access to the `anypay/anypay-cli` repository
- GPG key configured for signing git tags
- (Optional) `HOMEBREW_TAP_TOKEN` secret configured in GitHub for Homebrew tap publishing

## Cutting a Release

### 1. Prepare the Release

Ensure all changes are merged to `master` and CI is green:

```bash
git checkout master
git pull origin master
```

### 2. Update Changelog

Add release notes to the changelog section in this document or update a CHANGELOG.md file describing:
- New features
- Bug fixes
- Breaking changes
- Deprecations

### 3. Create a Signed Tag

Create and sign a git tag following semantic versioning:

```bash
# For a new minor release
git tag -s v0.2.0 -m "Release v0.2.0"

# For a patch release
git tag -s v0.1.1 -m "Release v0.1.1"

# For a major release
git tag -s v1.0.0 -m "Release v1.0.0"
```

The `-s` flag signs the tag with your GPG key. Include release notes in the tag message.

### 4. Push the Tag

Push the signed tag to trigger the release workflow:

```bash
git push origin v0.2.0
```

This will:
1. Run GoReleaser to build binaries for all platforms
2. Create a GitHub Release with artifacts and changelog
3. Sign the checksums file with cosign (keyless, via GitHub OIDC)
4. Generate SLSA provenance attestations for all artifacts
5. (Optional) Publish to Homebrew tap if `HOMEBREW_TAP_TOKEN` is configured

### 5. Verify the Release

Once the release workflow completes:

1. Visit https://github.com/anypay/anypay-cli/releases
2. Verify the release appears with all artifacts:
   - Binary archives for each platform
   - `checksums.txt`
   - `checksums.txt.sig` (cosign signature)
   - `checksums.txt.pem` (cosign certificate)
3. Check that the release notes are correct
4. Test download and installation on at least one platform

## Release Artifacts

Each release includes:

- **Binary Archives**: `anypay_<OS>_<ARCH>.tar.gz` (or `.zip` for Windows)
  - Linux: amd64, arm64
  - macOS (Darwin): amd64, arm64
  - Windows: amd64
- **Checksums**: `checksums.txt` with SHA256 hashes
- **Signatures**: `checksums.txt.sig` and `checksums.txt.pem` (cosign keyless)
- **Provenance**: SLSA build provenance attestations

## Verifying Releases (For Users)

### Verify Checksums

Download the release archive and checksums:

```bash
# Example for Linux amd64
wget https://github.com/anypay/anypay-cli/releases/download/v0.2.0/anypay_Linux_x86_64.tar.gz
wget https://github.com/anypay/anypay-cli/releases/download/v0.2.0/checksums.txt

# Verify the checksum
sha256sum -c checksums.txt --ignore-missing
```

### Verify Cosign Signature (Keyless)

Install cosign and verify the checksums were signed by the GitHub Actions workflow:

```bash
# Install cosign
go install github.com/sigstore/cosign/v2/cmd/cosign@latest

# Download signature and certificate
wget https://github.com/anypay/anypay-cli/releases/download/v0.2.0/checksums.txt.sig
wget https://github.com/anypay/anypay-cli/releases/download/v0.2.0/checksums.txt.pem

# Verify with keyless signing (GitHub OIDC)
cosign verify-blob checksums.txt \
  --signature checksums.txt.sig \
  --certificate checksums.txt.pem \
  --certificate-identity-regexp "^https://github.com/anypay/anypay-cli/" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
```

This verifies that:
- The checksums file was signed by a GitHub Actions workflow
- The workflow ran from the `anypay/anypay-cli` repository
- The signature is cryptographically valid

### Verify SLSA Provenance

Install the GitHub CLI and verify build provenance:

```bash
# Download the archive
wget https://github.com/anypay/anypay-cli/releases/download/v0.2.0/anypay_Linux_x86_64.tar.gz

# Verify provenance
gh attestation verify anypay_Linux_x86_64.tar.gz \
  --owner anypay \
  --repo anypay-cli
```

This confirms:
- The artifact was built by the official release workflow
- The build environment and dependencies are recorded
- The artifact has not been tampered with

### Verify GPG Tag Signature

Verify the git tag was signed by a maintainer:

```bash
# Fetch the tag
git fetch --tags

# Verify the tag signature
git tag -v v0.2.0

# Show who signed it
git show v0.2.0 --show-signature
```

## Homebrew Publishing

Homebrew tap publishing requires the `HOMEBREW_TAP_TOKEN` secret configured in GitHub.

### Setting Up Homebrew Publishing

1. Create a GitHub Personal Access Token with `repo` scope for the `anypay/homebrew-anypay` repository
2. Add it as a repository secret named `HOMEBREW_TAP_TOKEN` in `anypay/anypay-cli`
3. The release workflow will automatically update the Homebrew formula on new releases

If `HOMEBREW_TAP_TOKEN` is not configured, the release will still succeed but Homebrew publishing will be skipped.

Homebrew upload is skipped automatically when `HOMEBREW_TAP_TOKEN` is unset, so a Go CLI release stays green without that secret. Once the token is set, GoReleaser will publish a Cask to `anypay/homebrew-anypay` named `anypay` (the Go CLI replaces the old anypay-go formula).

TypeScript/`@anypay/cli` npm publishes are not triggered by `v*` tags. Cut those separately (for example from `ts/` with an npm token) so a Go release cannot publish or fail an old oclif npm workflow.

### Secret Requirements

| Secret Name | Scope | Required For | Description |
|-------------|-------|--------------|-------------|
| `GITHUB_TOKEN` | Automatic | Releases | GitHub Actions provides this automatically |
| `HOMEBREW_TAP_TOKEN` | `repo` on `anypay/homebrew-anypay` | Homebrew tap | Personal Access Token with repo write access |

## Versioning Guidelines

Follow [Semantic Versioning 2.0.0](https://semver.org/):

- **MAJOR** (v1.0.0 → v2.0.0): Incompatible API changes, breaking changes
- **MINOR** (v0.1.0 → v0.2.0): New features, backward-compatible
- **PATCH** (v0.1.0 → v0.1.1): Bug fixes, backward-compatible

Since the Go CLI is new, we start at **v0.1.0** and increment toward v1.0.0 stability.

## Changelog Conventions

Release notes should include:

```markdown
## v0.2.0 - 2026-12-01

### Added
- New `anypay wallet` command for wallet management
- Support for Lightning Network invoices

### Changed
- Improved error messages for API failures
- Updated dependencies

### Fixed
- Fixed QR code rendering on Windows
- Resolved race condition in websocket client

### Deprecated
- `--old-flag` will be removed in v1.0.0

### Security
- Updated crypto dependencies to address CVE-XXXX-XXXX
```

## Testing a Release Locally

Before pushing a tag, test the release process locally:

```bash
cd go
goreleaser check
goreleaser release --snapshot --clean --skip=sign
```

This creates a local `dist/` directory with all artifacts but doesn't publish anything or require signatures.

## Rollback Procedure

If a release has critical issues:

1. Mark the GitHub release as a "pre-release" or delete it
2. Create a new patch release with the fix
3. Update release notes to explain the issue

Do not delete git tags that have already been pushed, as users may have already downloaded and verified them.

## Support

For questions about the release process, contact the Anypay development team or open an issue in the repository.

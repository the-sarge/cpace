# Release Verification

Official releases are published as signed annotated Git tags. The canonical source release artifact is the repository content reachable from the signed tag. GitHub Releases for signed `v*` tags also attach a CycloneDX SBOM and the SBOM's GitHub/Sigstore attestation bundle as distribution metadata; these assets do not replace signed-tag verification. Tags in the `v0.x` range and SemVer prerelease tags are GitHub prereleases and are not marked latest.

## Verify A Release Tag

Git verifies SSH signatures against an allowed signers file. CI uses the checked-in seven-entry project signer catalogue at `.github/allowed_signers`. Because `.github/allowed_signers` lives inside the source tree and the maintainer's GitHub account may also hold non-release SSH keys, keep fetched GitHub account keys in a **comparison-only** file and build your active verifier (`~/.config/git/cpace-allowed-signers`) strictly from authorized release-signer entries authenticated independently of the release tag being checked (replace any `~/.config/git/cpace-allowed-signers` previously generated from all GitHub account keys):

```sh
mkdir -p ~/.config/git
# 1. Fetch the maintainer's GitHub account keys into a comparison-only file (never pass this directly to git verify-tag).
curl -fsSL https://github.com/the-sarge.keys |
  awk 'NF { print "the-sarge@the-sarge.com " $0 }' \
  > ~/.config/git/cpace-github-keys

# 2. Cross-check an independently authenticated copy of the project's authorized release signers
#    (for example, .github/allowed_signers from a previously trusted checkout) against the fetched account keys.
awk '{ print $2 " " $3 }' .github/allowed_signers | sort -u > /tmp/cpace-authorized-keys
awk '{ print $2 " " $3 }' ~/.config/git/cpace-github-keys | sort -u > /tmp/cpace-github-keys
missing="$(comm -23 /tmp/cpace-authorized-keys /tmp/cpace-github-keys)"
test -z "$missing" || { printf 'authorized signer keys missing from GitHub keys:\n%s\n' "$missing" >&2; exit 1; }

# 3. Install ONLY the authorized release-signer entries (never extra account-only keys) as the active verifier.
cp .github/allowed_signers ~/.config/git/cpace-allowed-signers
```

Review the active verifier's fingerprints and confirm they match the authorized release-signer set (and exclude any account-only GitHub keys):

```sh
ssh-keygen -lf ~/.config/git/cpace-allowed-signers
```

Fetch tags from the repository before verifying:

```sh
git fetch --tags https://github.com/the-sarge/cpace.git
```

Then verify the fetched tag using either the explicit per-command override (recommended, immune to conflicting repository/worktree/global Git configuration):

```sh
git -c gpg.ssh.allowedSignersFile="$HOME/.config/git/cpace-allowed-signers" \
  verify-tag vX.Y.Z
```

or the persistent checkout-local configuration path (point this CPace checkout at the dedicated file and confirm the effective value before running bare `git verify-tag`, because a repo/worktree setting overrides global configuration and a shared global file could retain extra keys for the same principal):

```sh
git config --local gpg.ssh.allowedSignersFile "$HOME/.config/git/cpace-allowed-signers"
git config --show-origin --get gpg.ssh.allowedSignersFile
git verify-tag vX.Y.Z
```

Expected output includes a good SSH signature for
`the-sarge@the-sarge.com`, such as:

```text
Good "git" signature for the-sarge@the-sarge.com with ED25519 key SHA256:...
```

The expected release signer identity is:

- Joshua Sargent
- `the-sarge@the-sarge.com`

If `git verify-tag` reports a different signer identity or cannot verify the
signature, do not treat the release as authentic until the discrepancy is
resolved.

If a security advisory or credible adverse cryptanalysis undermines the signing algorithm's authentication guarantee (for example, an Ed25519 signature-forgery break), **suspend reliance on affected release identities even when `git verify-tag` still reports a good signature from an expected authorized key.** Do not resume reliance or install a replacement signer set until you can independently authenticate recovery guidance and establish trust in both the replacement signer set and the specific release identity (noting that a notice authenticated solely through an affected key or record does not lift suspension, and an SBOM attestation establishes facts about the SBOM subject rather than replacing canonical signed-tag verification). If independent verification is unavailable, keep suspension in effect. See `SECURITY.md` for maintainer incident triage and signer-rotation policy.

To inspect the signed tag and the commit it names:

```sh
git show --no-patch --format=fuller vX.Y.Z
git rev-list -n 1 vX.Y.Z
```

The tag must be an annotated tag, not a lightweight tag:

```sh
git cat-file -t vX.Y.Z
```

Expected output:

```text
tag
```

## Verify Release Author Identity

Official release tags should be authored by the project maintainer identity
listed above. Inspect the tagger identity:

```sh
git for-each-ref refs/tags/vX.Y.Z \
  --format='%(taggername) %(taggeremail)'
```

Expected output:

```text
Joshua Sargent <the-sarge@the-sarge.com>
```

Then verify the tag signature with the dedicated authorized-signers file (using the explicit per-command override, or bare `git verify-tag vX.Y.Z` only after confirming `git config --show-origin --get gpg.ssh.allowedSignersFile` resolves to `$HOME/.config/git/cpace-allowed-signers`):

```sh
git -c gpg.ssh.allowedSignersFile="$HOME/.config/git/cpace-allowed-signers" \
  verify-tag vX.Y.Z
```

The signature identity and tagger identity should both correspond to the
expected maintainer identity. If a future release is produced by automation,
the release notes must identify that process and the process signing identity
before the release is considered official.

## Verify Source Content

To inspect the exact source tree for a release:

```sh
git checkout --detach vX.Y.Z
git status --short
```

The worktree should be clean after checkout. Compare the commit SHA with the
release notes or evidence docs for that release.

## Release Assets

GitHub Releases for signed `v*` tags attach these release-managed assets:

- `cpace-<tag>.cdx.json`: CycloneDX JSON 1.5 SBOM for the source release.
- `cpace-<tag>.cdx.json.sigstore.json`: GitHub/Sigstore bundle emitted by the SBOM attestation workflow.

The release body includes the SBOM's SHA-256 checksum for corruption detection:

```sh
shasum -a 256 cpace-<tag>.cdx.json
```

Compare the computed digest with the release-body value before using the SBOM. This checksum is not an authenticity mechanism because the GitHub Release body is mutable release metadata in the same trust domain as the uploaded assets. Use signed-tag verification for source authenticity and the SBOM attestation for SBOM authenticity.

Optional layered SBOM attestation verification with the GitHub CLI:

```sh
gh attestation verify cpace-<tag>.cdx.json --repo the-sarge/cpace --predicate-type https://cyclonedx.org/bom
```

GitHub may display auto-generated source archives for tags. Treat the signed Git tag as the canonical authenticity mechanism for source releases.

## Support Scope

Release support scope and duration are documented in `SECURITY.md`.

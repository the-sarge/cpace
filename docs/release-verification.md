# Release Verification

Official releases are published as signed annotated Git tags. The canonical source release artifact is the repository content reachable from the signed tag. GitHub Releases for signed `v*` tags also attach a CycloneDX SBOM and the SBOM's GitHub/Sigstore attestation bundle as distribution metadata; these assets do not replace signed-tag verification. Tags in the `v0.x` range and SemVer prerelease tags are GitHub prereleases and are not marked latest.

## Verify A Release Tag

Git verifies SSH signatures against an allowed signers file. CI uses the checked-in seven-entry project signer catalogue at `.github/allowed_signers`. Because `.github/allowed_signers` inside an unverified checkout comes from the release under review and the maintainer's GitHub account may also hold non-release SSH keys, **never install `.github/allowed_signers` directly from an untrusted checkout and never pass fetched GitHub account keys directly to `git verify-tag`**. Instead, supply an explicit `TRUSTED_SIGNERS_FILE` obtained from an independently authenticated source outside the checkout being verified (for example, a previously verified local copy or an out-of-band authenticated release-signer catalogue), keep fetched GitHub account keys in a **comparison-only** file, and install only the authenticated release-signer entries into your dedicated active verifier (`~/.config/git/cpace-allowed-signers`). First-time verifiers who cannot obtain an independently authenticated release-signer catalogue must stop here rather than bootstrapping trust from the checkout under review.

```sh
# Set TRUSTED_SIGNERS_FILE to an independently authenticated copy of the project's
# authorized release signers outside the unverified checkout being checked.
TRUSTED_SIGNERS_FILE=/path/to/independently-authenticated-allowed_signers

(
  set -eu
  umask 077

  if [ -z "${TRUSTED_SIGNERS_FILE:-}" ] || [ ! -f "$TRUSTED_SIGNERS_FILE" ] || [ ! -r "$TRUSTED_SIGNERS_FILE" ] || [ ! -s "$TRUSTED_SIGNERS_FILE" ]; then
    printf 'error: set TRUSTED_SIGNERS_FILE to a readable, independently authenticated signer catalogue\n' >&2
    exit 1
  fi

  tmpdir="$(mktemp -d)"
  staged_github=""
  staged_signers=""
  cleanup() {
    rm -rf "$tmpdir"
    if [ -n "$staged_github" ]; then rm -f "$staged_github"; fi
    if [ -n "$staged_signers" ]; then rm -f "$staged_signers"; fi
  }
  trap cleanup EXIT
  chmod 700 "$tmpdir"

  # 1. Fetch the maintainer's GitHub account keys into a comparison-only file (never pass directly to git verify-tag).
  curl -fsSL https://github.com/the-sarge.keys -o "$tmpdir/raw-github-keys"
  awk 'NF { print "the-sarge@the-sarge.com " $0 }' "$tmpdir/raw-github-keys" > "$tmpdir/cpace-github-keys"
  [ -s "$tmpdir/cpace-github-keys" ] || { printf 'error: fetched GitHub account key list is empty\n' >&2; exit 1; }

  # 2. Cross-check the explicitly supplied, independently authenticated catalogue against the fetched account keys.
  awk 'NF >= 3 && $1 !~ /^#/ { print $2 " " $3 }' "$TRUSTED_SIGNERS_FILE" > "$tmpdir/authorized-raw"
  LC_ALL=C sort -u "$tmpdir/authorized-raw" > "$tmpdir/authorized-keys"
  [ -s "$tmpdir/authorized-keys" ] || { printf 'error: no authorized signer keys found in TRUSTED_SIGNERS_FILE\n' >&2; exit 1; }

  awk 'NF >= 3 && $1 !~ /^#/ { print $2 " " $3 }' "$tmpdir/cpace-github-keys" > "$tmpdir/github-raw"
  LC_ALL=C sort -u "$tmpdir/github-raw" > "$tmpdir/github-keys"

  LC_ALL=C comm -23 "$tmpdir/authorized-keys" "$tmpdir/github-keys" > "$tmpdir/missing-keys"
  if [ -s "$tmpdir/missing-keys" ]; then
    printf 'error: authorized signer keys missing from GitHub account keys:\n' >&2
    cat "$tmpdir/missing-keys" >&2
    exit 1
  fi

  # 3. Review fingerprints from the exact authenticated input before installing it as the active verifier.
  ssh-keygen -lf "$TRUSTED_SIGNERS_FILE"

  # 4. Install atomically into ~/.config/git only after all checks pass (preserves any existing verifier on failure).
  mkdir -p "$HOME/.config/git"
  staged_github="$(mktemp "$HOME/.config/git/cpace-github-keys.XXXXXX")"
  staged_signers="$(mktemp "$HOME/.config/git/cpace-allowed-signers.XXXXXX")"
  chmod 600 "$staged_github" "$staged_signers"
  cp "$tmpdir/cpace-github-keys" "$staged_github"
  cp "$TRUSTED_SIGNERS_FILE" "$staged_signers"
  mv "$staged_github" "$HOME/.config/git/cpace-github-keys"
  staged_github=""
  mv "$staged_signers" "$HOME/.config/git/cpace-allowed-signers"
  staged_signers=""
)
```

Confirm the printed fingerprints match your independently authenticated release-signer set (and exclude any account-only GitHub keys).

Migrating from an older shared global allowed-signers file: if you previously appended keys from `https://github.com/the-sarge.keys` to a shared global file (such as `~/.ssh/allowed_signers`), switch to the dedicated `$HOME/.config/git/cpace-allowed-signers` file above and confirm the effective path with `git config --show-origin --get gpg.ssh.allowedSignersFile` before running bare `git verify-tag` commands. If you clean up the shared global file, review `the-sarge@the-sarge.com` entries against the authorized release-signer catalogue while preserving unrelated trust entries for other repositories or principals.

Fetch the exact requested tag ref from the canonical repository without bulk-fetching tags (so a missing remote ref cannot silently fall back to an existing local tag), capture the unpeeled `FETCH_HEAD` object ID, require an annotated tag whose signed `tag` header matches the requested tag name, and verify that exact object:

```sh
TAG="vX.Y.Z"
git fetch --no-tags -- https://github.com/the-sarge/cpace.git "refs/tags/${TAG}"
TAG_OID="$(git rev-parse --verify FETCH_HEAD)"

# Require an annotated tag object (not a lightweight tag) whose signed "tag" header matches $TAG.
[ "$(git cat-file -t "$TAG_OID")" = "tag" ]
signed_tag="$(git cat-file tag "$TAG_OID" | awk '/^$/ { exit } /^tag / { sub(/^tag /, ""); print; exit }')"
[ "$signed_tag" = "$TAG" ]
```

Then verify `$TAG_OID` using either the explicit per-command `-c` override (recommended; overrides `gpg.ssh.allowedSignersFile` precedence over repository, worktree, and global Git config, while Git still honors independent signing settings such as `gpg.ssh.program` and `gpg.ssh.revocationFile`, so verification assumes a trusted local Git configuration and SSH verifier):

```sh
git -c gpg.ssh.allowedSignersFile="$HOME/.config/git/cpace-allowed-signers" \
  verify-tag "$TAG_OID"
```

or the persistent checkout-local configuration path (point this CPace checkout at the dedicated file and confirm the effective `gpg.ssh.allowedSignersFile` value before running bare `git verify-tag`, because a repository or worktree setting overrides global configuration and a shared global file could retain extra keys for the same principal; as above, this assumes trusted `gpg.ssh.program` and `gpg.ssh.revocationFile` settings):

```sh
git config --local gpg.ssh.allowedSignersFile "$HOME/.config/git/cpace-allowed-signers"
git config --show-origin --get gpg.ssh.allowedSignersFile
git verify-tag "$TAG_OID"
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

To inspect the exact verified tag object and the commit it names (continuing to use `$TAG_OID` rather than re-resolving a mutable local tag name):

```sh
git show --no-patch --format=fuller "$TAG_OID"
git rev-list -n 1 "$TAG_OID"
```

## Verify Release Author Identity

Official release tags should be authored by the project maintainer identity listed above. Inspect the tagger header from the exact verified `$TAG_OID` object:

```sh
git cat-file tag "$TAG_OID" | awk '/^$/ { exit } /^tagger / { print; exit }'
```

Expected output begins with:

```text
tagger Joshua Sargent <the-sarge@the-sarge.com> ...
```

Both the verified SSH signature identity (`git -c gpg.ssh.allowedSignersFile="$HOME/.config/git/cpace-allowed-signers" verify-tag "$TAG_OID"`) and the `tagger` header on `$TAG_OID` should correspond to the expected maintainer identity. If a future release is produced by automation, the release notes must identify that process and the process signing identity before the release is considered official.

## Verify Source Content

To inspect the exact source tree referenced by the verified tag object:

```sh
git checkout --detach "${TAG_OID}^{commit}"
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

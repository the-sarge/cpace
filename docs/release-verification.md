# Release Verification

Official releases are published as signed annotated Git tags. The canonical source release artifact is the repository content reachable from the signed tag. GitHub Releases for signed `v*` tags also attach a CycloneDX SBOM and the SBOM's GitHub/Sigstore attestation bundle as distribution metadata; these assets do not replace signed-tag verification. Tags in the `v0.x` range and SemVer prerelease tags are GitHub prereleases and are not marked latest.

## Verify A Release Tag

> **First-time verifiers:** [build your trusted signer file from DNS](#get-the-trusted-signer-file) before running the setup commands. If that step fails and you hold no other independently authenticated copy, stop rather than bootstrapping trust from the checkout under review.

> **Holders of the older seven-entry catalogue:** releases newer than `v0.1.3` need an independently authenticated copy of the three-entry catalogue. If you have only the seven-entry catalogue, even if it is already installed as your active verifier, [build the current one from DNS](#get-the-trusted-signer-file) and install it before verifying or checking out a newer release: the older catalogue would accept a tag signed by a removed key. If you cannot replace it, stop. The older catalogue remains usable for `v0.1.0` through `v0.1.3`.

Git verifies SSH signatures against an allowed signers file. CI uses the checked-in three-entry project signer catalogue at `.github/allowed_signers`. Because `.github/allowed_signers` inside an unverified checkout comes from the release under review and the maintainer's GitHub account may also hold non-release SSH keys, **never install `.github/allowed_signers` directly from an untrusted checkout and never pass fetched GitHub account keys directly to `git verify-tag`**. Instead, supply an explicit `TRUSTED_SIGNERS_FILE` obtained from an independently authenticated source outside the checkout being verified (for example, the file you [build from DNS](#get-the-trusted-signer-file) or a previously verified copy of the three-entry catalogue), keep fetched GitHub account keys in a **comparison-only** file, and install only the authenticated release-signer entries into your dedicated active verifier (`~/.config/git/cpace-allowed-signers`).

### Get The Trusted Signer File

The project publishes its release-signing keys in DNS, separately from GitHub, as DNSSEC-signed TXT records at `_cpace-signers.the-sarge.com`. Each record holds one public key.

Do not follow these instructions from the checkout you are verifying, because a modified copy could change the commands or name a different domain. Read the [current guide on GitHub](https://github.com/the-sarge/cpace/blob/main/docs/release-verification.md), review the commands before you run them, and confirm from a source outside the repository that `the-sarge.com` is the maintainer's domain. You are also relying on Google Public DNS to validate the answer, and on the security of the domain's registration and its DNS hosting, currently Cloudflare. The [setup commands](#set-up-the-verifier) require every key to appear on the maintainer's GitHub account too, so control of DNS alone cannot add a key that is not already on that account, and control of GitHub alone cannot change the list in DNS.

If you paste commands from this guide into an interactive `zsh`, the macOS default, first run `setopt interactive_comments`. Without it, `zsh` treats the comments in later blocks as commands and they fail.

These commands need `curl` and `jq`. They ask Google Public DNS for the records over HTTPS and write the signer file only if Google reports that the answer passed DNSSEC validation, the reply is complete, and every record has the expected form. They ignore your `curl` configuration file, so that a setting there cannot turn off certificate checks:

```sh
(
  set -eu
  umask 077
  signers="$HOME/.config/git/cpace-signers-from-dns"
  mkdir -p "$HOME/.config/git"
  rm -f "$signers"
  tmpdir="$(mktemp -d)"
  trap 'rm -rf "$tmpdir"' EXIT

  curl -q -fsS 'https://dns.google/resolve?name=_cpace-signers.the-sarge.com&type=TXT' -o "$tmpdir/reply"
  jq -ers '
    def key:
      select(.type == 16 and .name == "_cpace-signers.the-sarge.com.") | .data | strings
      | capture("\\A(?<q>\"?)v=cpace1 (?<key>ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI[A-P][A-Za-z0-9+/]{42})\\k<q>\\z")
      | .key;
    if length != 1 then error("expected one JSON reply") else .[0] end
    | if .Status != 0 or .AD != true or .TC != false
      then error("reply is missing, incomplete or not DNSSEC-validated") else .Answer end
    | if type != "array" or length == 0 then error("no signer records") else . end
    | [.[] | key] as $keys
    | if ($keys | length) != length then error("unexpected signer record") else $keys[] end
    | "the-sarge@the-sarge.com " + .
  ' "$tmpdir/reply" > "$tmpdir/signers"
  ssh-keygen -lf "$tmpdir/signers"
  mv "$tmpdir/signers" "$signers"
)
```

Expect exactly three ED25519 fingerprints. If you see any other number, run `rm -f "$HOME/.config/git/cpace-signers-from-dns"` and stop. If the commands report an error, no signer file is left at that path; stop unless you hold another independently authenticated copy.

### Set Up The Verifier

```sh
# Set TRUSTED_SIGNERS_FILE to an independently authenticated copy of the project's
# authorized release signers outside the unverified checkout being checked.
# This is the file built from DNS above; change the path if you use another authenticated copy.
TRUSTED_SIGNERS_FILE="$HOME/.config/git/cpace-signers-from-dns"

(
  set -eu
  umask 077

  if [ -z "${TRUSTED_SIGNERS_FILE:-}" ] || [ ! -f "$TRUSTED_SIGNERS_FILE" ] || [ ! -r "$TRUSTED_SIGNERS_FILE" ] || [ ! -s "$TRUSTED_SIGNERS_FILE" ]; then
    printf 'error: set TRUSTED_SIGNERS_FILE to a readable, independently authenticated signer catalogue\n' >&2
    exit 1
  fi

  mkdir -p "$HOME/.config/git"
  tmpdir="$(mktemp -d)"
  staged_github="$HOME/.config/git/cpace-github-keys.staged"
  staged_signers="$HOME/.config/git/cpace-allowed-signers.staged"
  staged_ok=0
  cleanup() {
    rm -rf "$tmpdir"
    if [ "$staged_ok" -ne 1 ]; then
      rm -f "$staged_github" "$staged_signers"
    fi
  }
  trap cleanup EXIT
  chmod 700 "$tmpdir"

  # 1. Snapshot the explicitly supplied catalogue once into a private staged file so
  #    comparison, fingerprint review, and installation operate on the exact same bytes.
  cp "$TRUSTED_SIGNERS_FILE" "$staged_signers"
  chmod 600 "$staged_signers"

  # 2. Fetch the maintainer's GitHub account keys into a comparison-only staged file
  #    (never pass this file directly to git verify-tag).
  curl -fsSL https://github.com/the-sarge.keys -o "$tmpdir/raw-github-keys"
  awk 'NF { print "the-sarge@the-sarge.com " $0 }' "$tmpdir/raw-github-keys" > "$staged_github"
  chmod 600 "$staged_github"
  [ -s "$staged_github" ] || { printf 'error: fetched GitHub account key list is empty\n' >&2; exit 1; }

  # 3. Cross-check the staged authenticated catalogue against the fetched account keys.
  awk 'NF >= 3 && $1 !~ /^#/ { print $2 " " $3 }' "$staged_signers" > "$tmpdir/authorized-raw"
  LC_ALL=C sort -u "$tmpdir/authorized-raw" > "$tmpdir/authorized-keys"
  [ -s "$tmpdir/authorized-keys" ] || { printf 'error: no authorized signer keys found in TRUSTED_SIGNERS_FILE\n' >&2; exit 1; }

  awk 'NF >= 3 && $1 !~ /^#/ { print $2 " " $3 }' "$staged_github" > "$tmpdir/github-raw"
  LC_ALL=C sort -u "$tmpdir/github-raw" > "$tmpdir/github-keys"

  LC_ALL=C comm -23 "$tmpdir/authorized-keys" "$tmpdir/github-keys" > "$tmpdir/missing-keys"
  if [ -s "$tmpdir/missing-keys" ]; then
    printf 'error: authorized signer keys missing from GitHub account keys:\n' >&2
    cat "$tmpdir/missing-keys" >&2
    exit 1
  fi

  # 4. Print fingerprints from the staged copy for operator confirmation before replacing the active verifier.
  ssh-keygen -lf "$staged_signers"
  staged_ok=1
)
```

Review the printed fingerprints and confirm they match your independently authenticated release-signer set (and exclude any account-only GitHub keys). Any failure above leaves your existing `$HOME/.config/git/cpace-allowed-signers` untouched and removes the staged files. Only **after** confirming the fingerprints, atomically install the verified staged files as your active verifier:

```sh
mv "$HOME/.config/git/cpace-github-keys.staged" "$HOME/.config/git/cpace-github-keys" &&
mv "$HOME/.config/git/cpace-allowed-signers.staged" "$HOME/.config/git/cpace-allowed-signers"
```

(If the fingerprints do not match, do **not** run `mv`; instead remove the staged files with `rm -f "$HOME/.config/git/cpace-github-keys.staged" "$HOME/.config/git/cpace-allowed-signers.staged"` and stop.)

Replacing an older seven-entry catalogue: the project reduced its release signers from seven keys to three after `v0.1.3`. A trusted copy or installed `$HOME/.config/git/cpace-allowed-signers` that still lists seven keys accepts signatures from four keys that no longer sign releases. [Build the three-entry catalogue from DNS](#get-the-trusted-signer-file), repeat the setup steps above with it to replace your active verifier, and stop using the older copy as `TRUSTED_SIGNERS_FILE`. If you cannot get an independently authenticated copy, do not take one from an unverified checkout or from fetched GitHub account keys; stop as described under [Verify A Release Tag](#verify-a-release-tag). The three remaining keys include the one that signed `v0.1.0` through `v0.1.3`, so those tags still verify.

Migrating from an older shared global allowed-signers file: if you previously appended keys from `https://github.com/the-sarge.keys` to a shared global file (such as `~/.ssh/allowed_signers`), switch to the dedicated `$HOME/.config/git/cpace-allowed-signers` file above and confirm the effective path with `git config --show-origin --get gpg.ssh.allowedSignersFile` before running bare `git verify-tag` commands. If you clean up the shared global file, review `the-sarge@the-sarge.com` entries against the authorized release-signer catalogue while preserving unrelated trust entries for other repositories or principals.

### Verify The Tag

Fetch the exact requested tag ref from the canonical repository without bulk-fetching tags, capture the unpeeled `FETCH_HEAD` object ID, require an annotated tag whose signed `tag` header matches `$TAG`, verify its SSH signature, and inspect the exact verified object inside one fail-closed (`set -eu`) subshell so a failed fetch (which could leave a prior `FETCH_HEAD` intact if unwritable) or any failed type, name, or signature check aborts before verification, inspection, or checkout. Passing `-c gpg.ssh.allowedSignersFile=...` (recommended) overrides `gpg.ssh.allowedSignersFile` precedence over repository, worktree, and global Git config, while Git still honors independent signing settings such as `gpg.ssh.program` and `gpg.ssh.revocationFile`, so verification assumes a trusted local Git configuration and SSH verifier:

```sh
(
  set -eu
  TAG="vX.Y.Z"
  git fetch --no-tags -- https://github.com/the-sarge/cpace.git "refs/tags/${TAG}"
  TAG_OID="$(git rev-parse --verify FETCH_HEAD)"

  # Require an annotated tag object (not a lightweight tag) whose signed "tag" header matches $TAG.
  [ "$(git cat-file -t "$TAG_OID")" = "tag" ]
  signed_tag="$(git cat-file tag "$TAG_OID" | awk '/^$/ { exit } /^tag / { sub(/^tag /, ""); print; exit }')"
  [ "$signed_tag" = "$TAG" ]

  # Verify the exact fetched tag object using the dedicated allowed-signers file.
  git -c gpg.ssh.allowedSignersFile="$HOME/.config/git/cpace-allowed-signers" \
    verify-tag "$TAG_OID"

  # Inspect the verified tag, its tagger header, and the commit it names using $TAG_OID.
  git show --no-patch --format=fuller "$TAG_OID"
  git rev-list -n 1 "$TAG_OID"
  git cat-file tag "$TAG_OID" | awk '/^$/ { exit } /^tagger / { print; exit }'
)
```

If you prefer persistent checkout-local configuration instead of per-command `-c`, point this CPace checkout at the dedicated file and confirm the effective `gpg.ssh.allowedSignersFile` value inside the same fail-closed (`set -eu`) flow before running bare `git verify-tag "$TAG_OID"` (a repository or worktree setting overrides global configuration and a shared global file could retain extra keys for the same principal; as above, this assumes trusted `gpg.ssh.program` and `gpg.ssh.revocationFile` settings):

```sh
(
  set -eu
  TAG="vX.Y.Z"
  git config --local gpg.ssh.allowedSignersFile "$HOME/.config/git/cpace-allowed-signers"
  effective_signers="$(git config --get gpg.ssh.allowedSignersFile)"
  git config --show-origin --get gpg.ssh.allowedSignersFile
  [ "$effective_signers" = "$HOME/.config/git/cpace-allowed-signers" ]

  git fetch --no-tags -- https://github.com/the-sarge/cpace.git "refs/tags/${TAG}"
  TAG_OID="$(git rev-parse --verify FETCH_HEAD)"
  [ "$(git cat-file -t "$TAG_OID")" = "tag" ]
  signed_tag="$(git cat-file tag "$TAG_OID" | awk '/^$/ { exit } /^tag / { sub(/^tag /, ""); print; exit }')"
  [ "$signed_tag" = "$TAG" ]
  git verify-tag "$TAG_OID"
)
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

## Verify Release Author Identity

Official release tags should be authored by the project maintainer identity listed above. In the verified fail-closed output above, the `tagger` header printed from `$TAG_OID` should begin with:

```text
tagger Joshua Sargent <the-sarge@the-sarge.com> ...
```

Both the verified SSH signature identity and the `tagger` header on the same verified `$TAG_OID` object should correspond to the expected maintainer identity. If a future release is produced by automation, the release notes must identify that process and the process signing identity before the release is considered official.

## Verify Source Content

To check out the exact source tree referenced by the verified tag object (continuing inside a fail-closed flow rather than re-resolving a mutable local tag name):

```sh
(
  set -eu
  TAG="vX.Y.Z"
  git fetch --no-tags -- https://github.com/the-sarge/cpace.git "refs/tags/${TAG}"
  TAG_OID="$(git rev-parse --verify FETCH_HEAD)"
  [ "$(git cat-file -t "$TAG_OID")" = "tag" ]
  signed_tag="$(git cat-file tag "$TAG_OID" | awk '/^$/ { exit } /^tag / { sub(/^tag /, ""); print; exit }')"
  [ "$signed_tag" = "$TAG" ]
  git -c gpg.ssh.allowedSignersFile="$HOME/.config/git/cpace-allowed-signers" \
    verify-tag "$TAG_OID"
  git checkout --detach "${TAG_OID}^{commit}"
  git status --short
)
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

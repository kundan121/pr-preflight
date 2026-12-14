#!/usr/bin/env bash
# Fetch the contributing files of the corpus repos listed in testdata/corpus/manifest.tsv.
#
# Run it in Docker from the repo root, never on the host:
#   docker run --rm -v "$PWD":/src -w /src pr-preflight-dev bash scripts/fetch-corpus.sh [--all|name...]
#
# Repos are fetched at the pinned commit with a blobless, sparse, shallow clone into a
# throwaway directory inside the container. Only the files matched by PATTERNS are kept.
# mode=copy repos land in testdata/corpus/<name>/ (committed); mode=fetch repos land in
# testdata/corpus-fetched/<name>/ (gitignored). By default only mode=copy repos are
# fetched; pass --all to include mode=fetch, or list names to fetch just those.
set -euo pipefail

MANIFEST=testdata/corpus/manifest.tsv
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

# Files pr-preflight's collectors read. Sparse-checkout (no-cone) patterns, case-sensitive,
# so common case variants are listed.
PATTERNS='
/CONTRIBUTING*
/contributing*
/.github/CONTRIBUTING*
/.github/contributing*
/docs/CONTRIBUTING*
/docs/contributing*
/PULL_REQUEST_TEMPLATE*
/pull_request_template*
/.github/PULL_REQUEST_TEMPLATE*
/.github/pull_request_template*
/.github/PULL_REQUEST_TEMPLATE/
/docs/PULL_REQUEST_TEMPLATE*
/docs/pull_request_template*
/CODE_OF_CONDUCT*
/.github/CODE_OF_CONDUCT*
/AGENTS.md
/CLAUDE.md
/AI_POLICY*
/.github/AI_POLICY*
/docs/AI_POLICY*
/.github/copilot-instructions.md
/.github/workflows/
/.github/dco.yml
/.github/cla.yml
/cla.json
/.clabot
/.changeset/config.json
/.changeset/README.md
/commitlint.config.*
/.commitlintrc*
/lefthook.yml
/.lefthook.yml
/.husky/
/Makefile
/LICENSE*
/LICENCE*
/COPYING*
/license*
/licence*
'

# Only literal token-shaped values (16+ chars), not ${{ secrets.X }} or $VAR references.
REDACT_RE='(secret[-_]?key|private[-_]?key|api[-_]?key|access[-_]?token)[[:space:]]*[:=][[:space:]]*["'\'']?'
TOKEN_RE='[A-Za-z0-9+/=_-]{16,}'

fetch_one() {
  local name=$1 repo=$2 commit=$3 branch=$4 license=$5 mode=$6
  local dest
  if [ "$mode" = copy ]; then dest=testdata/corpus/$name; else dest=testdata/corpus-fetched/$name; fi
  local clone=$WORK/$name
  echo "== $name ($repo @ ${commit:0:12}, $mode)"
  git init -q "$clone"
  git -C "$clone" remote add origin "https://github.com/$repo.git"
  git -C "$clone" config core.sparseCheckout true
  git -C "$clone" sparse-checkout set --no-cone $PATTERNS
  git -C "$clone" fetch -q --depth 1 --filter=blob:none origin "$commit"
  git -C "$clone" -c advice.detachedHead=false checkout -q FETCH_HEAD

  rm -rf "$dest"
  mkdir -p "$dest/repo"
  local files
  # -t marks sparse (skip-worktree) entries with S; keep only checked-out files (H).
  files=$(cd "$clone" && git ls-files -t | sed -n 's/^H //p' | sort)
  local f skipped="" redacted=""
  while IFS= read -r f; do
    [ -n "$f" ] || continue
    case "$f" in
      LICENSE*|LICENCE*|COPYING*|license*|licence*)
        # Upstream licence goes next to the files, not inside repo/, so collectors don't see it.
        cp "$clone/$f" "$dest/UPSTREAM-$(basename "$f")"
        continue ;;
    esac
    case "$f" in
      *.png|*.jpg|*.jpeg|*.gif|*.svg|*.webp|*.ico) continue ;; # text rules only
    esac
    if [ -L "$clone/$f" ]; then
      skipped="$skipped $f(symlink)"
      continue
    fi
    mkdir -p "$dest/repo/$(dirname "$f")"
    cp "$clone/$f" "$dest/repo/$f"
    # Blank out key-like values (e.g. dev-default encryption keys in Makefiles) so
    # nothing secret-shaped is committed. Line numbers are kept.
    if grep -qiE "$REDACT_RE$TOKEN_RE" "$dest/repo/$f"; then
      sed -i -E "s#($REDACT_RE)$TOKEN_RE#\1<redacted by pr-preflight>#I" "$dest/repo/$f"
      redacted="$redacted $f"
    fi
  done <<< "$files"

  {
    echo "# $name"
    echo
    echo "Contributing files copied from https://github.com/$repo at commit \`$commit\`."
    echo "Default branch at fetch time: \`$branch\`. Upstream licence: $license (copy in UPSTREAM-*)."
    echo "Used only as read-only test input for pr-preflight. Regenerate with scripts/fetch-corpus.sh."
    if [ -n "$skipped" ]; then echo; echo "Skipped:$skipped"; fi
    if [ -n "$redacted" ]; then echo; echo "Key-like values redacted (line numbers unchanged) in:$redacted"; fi
    echo
    echo "Files:"
    echo
    (cd "$dest/repo" && find . -type f | sed 's|^\./|- |' | sort)
  } > "$dest/SOURCE.md"
  rm -rf "$clone"
}

want_all=0
names=()
for a in "$@"; do
  if [ "$a" = --all ]; then want_all=1; else names+=("$a"); fi
done

while IFS=$'\t' read -r name repo commit branch license mode; do
  case "$name" in ''|'#'*) continue ;; esac
  if [ ${#names[@]} -gt 0 ]; then
    printf '%s\n' "${names[@]}" | grep -qx "$name" || continue
  elif [ "$mode" = fetch ] && [ $want_all -eq 0 ]; then
    continue
  fi
  fetch_one "$name" "$repo" "$commit" "$branch" "$license" "$mode"
done < "$MANIFEST"
echo "done"

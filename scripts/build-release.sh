#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

dir=${1:?output directory}
tag=${2:?version tag}
base="https://github.com/${GITHUB_REPOSITORY:-HitKeep/skills}/releases/download/$tag"
bundle="hitkeep-analytics-${tag#v}.zip"

# GitHub publishes all assets as siblings. Start clean so the manifest covers exactly that set.
mkdir "$dir"
go run ./cmd/skillpack -public-dir "$dir" -base-url "$base" -bundle "$dir/$bundle"
cd "$dir"
sha256sum *.zip index.json > SHA256SUMS
sha256sum --check SHA256SUMS
unzip -tq "$bundle"
jq -er '.skills[] | [.name, .url, .digest] | @tsv' index.json |
  while IFS=$'\t' read -r name url digest; do
    test "$url" = "$base/$name.zip"
    printf '%s  %s.zip\n' "${digest#sha256:}" "$name" | sha256sum --check -
  done

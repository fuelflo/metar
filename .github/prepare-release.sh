#!/usr/bin/env bash
# Run from the repository root after downloading each artifact into its own folder.
set -euo pipefail
tag=${1:?Expected a version tag}
if [[ ! $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ || $tag != "$(cat VERSION)" ]]; then
  echo "Expected a vX.Y.Z tag matching VERSION" >&2
  exit 1
fi

awk -v version="$tag" '
  /^### / {
    if (found) exit
    found = ($3 == "(" version "," || $3 == "(" version ")")
    next
  }
  found { print }
' changelog.md > release-notes.md
if ! grep -q '[^[:space:]]' release-notes.md; then
  echo "Missing release notes for $tag in changelog.md" >&2
  exit 1
fi

mkdir release
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    name="metar-$tag-$os-$arch"
    if [[ $os == windows ]]; then name+=.exe; fi
    (
      cd "artifacts/$name"
      sha256sum "$name" | diff -u SHA256SUMS -
    )
    cp "artifacts/$name/$name" release/
  done
done
cp LICENSE release/
cd release
sha256sum metar-* > SHA256SUMS
sha256sum -c SHA256SUMS

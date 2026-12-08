#!/bin/sh
# Print the version a local build should report: the tag when HEAD is exactly a clean tag, and
# the dev default otherwise. A tag carries a v the reported version does not.
set -eu

tag=$(git describe --tags --exact-match --dirty 2>/dev/null || true)
case "$tag" in
"" | *-dirty) echo 0.1.0-dev ;;
*) echo "${tag#v}" ;;
esac

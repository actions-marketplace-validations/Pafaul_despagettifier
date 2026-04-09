#!/bin/sh
set -eu

# GitHub Actions passes action inputs as INPUT_<NAME> (uppercase).
# Map optional -sort and paths to the despagettifier CLI (flags before args).

paths_flat=$(printf '%s' "${INPUT_PATHS:-}" | tr '\n' ' ')

if [ -n "${INPUT_SORT:-}" ]; then
  # shellcheck disable=SC2086
  exec /despagettifier -sort "$INPUT_SORT" $paths_flat
fi

# shellcheck disable=SC2086
exec /despagettifier $paths_flat

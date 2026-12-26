#!/usr/bin/env bash
# Wait for the build workflow (docker image publish) for a commit.
#
# Usage: scripts/wait-image.sh [sha]   (default: HEAD)
#
# Exits 0 when there is no build run for the commit (e.g. a docs-only
# push, which the workflow's paths-ignore skips), so it can be chained
# unconditionally before a redeploy. Exits with the run's status otherwise.
set -euo pipefail

sha="${1:-$(git rev-parse HEAD)}"
workflow=build.yaml

# The run may not be visible to the API the instant the push lands.
run_id=""
for _ in $(seq 1 30); do
  run_id=$(gh run list --workflow="$workflow" --commit "$sha" \
    --json databaseId --jq '.[0].databaseId // empty')
  [ -n "$run_id" ] && break
  sleep 2
done

if [ -z "$run_id" ]; then
  echo "no $workflow run for ${sha:0:12} (nothing to wait for)"
  exit 0
fi

echo "waiting for $workflow run $run_id (${sha:0:12})..."
gh run watch "$run_id" --exit-status --interval 5

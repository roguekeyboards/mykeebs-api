#!/usr/bin/env bash
# Deletes what sam build and sam deploy leave in the local Docker store: the
# per-deploy <repo>:<function>-<hash>-latest tags of images no longer current,
# untagged images, and build cache beyond a fixed size. CI runners are thrown
# away after each job, so it does nothing there. A failed step only warns: the
# deploy before it has already succeeded.
set -uo pipefail

[[ -n "${CI:-}" ]] && exit 0

warn() { echo "docker-cleanup: $*" >&2; }

current=$(docker images -q --filter reference=apifunction:latest --filter reference=moderatefunction:latest)

docker images --format '{{.Repository}}:{{.Tag}} {{.ID}}' |
  while read -r ref id; do
    [[ "$ref" =~ :(api|moderate)function-.+-latest$ ]] || continue
    grep -qx "$id" <<<"$current" && continue
    # A floci Lambda container still running an old image keeps it until teardown.
    [[ -n "$(docker ps -aq --filter "ancestor=$id")" ]] && continue
    docker rmi "$ref" >/dev/null || warn "could not remove $ref"
  done

docker image prune -f >/dev/null || warn "image prune failed"
docker builder prune -f --max-used-space 10GB >/dev/null || warn "build cache prune failed"

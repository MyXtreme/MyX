#!/usr/bin/env bash
# Puts a version live: deploy.sh <full commit id>
#
# GitHub runs this over SSH once CI has passed, with a key that can run nothing
# else (see setup.sh). To go back a version, run it with the older commit.
set -Eeuo pipefail
cd "$(dirname "$(readlink -f "$0")")"

version=${1:-${SSH_ORIGINAL_COMMAND:-}}
if [[ ! $version =~ ^[0-9a-f]{40}$ ]]; then
  echo "usage: deploy.sh <full commit id>" >&2
  exit 2
fi
previous=$(sed -n 's/^VERSION=//p' .env)
branch=${DEPLOY_BRANCH:-main} # another one only by hand, to try it out
image=ghcr.io/myxtreme/myx-core

# The files here belong to the version as well, this script included: get them,
# then start over as the new script.
if [[ ${DEPLOY_CHECKED_OUT:-} != "$version" ]]; then
  git fetch --quiet origin "$branch"
  # A stolen key must not be able to run a commit that never got merged.
  if ! git merge-base --is-ancestor "$version" FETCH_HEAD; then
    echo "$version is not on $branch" >&2
    exit 1
  fi
  if [[ -n $previous ]] && git diff --quiet "$previous" "$version" -- ../../services/core .; then
    echo "nothing on the server changed since $previous"
    exit 0
  fi
  git checkout --quiet --detach "$version"
  DEPLOY_CHECKED_OUT=$version exec ./deploy.sh "$version"
fi

go_back() {
  trap - ERR
  echo "deploying $version failed" >&2
  docker rm --force myx-trial >/dev/null 2>&1 || true
  if [[ -n $previous ]]; then
    echo "going back to $previous" >&2
    git checkout --quiet --detach "$previous"
    VERSION=$previous docker compose up --detach --remove-orphans
  fi
  exit 1
}
trap go_back ERR

# Waits until a container answers on its port: ready <container> <port>. Shows
# its log if it never does.
ready() {
  local ip
  for _ in {1..30}; do
    ip=$(docker inspect --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1")
    if curl --fail --silent --output /dev/null "http://$ip:$2/readyz"; then
      return
    fi
    sleep 1
  done
  echo "nothing answers on port $2; the last lines of the log:" >&2
  docker logs --tail 20 "$1" >&2
  return 1
}

export VERSION=$version
docker image inspect "$image:$version" >/dev/null 2>&1 || docker compose pull api

# Going back a version doesn't undo a migration, so keep what was there.
docker compose up --detach --wait postgres
install -d -m 700 ~/backups
docker compose exec -T postgres pg_dump -U myx --format=custom myx >~/backups/before-"$version".dump
docker compose run --rm -T migrate

# First next to the live one: a version that can't start costs no downtime.
docker compose run --detach --name myx-trial --env RUN_WORKER=false api >/dev/null
ready myx-trial 8080
docker rm --force myx-trial >/dev/null

docker compose up --detach --remove-orphans
docker compose exec -T caddy caddy reload --config /etc/caddy/Caddyfile
ready "$(docker compose ps --quiet api)" 8080
ready "$(docker compose ps --quiet realtime)" 8081

trap - ERR
sed -i "s/^VERSION=.*/VERSION=$version/" .env
# The image before stays, to go back to. Older ones can be downloaded again.
docker image ls "$image" --format '{{.Repository}}:{{.Tag}}' | grep -vE ":($version|$previous)$" | xargs -r docker image rm >/dev/null || true
echo "live: $version"

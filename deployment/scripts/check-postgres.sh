#!/usr/bin/env bash
set -eu

# Only a fresh install can start with an empty volume.
volume=blog-postgres-19-data
container=$(docker container ls -aq --filter 'name=^/blog-postgres$')
if [[ -n $container ]]; then
  mount=$(docker inspect -f '{{range .Mounts}}{{if eq .Destination "/var/lib/postgresql"}}{{.Name}}{{end}}{{end}}' "$container")
  if [[ $mount != "$volume" ]]; then
    echo 'Migrate the existing database before deployment.' >&2
    exit 1
  fi
fi

fresh=false
if ! docker volume inspect blog-postgres-data >/dev/null 2>&1; then
  fresh=true
  docker volume inspect "$volume" >/dev/null 2>&1 || docker volume create "$volume" >/dev/null
fi

if ! docker volume inspect "$volume" >/dev/null ||
  ! docker run --rm --network none --mount "type=volume,source=$volume,target=/cluster,readonly" \
    --entrypoint sh postgres:19-alpine -ec '
      if [ "$1" = true ] && [ -z "$(ls -A /cluster)" ]; then exit 0; fi
      grep -qx 19 /cluster/19/docker/PG_VERSION
    ' sh "$fresh"; then
  echo 'Verify the PostgreSQL 19 restore before deployment. Keep the original volume.' >&2
  exit 1
fi

#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")"
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
export root scenario

docker() {
  case "$1 $2" in
    'container ls') if [[ $scenario == retry || $scenario == legacy ]]; then echo container; fi ;;
    'inspect -f') if [[ $scenario == retry ]]; then echo blog-postgres-19-data; fi ;;
    'volume inspect')
      if [[ $3 == blog-postgres-data ]]; then
        [[ $scenario == old || $scenario == migrated ]]
      else
        [[ -d $root/cluster ]]
      fi ;;
    'volume create') mkdir "$root/cluster" ;;
    'run --rm') sh -ec "${11//\/cluster/$root\/cluster}" sh "${13}" ;;
    *) return 1 ;;
  esac
}
export -f docker
check() {
  scenario=$1
  result=fail
  bash check-postgres.sh 2>/dev/null && result=ok
  [[ $result == "$2" ]] || { echo "$scenario expected $2, got $result"; exit 1; }
}
check old fail
check fresh ok
check retry ok
check legacy fail
check old fail
mkdir -p "$root/cluster/19/docker"
echo 15 > "$root/cluster/19/docker/PG_VERSION"
check fresh-dirty fail
check migrated fail
echo 19 > "$root/cluster/19/docker/PG_VERSION"
check migrated ok
check legacy fail

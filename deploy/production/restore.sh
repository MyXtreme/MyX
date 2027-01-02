#!/usr/bin/env bash
# Restores a backup from the bucket next to the live database, and counts the
# rows of both:
#
#   restore.sh                       the newest one. Only a test: the copy is
#                                    dropped again. Do this once in a while
#   restore.sh myx-….dump            that one
#   restore.sh --replace [name]      and make it the live database. The one it
#                                    replaces is kept under another name
set -euo pipefail
cd "$(dirname "$(readlink -f "$0")")"

replace=
if [[ ${1:-} == --replace ]]; then
  replace=yes
  shift
fi
name=${1:-$(docker compose run --rm -T rclone lsf --files-only bucket: | sort | tail -n 1)}
if [[ -z $name ]]; then
  echo "no backup in the bucket" >&2
  exit 1
fi

sql() { docker compose exec -T postgres psql -U myx -v ON_ERROR_STOP=1 -qAt "$@"; }

count() {
  sql -d "$1" <<'SQL'
SELECT format('%s.%s', table_schema, table_name),
       (xpath('/row/n/text()', query_to_xml(format('SELECT count(*) AS n FROM %I.%I', table_schema, table_name), false, true, '')))[1]
FROM information_schema.tables
WHERE table_type = 'BASE TABLE' AND table_schema NOT IN ('pg_catalog', 'information_schema')
ORDER BY 1;
SQL
}

echo "restoring $name"
install -d -m 700 ~/backups
docker compose run --rm -T rclone copyto "bucket:$name" "/backups/$name"
sql -d postgres -c 'DROP DATABASE IF EXISTS myx_restored WITH (FORCE)' -c 'CREATE DATABASE myx_restored'
docker compose exec -T postgres pg_restore -U myx --dbname=myx_restored --exit-on-error <~/backups/"$name"

{
  echo "table|live|restored"
  join -t '|' -a 1 -a 2 -e - -o 0,1.2,2.2 <(count myx | sort) <(count myx_restored | sort)
} | awk -F '|' '{ printf "%-32s %10s %10s\n", $1, $2, $3 }'

if [[ -z $replace ]]; then
  sql -d postgres -c 'DROP DATABASE myx_restored WITH (FORCE)'
  echo "the backup is good; nothing live changed"
  exit 0
fi

old=myx_until_$(date -u +%Y%m%d_%H%M%S)
docker compose stop api
sql -d postgres -c "ALTER DATABASE myx RENAME TO $old" -c 'ALTER DATABASE myx_restored RENAME TO myx'
docker compose run --rm -T migrate      # the backup may be older than the code
docker compose exec -T redis redis-cli FLUSHALL # the leaderboards are built again from Postgres
docker compose start api
echo "live again with $name. The old database is $old; to drop it:"
echo "  docker compose exec postgres dropdb -U myx $old"

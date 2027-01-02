#!/usr/bin/env bash
# Copies the whole database to the bucket. myx-backup.timer runs it every night.
# When anything fails it stops before the call at the end, and the monitor that
# waits for that call sends an email.
set -euo pipefail
cd "$(dirname "$(readlink -f "$0")")"

name=myx-$(date -u +%Y-%m-%dT%H%M%SZ).dump
install -d -m 700 ~/backups
docker compose exec -T postgres pg_dump -U myx --format=custom myx >~/backups/"$name"
docker compose run --rm -T rclone copyto "/backups/$name" "bucket:$name"

# Only after a good one, so a broken backup never costs an old one.
docker compose run --rm -T rclone delete --min-age 30d bucket:
find ~/backups -name '*.dump' -mtime +7 -delete

ping=$(sed -n 's/^BACKUP_PING_URL=//p' .env)
[[ -z $ping ]] || curl --fail --silent --show-error --max-time 10 --retry 5 --output /dev/null "$ping"
echo "backed up as $name"

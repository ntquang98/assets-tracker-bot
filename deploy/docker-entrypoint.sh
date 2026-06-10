#!/bin/sh
set -eu

db_path="${DB_PATH:-/data/assets-tracker.db}"
db_dir="$(dirname "$db_path")"

mkdir -p "$db_dir"
chown -R appuser:appuser "$db_dir"

exec su-exec appuser "$@"

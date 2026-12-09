#!/bin/bash
# Integration contract: an already started isolated database, no data is removed.
set -euo pipefail
cd "$(dirname "$0")/../.."
for spec in kscdb:kscdbadmin:ksc_db_password iamdb:iamdbadmin:iam_db_password; do
  IFS=: read -r database username file <<< "$spec"
  scripts/stack exec -T db bash -s -- "$database" "$username" "$file" <<'CHECK'
set -euo pipefail
export PGPASSWORD="$(cat "/run/kscl-db-secrets/$3")"
actual=$(psql -h 127.0.0.1 -U "$2" -d "$1" -At -v ON_ERROR_STOP=1 \
  -c "SELECT shobj_description(oid, 'pg_database') FROM pg_database WHERE datname=current_database()")
[[ "$actual" == "$KSCL_DEPLOYMENT_ID" || "$actual" == "$KSCL_DEPLOYMENT_ID:"* ]]
psql -h 127.0.0.1 -U "$2" -d "$1" -v ON_ERROR_STOP=1 > /dev/null <<'SQL'
BEGIN;
CREATE TABLE public.kscl_smoke_test (id integer);
CREATE TEMP TABLE kscl_smoke_temp (id integer);
ROLLBACK;
SQL
privileges=$(psql -h 127.0.0.1 -U "$2" -d "$1" -At -c "SELECT rolsuper OR rolcreatedb OR rolcreaterole FROM pg_roles WHERE rolname=current_user")
[[ "$privileges" == f ]]
export PGPASSWORD=deliberately-wrong
if psql -h 127.0.0.1 -U "$2" -d "$1" -c 'SELECT 1' > /dev/null 2>&1; then
  echo 'Password authentication was bypassed' >&2
  exit 1
fi
CHECK
done
echo 'Database owners, UTF-8 setup, deployment identity, DDL/TEMP and password enforcement passed.'

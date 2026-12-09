#!/bin/bash
set -euo pipefail
# Do not let a fresh/replaced DB silently generate a new identity.
for spec in kscdb:kscdbadmin:ksc_db_password iamdb:iamdbadmin:iam_db_password; do
    IFS=: read -r database username file <<< "$spec"
    export PGPASSWORD="$(cat "/run/secrets/$file")"
    found=$(psql -h db -U "$username" -d "$database" -At -v ON_ERROR_STOP=1 \
      -c "SELECT shobj_description(oid, 'pg_database') FROM pg_database WHERE datname=current_database()")
    python3 /usr/local/lib/kscl/runtime.py bind-database "$database" "$found"
done
unset PGPASSWORD

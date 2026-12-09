#!/bin/bash
set -euo pipefail
# Official entrypoint drops to postgres before initdb scripts run. Compose bind
# secrets retain host ownership; stage private copies before dropping root.
install -d -o postgres -g postgres -m 700 /run/kscl-db-secrets
for file in postgres_password ksc_db_password iam_db_password; do
    install -o postgres -g postgres -m 600 "/run/secrets/$file" "/run/kscl-db-secrets/$file"
done
exec /usr/local/bin/docker-entrypoint.sh "$@"

#!/bin/bash
# Exercise native POSIX ownership inside the image (not macOS bind-mount semantics).
set -euo pipefail
cd "$(dirname "$0")/../.."
image=$(scripts/stack config --format json | python3 -c 'import json,sys; print(json.load(sys.stdin)["services"]["db"]["image"])')
[[ -f container/db-entrypoint.sh ]] || { echo 'Missing root-to-postgres secret preparation' >&2; exit 1; }
docker run --rm --platform linux/amd64 --entrypoint bash \
  -v "$PWD/container/db-entrypoint.sh:/test-entrypoint.sh:ro" "$image" -c '
set -euo pipefail
mkdir -m 700 /run/secrets
for file in postgres_password ksc_db_password iam_db_password; do
  printf "fixture-only-test-password\n" > "/run/secrets/$file"
  chmod 600 "/run/secrets/$file"
done
if gosu postgres test -r /run/secrets/ksc_db_password; then
  echo "Fixture must enforce native file permissions" >&2; exit 1
fi
bash /test-entrypoint.sh bash -c '\''
  set -euo pipefail
  for file in postgres_password ksc_db_password iam_db_password; do
    test "$(stat -c %a /run/kscl-db-secrets/$file)" = 600
    test "$(stat -c %U /run/kscl-db-secrets/$file)" = postgres
    gosu postgres cmp /run/kscl-db-secrets/$file /run/kscl-db-secrets/postgres_password
    test "$(stat -c %a /run/secrets/$file)" = 600
  done
'\''
'
echo 'Private database secret staging passed under native POSIX permissions.'

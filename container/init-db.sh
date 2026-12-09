#!/bin/bash
set -euo pipefail
# Only called by the official PostgreSQL entrypoint on an empty PGDATA.
# psql literals are quoted by psql, passwords never interpolated into shell SQL.
ksc_password=$(cat /run/kscl-db-secrets/ksc_db_password)
iam_password=$(cat /run/kscl-db-secrets/iam_db_password)
psql --username "$POSTGRES_USER" --dbname postgres --set ON_ERROR_STOP=1 \
    --set ksc_password="$ksc_password" --set iam_password="$iam_password" \
    --set identity="$KSCL_DEPLOYMENT_ID:$(cat /proc/sys/kernel/random/uuid)" > /dev/null <<'SQL'
CREATE ROLE kscdbadmin LOGIN PASSWORD :'ksc_password';
CREATE ROLE iamdbadmin LOGIN PASSWORD :'iam_password';
CREATE DATABASE kscdb OWNER kscdbadmin ENCODING 'UTF8' TEMPLATE template0;
CREATE DATABASE iamdb OWNER iamdbadmin ENCODING 'UTF8' TEMPLATE template0;
REVOKE ALL ON DATABASE kscdb FROM PUBLIC;
REVOKE ALL ON DATABASE iamdb FROM PUBLIC;
GRANT CONNECT, TEMPORARY ON DATABASE kscdb TO kscdbadmin;
GRANT CONNECT, TEMPORARY ON DATABASE iamdb TO iamdbadmin;
COMMENT ON DATABASE kscdb IS :'identity';
COMMENT ON DATABASE iamdb IS :'identity';
SQL

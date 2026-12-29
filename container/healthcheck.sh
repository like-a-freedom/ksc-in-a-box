#!/bin/bash
set -euo pipefail
[[ -s /var/lib/kscl-state/ready && ! -e /var/lib/kscl-state/initializing ]]
systemctl is-active --quiet kscl-bootstrap.service
if [[ "$KSCL_ROLE" == server ]]; then
    for unit in kladminserver_srv.service kliam_srv.service klnagent_srv.service; do
        systemctl is-active --quiet "$unit"
    done
    # The listener answers 401 before KSC accepts GUI/OpenAPI sessions.
    # Vendor initialization wait also checks the bundled local Network Agent.
    timeout 5s /opt/kaspersky/ksc64/sbin/klnagchk -nagwait > /dev/null 2>&1
    export PGCONNECT_TIMEOUT=3
    for spec in kscdb:kscdbadmin:ksc_db_password iamdb:iamdbadmin:iam_db_password; do
        IFS=: read -r database username file <<< "$spec"
        PGPASSWORD="$(cat "/run/secrets/$file")" psql -h db -U "$username" -d "$database" \
            -At -v ON_ERROR_STOP=1 -c 'SELECT 1' > /dev/null
    done
    curl --fail --silent --show-error --noproxy '*' --max-time 8 \
        --cacert /var/opt/kaspersky/klnagent_srv/iam/main_certificate.pem \
        --resolve "$KSCL_SERVER_ADDRESS:4444:127.0.0.1" \
        "https://$KSCL_SERVER_ADDRESS:4444/.well-known/openid-configuration" \
        | python3 -c 'import json,os,sys; p=json.load(sys.stdin); assert p["issuer"] == "https://" + os.environ["KSCL_SERVER_ADDRESS"] + ":4444/"; assert p["token_endpoint"] and p["authorization_endpoint"]'
    code=$(curl --silent --show-error --noproxy '*' --max-time 8 \
        --cacert /var/opt/kaspersky/klnagent_srv/1093/cert/klserver.cer \
        --resolve "$KSCL_SERVER_ADDRESS:13299:127.0.0.1" \
        --request POST -H 'Content-Type: application/json' --data '{}' \
        -o /dev/null -w '%{http_code}' \
        "https://$KSCL_SERVER_ADDRESS:13299/api/v1.0/Session.StartSession")
    [[ "$code" == 401 ]]
elif [[ "$KSCL_ROLE" == endpoint ]]; then
    systemctl is-active --quiet klnagent64.service
    systemctl is-active --quiet kesl.service
    timeout 15s /opt/kaspersky/klnagent64/sbin/klnagchk > /dev/null 2>&1
    # --app-info exits non-zero before databases are loaded; --get-app-settings verifies daemon IPC.
    timeout 15s /opt/kaspersky/kesl/bin/kesl-control --get-app-settings > /dev/null 2>&1
else
    systemctl is-active --quiet KSCWebConsole.service
    # Console's own self-signed TLS is replaced by operator certificates for deployment.
    curl --fail --silent --show-error --insecure --max-time 8 "https://127.0.0.1:${KSCL_CONSOLE_PORT:-8080}/" -o /dev/null
fi

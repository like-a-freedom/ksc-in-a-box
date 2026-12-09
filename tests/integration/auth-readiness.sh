#!/bin/bash
# Run inside an isolated server. Hold its local agent before server initialization.
set -euo pipefail
restore() {
    systemctl kill --kill-whom=main --signal=CONT klnagent_srv.service || true
    systemctl start kladminserver_srv.service klnagent_srv.service
}
trap restore EXIT
systemctl stop kladminserver_srv.service klnagent_srv.service
systemctl start klnagent_srv.service
systemctl kill --kill-whom=main --signal=STOP klnagent_srv.service
systemctl start kladminserver_srv.service
deadline=$((SECONDS + 60))
while true; do
    code=$(curl --silent --noproxy '*' --max-time 2 \
        --cacert /var/opt/kaspersky/klnagent_srv/1093/cert/klserver.cer \
        --resolve "$KSCL_SERVER_ADDRESS:13299:127.0.0.1" \
        --request POST -H 'Content-Type: application/json' --data '{}' \
        -o /dev/null -w '%{http_code}' \
        "https://$KSCL_SERVER_ADDRESS:13299/api/v1.0/Session.StartSession") || true
    [[ "$code" == 401 ]] && break
    (( SECONDS < deadline )) || { echo 'FAIL: OpenAPI listener did not start' >&2; exit 1; }
    sleep 1
done
if /usr/local/lib/kscl/healthcheck.sh > /dev/null 2>&1; then
    echo 'FAIL: server reported healthy before local agent initialization' >&2
    exit 1
fi
echo 'PASS: an OpenAPI 401 response alone does not establish authentication readiness'

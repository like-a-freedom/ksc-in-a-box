#!/bin/bash
# Run inside the server acceptance container. Always restore the local agent.
set -euo pipefail
trap 'systemctl start klnagent_srv.service' EXIT
systemctl stop klnagent_srv.service
if /usr/local/lib/kscl/healthcheck.sh > /dev/null 2>&1; then
  echo 'FAIL: server reported healthy with required local agent stopped' >&2
  exit 1
fi
echo 'PASS: missing required service is not healthy'

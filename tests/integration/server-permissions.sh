#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/../.."
image=$(scripts/stack config --format json | python3 -c 'import json,sys; print(json.load(sys.stdin)["services"]["server"]["image"])')
docker run --rm --platform linux/amd64 --entrypoint bash "$image" -c '
set -euo pipefail
runuser -u ksc -- test -x /opt/kaspersky/ksc64/sbin/klcsexec
runuser -u ksc -- test -r /opt/kaspersky/ksc64/sbin/klserver
runuser -u ksciam -- test -x /opt/kaspersky/ksc64/sbin/kliam
'
echo 'Server service users can access required image files in a clean container.'

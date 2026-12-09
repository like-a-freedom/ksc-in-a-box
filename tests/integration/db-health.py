#!/usr/bin/env python3
"""DB health must reject postgres's socket-only initdb temporary instance."""
import json
import pathlib
import subprocess
root = pathlib.Path(__file__).resolve().parents[2]
stack = str(root / 'scripts/stack')
config = json.loads(subprocess.check_output([stack, 'config', '--format', 'json']))
health = config['services']['db']['healthcheck']['test']
assert health[0] == 'CMD-SHELL'
script = r'''
set -euo pipefail
fixture=$(mktemp -d /tmp/kscl-health.XXXXXX)
chown postgres:postgres "$fixture"
cleanup() {
 gosu postgres pg_ctl -D "$fixture/data" -m immediate stop >/dev/null 2>&1 || true
 rm -rf "$fixture"
}
trap cleanup EXIT
gosu postgres initdb -D "$fixture/data" --auth=trust > /dev/null
gosu postgres pg_ctl -D "$fixture/data" -o "-c listen_addresses='' -p 5433 -k $fixture" -w start > /dev/null
if PGHOST="$fixture" PGPORT=5433 bash -c "$1" > /dev/null 2>&1; then
 echo 'FAIL: socket-only initdb temporary server qualifies as healthy' >&2
 exit 1
fi
echo 'PASS: temporary socket-only PostgreSQL is not healthy'
'''
subprocess.run([stack, 'exec', '-T', 'db', 'bash', '-s', '--', health[1]], input=script, text=True, check=True)

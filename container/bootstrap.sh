#!/bin/bash
set -euo pipefail
umask 077
state=/var/lib/kscl-state
mkdir -p "$state"
# On recreation vendor services are loaded from their own persisted directory.
[[ ! -e "$state/initializing" ]] || { echo 'Interrupted setup: see recovery instructions.' >&2; exit 1; }
log=/run/kscl/installer.log
trap 'rm -f /run/kscl/answers /run/kscl/agent-answers /run/kscl/kesl-autoinstall.ini; echo "Bootstrap failed; inspect /run/kscl/installer.log as root. No automatic reinitialization." >&2' ERR
if [[ "$KSCL_ROLE" == server ]]; then
    /usr/local/lib/kscl/check-databases.sh
fi
if [[ -f "$state/ready" ]]; then exit 0; fi
touch "$state/initializing"
if [[ "$KSCL_ROLE" == server ]]; then
    export KLAUTOANSWERS=/run/kscl/answers
    python3 /usr/local/lib/kscl/runtime.py run dpkg --configure ksc64
    python3 /usr/local/lib/kscl/runtime.py save-units
    systemctl daemon-reload
    for unit in kladminserver_srv.service kliam_srv.service; do
        systemctl is-active --quiet "$unit"
    done
    python3 /usr/local/lib/kscl/runtime.py run timeout 600s /opt/kaspersky/ksc64/sbin/klnagchk -nagwait
    python3 /usr/local/lib/kscl/runtime.py create-admin
    mkdir -p /trust
    # Share certificates and the registration token with the console, not private keys.
    install -m 600 /var/opt/kaspersky/klnagent_srv/1093/cert/klserver.cer /trust/klserver.cer
    install -m 600 /var/opt/kaspersky/klnagent_srv/iam/main_certificate.pem /trust/main_certificate.pem
    install -m 600 /var/opt/kaspersky/klnagent_srv/iam/initial_token.txt /trust/initial_token.txt
    python3 /usr/local/lib/kscl/lab_auth.py
elif [[ "$KSCL_ROLE" == endpoint ]]; then
    export KLAUTOANSWERS=/run/kscl/agent-answers
    python3 /usr/local/lib/kscl/runtime.py run dpkg --configure klnagent64
    unset KLAUTOANSWERS
    python3 /usr/local/lib/kscl/runtime.py run dpkg --configure kesl
    python3 /usr/local/lib/kscl/runtime.py run /opt/kaspersky/kesl/bin/kesl-setup.pl --autoinstall=/run/kscl/kesl-autoinstall.ini
    python3 /usr/local/lib/kscl/runtime.py save-units
    systemctl daemon-reload
    for unit in klnagent64.service kesl.service; do
        systemctl is-active --quiet "$unit"
    done
    hb_ok=0
    for _ in $(seq 1 12); do
        if python3 /usr/local/lib/kscl/runtime.py run timeout 30s /opt/kaspersky/klnagent64/sbin/klnagchk -sendhb; then
            hb_ok=1
            break
        fi
        sleep 5
    done
    [[ "$hb_ok" == 1 ]] || { echo 'Initial Network Agent synchronization failed.' >&2; exit 1; }
    # --app-info exits non-zero before databases are loaded; --get-app-settings verifies daemon IPC.
    python3 /usr/local/lib/kscl/runtime.py run timeout 30s /opt/kaspersky/kesl/bin/kesl-control --get-app-settings
else
    for file in klserver.cer main_certificate.pem initial_token.txt; do
        test -s "/trust/$file"
    done
    python3 /usr/local/lib/kscl/runtime.py run dpkg --configure ksc-web-console
    # Vendor postinst does not propagate setup.js failure. Check the actual service.
    systemctl is-active --quiet KSCWebConsole.service
fi
rm -f /run/kscl/answers /run/kscl/agent-answers /run/kscl/kesl-autoinstall.ini "$log"
python3 /usr/local/lib/kscl/runtime.py pair-volumes
install -m 600 /run/kscl/manifest.json "$state/ready"
rm "$state/initializing"
echo "Public KSC $KSCL_ROLE initialization completed."

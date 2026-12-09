#!/bin/bash
# Run inside the independent client only, after systemd starts.
set -euo pipefail
: "${KSCL_SERVER_ADDRESS:?Set server address}"
[[ ${KSCL_ACCEPT_EULA:-no} == yes ]] || { echo 'Accept the agent EULA explicitly'; exit 1; }
[[ $KSCL_SERVER_ADDRESS =~ ^[a-zA-Z0-9][a-zA-Z0-9.-]*$ ]] || exit 1
umask 077
printf '%s\n' KLNAGENT_AUTOINSTALL=1 EULA_ACCEPTED=1 \
  "KLNAGENT_SERVER=$KSCL_SERVER_ADDRESS" KLNAGENT_PORT=14000 KLNAGENT_SSLPORT=13000 \
  KLNAGENT_USESSL=1 KLNAGENT_GW_MODE=2 > /run/agent-answers
KLAUTOANSWERS=/run/agent-answers dpkg --configure klnagent64
rm /run/agent-answers
echo 'Agent configured. Check klnagchk separately after the first connection.'

#!/bin/bash
set -euo pipefail
umask 077
# Docker mounts only this container's cgroup namespace read-only by default.
# Require a private namespace; never bind the host cgroup tree.
mount -o remount,rw /sys/fs/cgroup
mkdir -p /run/kscl
python3 /usr/local/lib/kscl/runtime.py
# Existing vendor units start during systemd boot. Validate DB pairing BEFORE
# PID 1 can launch them, not in a concurrent bootstrap oneshot.
if [[ ${KSCL_ROLE} == server && -f /var/lib/kscl-state/ready ]]; then
    /usr/local/lib/kscl/check-databases.sh
fi
exec /sbin/init

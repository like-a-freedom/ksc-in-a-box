# Optional, independent acceptance client; not part of the default lab stack.
FROM ubuntu:26.04@sha256:a8417def3fc37c2d8cf513fe69ef871d415a45a27847779fae461c5047710edd
ENV container=docker DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends systemd systemd-sysv dbus curl ca-certificates perl libcap2-bin libatomic1 libnss3 libnspr4 \
 && rm -rf /var/lib/apt/lists/*
RUN curl -fL --retry 3 -o /root/agent.deb 'https://products.s.kaspersky-labs.com/administrationkit/ksc10/17.0.0.3992/english-INT-33392268-en/5bad0ec1688b4d6ab0a28ab5a2c32c6f/klnagent64_17.0.0-3992_amd64.deb' \
 && echo 'af171821101efa19fe51239993a2d3a47c27fc33fdbfccb073314d5152d68bd1  /root/agent.deb' | sha256sum -c - \
 && dpkg --unpack /root/agent.deb && rm /root/agent.deb \
 && systemctl set-default multi-user.target && truncate -s 0 /etc/machine-id
STOPSIGNAL SIGRTMIN+3
ENTRYPOINT ["/bin/bash", "-c", "mount -o remount,rw /sys/fs/cgroup; exec /sbin/init"]

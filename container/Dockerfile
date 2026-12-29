# syntax=docker/dockerfile:1
FROM ubuntu:26.04@sha256:a8417def3fc37c2d8cf513fe69ef871d415a45a27847779fae461c5047710edd AS base
ENV container=docker DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
    systemd systemd-sysv dbus ca-certificates curl python3 \
    && rm -rf /var/lib/apt/lists/*
COPY container/entrypoint.sh container/runtime.py container/bootstrap.sh container/healthcheck.sh container/kscl-bootstrap.service /usr/local/lib/kscl/
RUN install -m 644 /usr/local/lib/kscl/kscl-bootstrap.service /etc/systemd/system/ \
    && systemctl enable kscl-bootstrap.service \
    && systemctl set-default multi-user.target \
    && truncate -s 0 /etc/machine-id \
    && mkdir -p /var/lib/kscl-state /trust
STOPSIGNAL SIGRTMIN+3
ENTRYPOINT ["/usr/local/lib/kscl/entrypoint.sh"]

FROM base AS server
RUN apt-get update && apt-get install -y --no-install-recommends \
    perl libcap2-bin libnss3 libnspr4 libatomic1 postgresql-client \
    && rm -rf /var/lib/apt/lists/*
RUN groupadd -g 1999 kladmins \
    && useradd -u 1999 -g kladmins -M -s /usr/sbin/nologin ksc \
    && useradd -u 1998 -g kladmins -M -s /usr/sbin/nologin ksciam
RUN curl --fail --location --retry 3 --retry-all-errors --retry-delay 2 -o /tmp/product.deb \
    'https://products.s.kaspersky-labs.com/administrationkit/ksc10/17.0.0.3992/english-INT-33392268-en/aebb484b2e3545279a4dc0d3ea9c2adf/ksc64_17.0.0-3992_amd64.deb' \
    && echo 'e39a2df991638d309da6af7b766e28943321dd534b8f693907da227078bc5d37  /tmp/product.deb' | sha256sum -c - \
    && dpkg --unpack /tmp/product.deb && rm /tmp/product.deb \
    && printf '17.0.0.3992\n' > /usr/local/share/kscl-version \
    # Keep vendor payload permissions in the unpack layer: /opt is image-backed.
    && chown -R root:kladmins /opt/kaspersky/ksc64 \
    && chmod -R u+rw,g+r /opt/kaspersky/ksc64 \
    && chmod ug=rx /opt/kaspersky/ksc64/sbin/klcsexec \
    && chmod 755 /opt/kaspersky/ksc64/sbin/protcomp \
    && find /opt/kaspersky/ksc64/sbin/protcomp -iname '*.esm' -type f -exec chmod 640 {} + \
    && find /opt/kaspersky/ksc64/sbin/protcomp/esm.db -type f -exec chmod 640 {} + \
    && find /opt/kaspersky/ksc64/sbin/protcomp/esm.db -type d -exec chmod 755 {} +
COPY container/check-databases.sh container/lab_auth.py /usr/local/lib/kscl/
RUN dpkg-query -W -f='${binary:Package}=${Version}\n' | sort | sha256sum | cut -d ' ' -f1 > /usr/local/share/kscl-fingerprint
ENV KSCL_ROLE=server

FROM base AS console
RUN curl --fail --location --retry 3 --retry-all-errors --retry-delay 2 -o /tmp/product.deb \
    'https://products.s.kaspersky-labs.com/administrationkit/ksc10/17.0.0.3992/english-INT-47003992-en/32ae17775474446299ee2707f0658199/ksc-web-console-17.0.14734.x86_64.deb' \
    && echo '44256df45ce5a4eb13eec6b82ca3708cc8dd123098eb2c4f4ced98696acf994b  /tmp/product.deb' | sha256sum -c - \
    && dpkg --unpack /tmp/product.deb && rm /tmp/product.deb \
    && printf '17.0.14734\n' > /usr/local/share/kscl-version
RUN dpkg-query -W -f='${binary:Package}=${Version}\n' | sort | sha256sum | cut -d ' ' -f1 > /usr/local/share/kscl-fingerprint
ENV KSCL_ROLE=console

FROM base AS endpoint
RUN apt-get update && apt-get install -y --no-install-recommends \
    perl libcap2-bin libatomic1 libnss3 libnspr4 iptables locales procps \
    && sed -i 's/^# *en_US.UTF-8 UTF-8/en_US.UTF-8 UTF-8/' /etc/locale.gen \
    && locale-gen en_US.UTF-8 \
    && rm -rf /var/lib/apt/lists/*
RUN curl --fail --location --retry 3 --retry-all-errors --retry-delay 2 -o /tmp/klnagent.deb \
    'https://products.s.kaspersky-labs.com/administrationkit/ksc10/17.0.0.3992/english-INT-33392268-en/5bad0ec1688b4d6ab0a28ab5a2c32c6f/klnagent64_17.0.0-3992_amd64.deb' \
    && echo 'af171821101efa19fe51239993a2d3a47c27fc33fdbfccb073314d5152d68bd1  /tmp/klnagent.deb' | sha256sum -c - \
    && dpkg --unpack /tmp/klnagent.deb && rm /tmp/klnagent.deb \
    && curl --fail --location --retry 3 --retry-all-errors --retry-delay 2 -o /tmp/kesl.deb \
    'https://products.s.kaspersky-labs.com/endpoints/keslinux10/12.5.0.1569/multilanguage-INT-12.5.0.1569/bea1bdf31c994da9b2ff31980a4c2f44/kesl_12.5.0-1569_amd64.deb' \
    && echo 'ad1c5cfd7e14a704a3727e6ae04caec747bde09867805d175f7055bc073382ef  /tmp/kesl.deb' | sha256sum -c - \
    && dpkg --unpack /tmp/kesl.deb && rm /tmp/kesl.deb \
    && printf '17.0.0.3992+kesl-12.5.0.1569\n' > /usr/local/share/kscl-version
RUN dpkg-query -W -f='${binary:Package}=${Version}\n' | sort | sha256sum | cut -d ' ' -f1 > /usr/local/share/kscl-fingerprint
ENV KSCL_ROLE=endpoint

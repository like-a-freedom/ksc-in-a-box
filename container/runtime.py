#!/usr/bin/env python3
"""Validate operator input and render private vendor installer configuration."""
import json
import os
import pathlib
import re
import sys
import subprocess
import uuid


def password(value):
    if not re.fullmatch(r'[A-Za-z0-9_-]{16,128}', value):
        raise ValueError('password must contain 16–128 ASCII letters, digits, _ or -')
    return value


def admin_password(value):
    value = password(value)
    groups = sum(bool(re.search(pattern, value)) for pattern in (r'[a-z]', r'[A-Z]', r'[0-9]', r'[_-]'))
    if groups < 3 or 'kscadmin' in value.lower():
        raise ValueError('administrator password needs three character classes and must not contain the username')
    return value


def hostname(value):
    if not re.fullmatch(r'(?=.{1,253}$)[A-Za-z0-9](?:[A-Za-z0-9.-]*[A-Za-z0-9])?', value):
        raise ValueError('invalid server or console address')
    return value


def secret(name):
    return password(pathlib.Path('/run/secrets', name).read_text().rstrip('\n'))


def private_write(path, content):
    path = pathlib.Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    os.fchmod(fd, 0o600)
    with os.fdopen(fd, 'w') as stream:
        stream.write(content)


def check_state(state, expected):
    state = pathlib.Path(state)
    if (state / 'initializing').exists():
        raise ValueError('initialization was interrupted; preserve volumes and inspect root-only installer log before recovery')
    if (state / 'ready').exists():
        if json.loads((state / 'ready').read_text()) != expected:
            raise ValueError('deployment, package fingerprint, version or addresses differ from existing volumes')


def server_answers(address, server_password, iam_password):
    values = {
        'EULA_ACCEPTED': '1', 'PP_ACCEPTED': '1',
        'KLSRV_UNATT_SERVERADDRESS': hostname(address),
        'KLSRV_UNATT_IAM_ADDRESS': hostname(address),
        'KLSRV_UNATT_PORT_SRV_SSL': '13000', 'KLSRV_UNATT_PORT_KLOAPI': '13299',
        'KLSRV_UNATT_NETRANGETYPE': '1', 'KLSRV_UNATT_DBMS_TYPE': 'postgres',
        'KLSRV_UNATT_DBMS_INSTANCE': 'db', 'KLSRV_UNATT_DBMS_PORT': '5432',
        'KLSRV_UNATT_DB_NAME': 'kscdb', 'KLSRV_UNATT_DBMS_LOGIN': 'kscdbadmin',
        'KLSRV_UNATT_DBMS_PASSWORD': password(server_password),
        'KLSRV_UNATT_DBMS_IAM_TYPE': 'postgres', 'KLSRV_UNATT_DBMS_IAM_INSTANCE': 'db',
        'KLSRV_UNATT_DBMS_IAM_PORT': '5432', 'KLSRV_UNATT_DB_IAM_NAME': 'iamdb',
        'KLSRV_UNATT_DBMS_IAM_LOGIN': 'iamdbadmin',
        'KLSRV_UNATT_DBMS_IAM_PASSWORD': password(iam_password),
        'KLSRV_UNATT_KLADMINSGROUP': 'kladmins', 'KLSRV_UNATT_KLSRVUSER': 'ksc',
        'KLSRV_UNATT_KLSVCUSER': 'ksc', 'KLSRV_UNATT_KLIAMUSER': 'ksciam',
    }
    return ''.join(f'{key}={value}\n' for key, value in values.items())


def console_answers(console, server, port=8080):
    port = int(port)
    if not 1 <= port <= 65535:
        raise ValueError('console port must be between 1 and 65535')
    return {'webConsoleAddress': hostname(console), 'port': port, 'defaultLangId': 1033,
            'enableLog': False, 'acceptEula': True, 'trusted': {'KSC': {
                'iamHost': hostname(server), 'iamOAuthPort': 4444, 'iamProxyPort': 9050,
                'iamCertPath': '/trust/main_certificate.pem',
                'iamPATPath': '/trust/initial_token.txt', 'kscPort': 13299,
                'kscCertPath': '/trust/klserver.cer'}}}


def run_private(command, values, path):
    private_write(path, '')
    with pathlib.Path(path).open('a') as log:
        with subprocess.Popen(command, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                              text=True, errors='replace') as process:
            for line in process.stdout:
                for value in values:
                    if value:
                        line = line.replace(value, '[REDACTED]')
                log.write(line)
                log.flush()
            return process.wait()


def volume_markers(role):
    roots = ['/var/lib/kscl-state', '/etc', '/var/opt/kaspersky', '/var/lib/dpkg']
    roots += ['/trust'] if role == 'server' else ['/var/lib/ksc-web-console']
    return [pathlib.Path(root, '.kscl-pair') for root in roots]


def check_volume_pairing(paths, ready):
    values = [path.read_text().strip() if path.exists() else None for path in paths]
    if ready:
        if not values[0] or any(value != values[0] for value in values):
            raise ValueError('Missing or mixed product volumes; restore a consistent set')
    elif any(value is not None for value in values):
        raise ValueError('Initialized product volumes without matching state; refusing setup')


def pair_volumes(paths):
    if any(path.exists() for path in paths):
        check_volume_pairing(paths, True)
        return
    identity = str(uuid.uuid4())
    for path in paths:
        private_write(path, identity + '\n')


def bind_database(path, actual, deployment, ready):
    if actual != deployment and not actual.startswith(deployment + ':'):
        raise ValueError('Database belongs to another deployment')
    path = pathlib.Path(path)
    if path.exists():
        if path.read_text().strip() != actual:
            raise ValueError('Database volume was replaced; refusing to reuse server identity')
    elif ready:
        raise ValueError('Database identity binding missing; restore consistent state')
    else:
        private_write(path, actual + '\n')


def persist_units(source='/usr/lib/systemd/system', target='/etc/systemd/system'):
    # The public installer generates these outside its DEB payload. /etc is
    # persisted; systemd gives these copies precedence after recreation.
    for name in ('kladminserver_srv', 'kliam_srv', 'klnagent_srv', 'klwebsrv_srv', 'klactprx_srv', 'klcssnmp_srv'):
        text = pathlib.Path(source, name + '.service').read_text()
        path = pathlib.Path(target, name + '.service')
        private_write(path, text)
        path.chmod(0o644)


def main():
    if sys.argv[1:] == ['pair-volumes']:
        pair_volumes(volume_markers(os.environ['KSCL_ROLE']))
        return
    if len(sys.argv) == 4 and sys.argv[1] == 'bind-database':
        bind_database(pathlib.Path('/var/lib/kscl-state', 'database-' + sys.argv[2]),
                      sys.argv[3], os.environ['KSCL_DEPLOYMENT_ID'],
                      pathlib.Path('/var/lib/kscl-state/ready').exists())
        return
    if sys.argv[1:] == ['save-units']:
        persist_units()
        return
    if sys.argv[1:] == ['create-admin']:
        values = [p.read_text().strip() for p in pathlib.Path('/run/secrets').glob('*')]
        for username, name in (('kscadmin', 'admin_password'), ('kscmfaadmin', 'mfa_admin_password')):
            command = ['/opt/kaspersky/ksc64/sbin/kladduser', '-n', username, '-p', admin_password(secret(name))]
            if username == 'kscadmin':
                command += ['-so', '/run/kscl/admin-id.json']
            status = run_private(command, values, '/run/kscl/installer.log')
            if status:
                sys.exit(status)
        return
    if len(sys.argv) > 1 and sys.argv[1] == 'run':
        values = [p.read_text().strip() for p in pathlib.Path('/run/secrets').glob('*')]
        sys.exit(run_private(sys.argv[2:], values, '/run/kscl/installer.log'))

    role = os.environ['KSCL_ROLE']
    version = pathlib.Path('/usr/local/share/kscl-version').read_text().strip()
    identity = os.environ['KSCL_DEPLOYMENT_ID']
    if not re.fullmatch(r'[a-zA-Z0-9-]{8,64}', identity):
        raise ValueError('invalid deployment ID')
    expected = {'deployment_id': identity, 'version': version,
                'server_address': os.environ['KSCL_SERVER_ADDRESS'],
                'console_address': os.environ['KSCL_CONSOLE_ADDRESS'],
                'image_fingerprint': pathlib.Path('/usr/local/share/kscl-fingerprint').read_text().strip()}
    if role == 'console':
        expected['console_port'] = int(os.environ.get('KSCL_CONSOLE_PORT', '8080'))
    check_state('/var/lib/kscl-state', expected)
    ready = pathlib.Path('/var/lib/kscl-state/ready').exists()
    check_volume_pairing(volume_markers(role), ready)
    if role == 'server':
        certs = [pathlib.Path('/var/opt/kaspersky/klnagent_srv', item) for item in
                 ('1093/cert/klserver.cer', 'iam/main_certificate.pem')]
        installed = pathlib.Path('/etc/systemd/system/kladminserver_srv.service').exists()
        if ready and (not installed or not all(path.is_file() for path in certs)):
            raise ValueError('Server configuration or identity missing from paired volumes')
        if not ready and (installed or any(path.exists() for path in certs)):
            raise ValueError('Existing server identity without ready state; refusing setup')
    private_write('/run/kscl/manifest.json', json.dumps(expected))
    hostname(os.environ['KSCL_SERVER_ADDRESS'])
    hostname(os.environ['KSCL_CONSOLE_ADDRESS'])
    # Config is passed to the systemd bootstrap service through a private tmpfs file.
    private_write('/run/kscl/environment', ''.join(
        f'{key}={os.environ[key]}\n' for key in (
            'KSCL_ROLE', 'KSCL_DEPLOYMENT_ID', 'KSCL_SERVER_ADDRESS',
            'KSCL_CONSOLE_ADDRESS', 'KSCL_CONSOLE_PORT', 'KSCL_ACCEPT_EULA', 'KSCL_ACCEPT_PRIVACY')))
    if pathlib.Path('/var/lib/kscl-state/ready').exists():
        return
    if os.environ.get('KSCL_ACCEPT_EULA') != 'yes' or os.environ.get('KSCL_ACCEPT_PRIVACY') != 'yes':
        raise ValueError('operator must explicitly accept EULA and Privacy Policy in stack.env')
    if role == 'server':
        private_write('/run/kscl/answers', server_answers(
            os.environ['KSCL_SERVER_ADDRESS'], secret('ksc_db_password'), secret('iam_db_password')))
        admin_password(secret('admin_password'))
        admin_password(secret('mfa_admin_password'))
    else:
        private_write('/etc/ksc-web-console-setup.json', json.dumps(console_answers(
            os.environ['KSCL_CONSOLE_ADDRESS'], os.environ['KSCL_SERVER_ADDRESS'], os.environ['KSCL_CONSOLE_PORT'])))


if __name__ == '__main__':
    try:
        main()
    except (ValueError, KeyError, OSError) as exc:
        print(f'KSC preflight: {exc}', file=sys.stderr)
        sys.exit(1)

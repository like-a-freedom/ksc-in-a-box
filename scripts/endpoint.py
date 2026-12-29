"""Initialize and manage the optional Linux endpoint (Network Agent and KESL)."""
import os
import pathlib
import re
import subprocess
import tempfile

from configure import hostname, private_write

DEFAULT_HOSTNAME = 'kscl-endpoint'


def add_options(parser):
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--with-endpoint', dest='with_endpoint', action='store_true',
                      help='Start the managed Linux endpoint container (Network Agent and KESL)')
    mode.add_argument('--without-endpoint', dest='with_endpoint', action='store_false',
                      help='Skip the managed Linux endpoint container for this launch')
    parser.set_defaults(with_endpoint=None)
    parser.add_argument('--endpoint-hostname', type=hostname,
                        help='Managed Linux endpoint hostname (default: kscl-endpoint)')


def resolve_enabled(args, saved_values=None):
    if args.with_endpoint is not None:
        return args.with_endpoint
    return bool(saved_values and saved_values.get('KSCL_ENDPOINT_ENABLED') == 'yes')


def validate(args, saved_values=None):
    saved_values = saved_values or {}
    enabled = resolve_enabled(args, saved_values)
    if args.with_endpoint is False and args.endpoint_hostname is not None:
        raise ValueError('--without-endpoint conflicts with --endpoint-hostname')
    if not enabled and args.endpoint_hostname is not None:
        raise ValueError('--endpoint-hostname requires --with-endpoint or an enabled endpoint')
    if args.endpoint_hostname is not None:
        hostname(args.endpoint_hostname)
    saved_enabled = saved_values.get('KSCL_ENDPOINT_ENABLED') == 'yes'
    saved_hostname = saved_values.get('KSCL_ENDPOINT_HOSTNAME')
    if (saved_enabled or saved_hostname) and args.endpoint_hostname is not None:
        expected_hostname = saved_hostname or DEFAULT_HOSTNAME
        if args.endpoint_hostname != expected_hostname:
            raise ValueError(
                '--endpoint-hostname differs from the saved deployment; '
                'use a separate checkout with empty volumes'
            )


def save_settings(config, updates):
    text = config.read_text()
    if all(re.search(rf'^{re.escape(key)}={re.escape(value)}\s*$', text, re.M) for key, value in updates.items()):
        return
    for key, value in updates.items():
        text = re.sub(rf'^{re.escape(key)}=.*\n?', '', text, flags=re.M)
        text = text.rstrip('\n') + f'\n{key}={value}\n'
    fd, name = tempfile.mkstemp(prefix='.stack.env-', dir=config.parent)
    os.close(fd)
    temporary = pathlib.Path(name)
    try:
        private_write(temporary, text)
        os.replace(temporary, config)
    finally:
        temporary.unlink(missing_ok=True)


def start(args, command, environment, config, saved_values=None):
    saved_values = saved_values or {}
    endpoint_hostname = hostname(
        args.endpoint_hostname or saved_values.get('KSCL_ENDPOINT_HOSTNAME') or DEFAULT_HOSTNAME
    )
    overlay = command + ['--profile', 'endpoint']
    env = dict(environment, KSCL_ENDPOINT_HOSTNAME=endpoint_hostname)
    already_enabled = saved_values.get('KSCL_ENDPOINT_ENABLED') == 'yes'
    up = ['up', '-d', '--no-deps', '--wait', '--wait-timeout', '1800']
    if not already_enabled or args.build:
        up.append('--build')
    else:
        up.append('--no-recreate')
    up.append('endpoint')
    subprocess.run(overlay + up, env=env, check=True)
    save_settings(config, {
        'KSCL_ENDPOINT_ENABLED': 'yes',
        'KSCL_ENDPOINT_HOSTNAME': endpoint_hostname,
    })
    print(f'Endpoint is healthy: {endpoint_hostname}')
    print('Agent check: scripts/stack exec -T endpoint /opt/kaspersky/klnagent64/sbin/klnagchk')
    print('KESL status: scripts/stack exec -T endpoint /opt/kaspersky/kesl/bin/kesl-control --app-info')

#!/usr/bin/env python3
"""Prepare private runtime files without replacing a previous deployment."""
import argparse
import os
import pathlib
import re
import secrets
import sys
import uuid

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / 'container'))
from runtime import hostname, private_write

PASSWORDS = ('postgres_password', 'ksc_db_password', 'iam_db_password',
             'admin_password', 'mfa_admin_password')
DEFAULTS = {'KSCL_SERVER_ADDRESS': 'ksc.localhost',
            'KSCL_CONSOLE_ADDRESS': 'console.localhost',
            'KSCL_CONSOLE_PORT': '8080', 'KSCL_PROJECT_NAME': 'kscl17'}
OPTIONS = {'server': 'KSCL_SERVER_ADDRESS', 'console': 'KSCL_CONSOLE_ADDRESS',
           'port': 'KSCL_CONSOLE_PORT', 'project': 'KSCL_PROJECT_NAME'}


def port(value):
    if not str(value).isdigit() or not 1 <= int(value) <= 65535:
        raise ValueError('console port must be between 1 and 65535')
    return str(int(value))


def project(value):
    if not re.fullmatch(r'[a-z0-9][a-z0-9_-]*', value):
        raise ValueError('project must start with a lowercase letter or digit and use a-z, 0-9, _ or -')
    return value


def add_options(parser):
    parser.add_argument('--server', type=hostname, help='Server DNS name (default: ksc.localhost)')
    parser.add_argument('--console', type=hostname, help='Console DNS name (default: console.localhost)')
    parser.add_argument('--port', type=port, help='Console HTTPS port (default: 8080)')
    parser.add_argument('--project', type=project, help='Compose project name (default: kscl17)')
    parser.add_argument('--directory', type=pathlib.Path, default=pathlib.Path('.'),
                        help='Deployment checkout directory (default: current directory)')
    parser.add_argument('--accept-eula', action='store_true', help='Accept the Kaspersky EULA')
    parser.add_argument('--accept-privacy', action='store_true', help='Accept the Kaspersky Privacy Policy')


def settings(args):
    values = {key: getattr(args, option) or os.environ.get(key, DEFAULTS[key])
              for option, key in OPTIONS.items()}
    for key in ('KSCL_SERVER_ADDRESS', 'KSCL_CONSOLE_ADDRESS'):
        hostname(values[key])
    values['KSCL_CONSOLE_PORT'] = port(values['KSCL_CONSOLE_PORT'])
    values['KSCL_PROJECT_NAME'] = project(values['KSCL_PROJECT_NAME'])
    for option, key in (('accept_eula', 'KSCL_ACCEPT_EULA'), ('accept_privacy', 'KSCL_ACCEPT_PRIVACY')):
        value = 'yes' if getattr(args, option) else os.environ.get(key, 'no')
        if value not in ('yes', 'no'):
            raise ValueError(f'{key} must be yes or no')
        values[key] = value
    return values


def create(root, values):
    if (root / 'stack.env').exists() or (root / 'secrets').exists():
        raise ValueError('stack.env or secrets already exists; refusing to replace deployment credentials')
    root.mkdir(parents=True, exist_ok=True)
    (root / 'secrets').mkdir(mode=0o700)
    for name in PASSWORDS:
        private_write(root / 'secrets' / name, 'Aa1_' + secrets.token_hex(24) + '\n')
    values = {**values, 'KSCL_DEPLOYMENT_ID': str(uuid.uuid4())}
    private_write(root / 'stack.env', ''.join(f'{key}={value}\n' for key, value in values.items()))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    add_options(parser)
    args = parser.parse_args()
    try:
        create(args.directory, settings(args))
    except (ValueError, OSError) as error:
        parser.error(str(error))
    print('Created stack.env and secrets/. Review settings and operator agreement before starting.')


if __name__ == '__main__':
    main()

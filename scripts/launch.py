#!/usr/bin/env python3
"""Prepare and start a local community lab with optional configuration overrides."""
import argparse
import json
import os
import pathlib
import re
import subprocess
import sys
import tempfile

import adapter
import endpoint

from configure import OPTIONS, PASSWORDS, add_options, create, private_write, settings

TERMS = (('accept_eula', 'KSCL_ACCEPT_EULA', 'Kaspersky EULA'),
         ('accept_privacy', 'KSCL_ACCEPT_PRIVACY', 'Kaspersky Privacy Policy'))


def accept_terms(args, values):
    accepted = {}
    for option, key, label in TERMS:
        if getattr(args, option) or values.get(key) == 'yes':
            accepted[key] = 'yes'
            continue
        if not sys.stdin.isatty():
            raise ValueError('Explicit vendor agreement is required; read the terms and pass '
                             '--accept-eula and --accept-privacy for unattended launch')
        print('Vendor terms: https://www.kaspersky.com/small-to-medium-business-security/downloads/endpoint')
        if input(f'Have you read and accepted the {label}? [y/N] ').strip().lower() not in ('y', 'yes'):
            raise ValueError('Vendor terms were not accepted; no installation was started')
        accepted[key] = 'yes'
    return accepted


def save_agreement(config, accepted):
    text = config.read_text()
    if all(re.search(rf'''^{key}=(?:yes|'yes'|"yes")\s*$''', text, re.M) for key in accepted):
        return
    for key, value in accepted.items():
        text = re.sub(rf'^{key}=.*\n?', '', text, flags=re.M)
        text = text.rstrip('\n') + f'\n{key}={value}\n'
    fd, name = tempfile.mkstemp(prefix='.stack.env-', dir=config.parent)
    os.close(fd)
    temporary = pathlib.Path(name)
    try:
        private_write(temporary, text)
        os.replace(temporary, config)
    finally:
        temporary.unlink(missing_ok=True)


def check_ports(args, values):
    if args.with_adapter and not args.file and str(values['KSCL_CONSOLE_PORT']) == '8443':
        raise ValueError('Port 8443 is reserved for the adapter. Choose another console port '
                         'or use --without-adapter.')


def compose_model(command, environment, args):
    profile = ['--profile', 'adapter'] if args.with_adapter and args.file else []
    model = json.loads(subprocess.check_output(
        command + profile + ['config', '--format', 'json'], env=environment))
    if profile:
        services = model['services']
        for api in services['adapter'].get('ports', []):
            for console in services['console'].get('ports', []):
                if (api.get('published') and api['published'] == console.get('published')
                        and api.get('protocol', 'tcp') == console.get('protocol', 'tcp')
                        and (api.get('host_ip') == console.get('host_ip')
                             or any(port.get('host_ip') in (None, '', '0.0.0.0', '::')
                                    for port in (api, console)))):
                    raise ValueError(f"Console and adapter both publish port {api['published']}")
    return model


def read_env_file(path):
    values = {}
    for line in path.read_text().splitlines():
        line = line.strip()
        if not line or line.startswith('#') or '=' not in line:
            continue
        key, value = line.split('=', 1)
        key = key.strip()
        value = value.strip()
        if len(value) >= 2 and value[0] == value[-1] and value[0] in ("'", '"'):
            value = value[1:-1]
        values[key] = value
    return values


def launch(args):
    root = args.directory.resolve()
    config = root / 'stack.env'
    saved_values = read_env_file(config) if config.is_file() and not config.is_symlink() else {}
    adapter.validate(args)
    endpoint.validate(args, saved_values)
    endpoint_enabled = endpoint.resolve_enabled(args, saved_values)
    present = config.exists() or (root / 'secrets').exists()
    command = ['docker', 'compose', '--project-directory', str(root), '--env-file', str(config)]
    for file in args.file or [root / 'compose.yaml']:
        command.extend(['-f', str(root / file)])
    if args.emulation:
        command.extend(['-f', str(root / 'tests/integration/emulation/compose.yaml')])
    # The launcher owns its saved configuration. Other stack commands retain
    # normal Compose precedence, but ambient defaults cannot retarget launch.
    environment = {key: value for key, value in os.environ.items()
                   if not key.startswith('KSCL_') and key not in ('COMPOSE_PROJECT_NAME', 'COMPOSE_PROFILES')}
    consent = {key: 'yes' for _, key, _ in TERMS if os.environ.get(key) == 'yes'}
    if present:
        if not config.is_file() or any(not (root / 'secrets' / name).is_file() for name in PASSWORDS):
            raise ValueError('Incomplete stack.env or secrets; preserve existing files and restore the matching configuration')
        model = compose_model(command, environment, args)
        values = model['services']['server']['environment']
        for option, key in OPTIONS.items():
            requested = getattr(args, option)
            saved = model['name'] if option == 'project' else values[key]
            if requested is not None and str(requested) != str(saved):
                raise ValueError(f'--{option} differs from the saved deployment; use a separate checkout with empty volumes')
        check_ports(args, values)
        accepted = accept_terms(args, {**values, **consent})
        # Only explicit consent may change here; credentials and identity stay intact.
        save_agreement(config, accepted)
        environment.update(accepted)
    else:
        values = settings(args)
        check_ports(args, values)
        values.update(accept_terms(args, values))
        create(root, values)
        # Persisted values and the first Compose invocation must agree, including
        # explicit CLI settings that override this shell's environment defaults.
        environment.update(values)
        environment.pop('KSCL_DEPLOYMENT_ID', None)
        model = compose_model(command, environment, args)
    start = ['up', '-d', '--wait', '--wait-timeout', '1800']
    if not present or args.build:
        start.append('--build')
    if (args.with_adapter or endpoint_enabled) and present and not args.build:
        start.append('--no-recreate')
    subprocess.run(command + start,
                   env=environment, check=True)
    values = model['services']['server']['environment']
    print(f'Lab is ready: https://{values["KSCL_CONSOLE_ADDRESS"]}:{values["KSCL_CONSOLE_PORT"]}')
    print(f'Compose project: {model["name"]}')
    print(f'IAM: https://{values["KSCL_SERVER_ADDRESS"]}:4444')
    print(f'kscadmin password file: {root / "secrets/admin_password"}')
    print(f'kscmfaadmin password file: {root / "secrets/mfa_admin_password"}')
    if args.with_adapter:
        adapter.start(args, command, environment, model)
    if endpoint_enabled:
        endpoint.start(args, command, environment, config, saved_values)
    print('Initial certificates are self-signed. See README.md for trust, 2FA and validation limits.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    add_options(parser)
    adapter.add_options(parser)
    endpoint.add_options(parser)
    parser.add_argument('-f', '--file', action='append', type=pathlib.Path,
                        help='Compose file; repeat in order (default: compose.yaml)')
    parser.add_argument('--build', action='store_true',
                        help='Build product images explicitly; automatic for a fresh launch')
    parser.add_argument('--emulation', action='store_true',
                        help='Apply the optional amd64 emulation test override')
    args = parser.parse_args()
    try:
        launch(args)
    except subprocess.CalledProcessError as error:
        return error.returncode
    except (ValueError, OSError, KeyError) as error:
        parser.error(str(error))
    return 0


if __name__ == '__main__':
    sys.exit(main())

"""Optional adapter setup using its own offline initializer and an explicit trust source."""
import os
import pathlib
import shutil
import subprocess
import tempfile


def add_options(parser):
    parser.add_argument('--with-adapter', action='store_true', help='Start the optional local REST adapter')
    parser.add_argument('--adapter-image', help='Explicit local image tag or published digest (never pulled)')
    parser.add_argument('--adapter-account', help='Dedicated KSC reader account for first initialization')
    parser.add_argument('--adapter-password-file', type=pathlib.Path)
    parser.add_argument('--adapter-ca-file', type=pathlib.Path, help='Operator-verified public KSC CA certificate')


def validate(args):
    if not args.with_adapter:
        return
    if not args.adapter_image:
        raise ValueError('--with-adapter requires --adapter-image; no released image is assumed')
    target = args.directory.resolve() / 'secrets/adapter'
    if target.is_symlink():
        raise ValueError('secrets/adapter must be a directory, not a symlink')
    if not target.exists():
        if not all((args.adapter_account, args.adapter_password_file, args.adapter_ca_file)):
            raise ValueError('First adapter initialization requires --adapter-account, --adapter-password-file and --adapter-ca-file')
        if not args.adapter_password_file.is_file():
            raise ValueError('--adapter-password-file must reference an existing regular file')
        if not args.adapter_ca_file.is_file():
            raise ValueError('--adapter-ca-file must reference an existing regular file')
    elif any((args.adapter_account, args.adapter_password_file, args.adapter_ca_file)):
        raise ValueError('Existing adapter identity is preserved; rotate its files explicitly instead of supplying initialization inputs')


def _copy_private(source, destination):
    fd = os.open(destination, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, 'wb') as out, open(source, 'rb') as inp:
        shutil.copyfileobj(inp, out)


def start(args, command, environment, model):
    root = args.directory.resolve()
    target = root / 'secrets/adapter'
    identity = f'{os.getuid()}:{os.getgid()}'
    if not target.exists():
        # Only the disposable staging directory is writable by the offline init.
        with tempfile.TemporaryDirectory(prefix='.adapter-', dir=root / 'secrets') as temporary:
            work = pathlib.Path(temporary)
            for source, name in ((args.adapter_password_file, 'password'), (args.adapter_ca_file, 'ca.pem')):
                _copy_private(source, work / name)
            subprocess.run(['docker', 'run', '--rm', '--pull=never', '--network=none', '--read-only',
                            '--cap-drop=ALL', '--security-opt=no-new-privileges', '--user', identity,
                            '--mount', f'type=bind,src={work},dst=/work', args.adapter_image,
                            'init', '--dir', '/work/adapter', '--listen', '0.0.0.0:8443',
                            '--endpoint', f'https://{model["services"]["server"]["environment"]["KSCL_SERVER_ADDRESS"]}:13299',
                            '--account', args.adapter_account, '--password-file', '/work/password',
                            '--ca-file', '/work/ca.pem'], check=True, env=environment)
            os.rename(work / 'adapter', target)
    # Running as the host identity preserves strict secret ownership on bind mounts.
    # The adapter itself validates all files before its listener becomes healthy.
    environment = dict(environment, KSCL_ADAPTER_IMAGE=args.adapter_image, KSCL_ADAPTER_USER=identity)
    overlay = command + ['-f', str(root / 'docs/compose.adapter.example.yaml'), '--profile', 'adapter']
    subprocess.run(overlay + ['up', '-d', '--no-deps', '--pull', 'never', '--wait',
                              '--wait-timeout', '60', 'adapter'], check=True, env=environment)
    print('Adapter is ready: https://127.0.0.1:8443')
    print(f'Adapter certificate: {target / "tls.crt"}')
    print(f'Adapter bearer token file: {target / "operator.token"}')

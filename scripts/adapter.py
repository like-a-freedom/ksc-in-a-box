"""Initialize the bundled REST adapter after the lab server is healthy."""
import os
import pathlib
import shutil
import subprocess
import tempfile


def add_options(parser):
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--with-adapter', action='store_true', help='Start the REST adapter (default)')
    mode.add_argument('--without-adapter', dest='with_adapter', action='store_false',
                      help='Skip REST adapter setup for this launch')
    parser.set_defaults(with_adapter=True)
    parser.add_argument('--adapter-image', help='Explicit local image tag or published digest (never pulled)')
    parser.add_argument('--adapter-account', help='Dedicated KSC reader account for first initialization')
    parser.add_argument('--adapter-password-file', type=pathlib.Path)
    parser.add_argument('--adapter-ca-file', type=pathlib.Path, help='Operator-verified public KSC CA certificate')


def validate(args):
    custom = any((args.adapter_account, args.adapter_password_file, args.adapter_ca_file))
    if not args.with_adapter:
        if custom or args.adapter_image:
            raise ValueError('--without-adapter conflicts with adapter options')
        return
    selection = args.directory.resolve() / 'secrets/adapter.image'
    if selection.is_symlink():
        raise ValueError('Invalid adapter image file')
    if args.adapter_image is None and selection.exists():
        args.adapter_image = selection.read_text().strip()
    image = args.adapter_image
    if image is not None and (not image or image.startswith('-') or any(c.isspace() for c in image)):
        raise ValueError('Invalid adapter image')
    target = args.directory.resolve() / 'secrets/adapter'
    if target.is_symlink():
        raise ValueError('secrets/adapter must be a directory, not a symlink')
    if target.exists() and not target.is_dir():
        raise ValueError('Expected a directory at secrets/adapter')
    if not target.exists():
        if not custom and not args.adapter_image:
            return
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
    overlay = command + ['--profile', 'adapter']
    image = args.adapter_image
    if not image:
        image = model['name'] + '-adapter:local'
        subprocess.run(overlay + ['build', 'adapter'], check=True,
                       env=dict(environment, KSCL_ADAPTER_IMAGE=image))
    if not target.exists():
        # Only the disposable staging directory is writable by the offline init.
        with tempfile.TemporaryDirectory(prefix='.adapter-', dir=root / 'secrets') as temporary:
            work = pathlib.Path(temporary)
            if args.adapter_account:
                account = args.adapter_account
                _copy_private(args.adapter_password_file, work / 'password')
                _copy_private(args.adapter_ca_file, work / 'ca.pem')
            else:
                print('Adapter setup uses the lab administrator. If its password or MFA policy '
                      'has changed, see docs/adapter-sidecar.md for reader setup.')
                account = 'kscadmin'
                _copy_private(root / 'secrets/admin_password', work / 'password')
                # Trust this project's own server container, never a network download.
                with (work / 'ca.pem').open('xb') as cert:
                    subprocess.run(command + ['exec', '-T', 'server', 'cat',
                                   '/var/opt/kaspersky/klnagent_srv/1093/cert/klserver.cer'],
                                   stdout=cert, env=environment, check=True)
                (work / 'ca.pem').chmod(0o600)
            subprocess.run(['docker', 'run', '--rm', '--pull=never', '--network=none', '--read-only',
                            '--cap-drop=ALL', '--security-opt=no-new-privileges', '--user', identity,
                            '--mount', f'type=bind,src={work},dst=/work', image,
                            'init', '--dir', '/work/adapter', '--listen', '0.0.0.0:8443',
                            '--endpoint', f'https://{model["services"]["server"]["environment"]["KSCL_SERVER_ADDRESS"]}:13299',
                            '--account', account, '--password-file', '/work/password',
                            '--ca-file', '/work/ca.pem'], check=True, env=environment)
            os.rename(work / 'adapter', target)
    # Running as the host identity preserves strict secret ownership on bind mounts.
    # The adapter itself validates all files before its listener becomes healthy.
    environment = dict(environment, KSCL_ADAPTER_IMAGE=image, KSCL_ADAPTER_USER=identity)
    subprocess.run(overlay + ['up', '-d', '--no-deps', '--no-build', '--pull', 'never', '--wait',
                              '--wait-timeout', '60', 'adapter'], check=True, env=environment)
    # Persist only a successful explicit selection, outside the container mount.
    if args.adapter_image:
        selection = target.parent / 'adapter.image'
        if not selection.exists() or selection.read_text().strip() != image:
            with tempfile.TemporaryDirectory(dir=target.parent) as directory:
                pending = pathlib.Path(directory) / 'image'
                pending.write_text(image + '\n')
                os.replace(pending, selection)
    print('Adapter is healthy on container port 8443 (default URL https://127.0.0.1:8443)')
    print(f'Adapter certificate: {target / "tls.crt"}')
    print(f'Adapter bearer token file: {target / "operator.token"}')

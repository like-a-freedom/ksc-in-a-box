#!/usr/bin/env python3
"""Password-protected klbackup with shared PostgreSQL staging. Run from repo root.
Backup output is private (0700), but DB dumps must still be stored on encrypted
storage: klbackup's password protects sensitive server data, not the whole folder.
"""
import argparse
import json
import os
import pathlib
import secrets
import subprocess
import uuid

ROOT = pathlib.Path(__file__).resolve().parents[1]
STACK = str(ROOT / 'scripts/stack')


def run(*args, **kwargs):
    return subprocess.run(args, check=True, **kwargs)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['backup', 'restore'])
    parser.add_argument('directory', type=pathlib.Path)
    parser.add_argument('--password-file', type=pathlib.Path, required=True)
    parser.add_argument('--replace-target', action='store_true',
                        help='Restore replaces target server databases and identity; use a separate fresh project')
    parser.add_argument('--project', help='Compose project override, e.g. a fresh restore environment')
    args = parser.parse_args()
    stack = [STACK] + (['-p', args.project] if args.project else [])
    os.umask(0o077)
    if args.action == 'restore' and not args.replace_target:
        parser.error('Restore replaces target data; specify --replace-target on a fresh isolated installation')
    path = args.directory.resolve()
    password_path = args.password_file.resolve()
    if args.action == 'backup':
        if path.exists():
            parser.error('Backup destination must not exist')
        if not password_path.exists():
            password_path.parent.mkdir(parents=True, exist_ok=True)
            fd = os.open(password_path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
            with os.fdopen(fd, 'w') as stream:
                stream.write('Aa1_' + secrets.token_hex(24) + '\n')
        path.mkdir(parents=True, mode=0o700)
    elif not path.is_dir():
        parser.error('Restore directory does not exist')
    password = password_path.read_text().strip()
    if not password:
        parser.error('Empty backup passwords are prohibited')
    gid = subprocess.check_output(stack + ['exec', '-T', 'db', 'id', '-g', 'postgres'], text=True).strip()
    if not gid.isdigit():
        raise RuntimeError('Invalid PostgreSQL group ID')
    staging = '/backup/' + str(uuid.uuid4())
    server = subprocess.check_output(stack + ['ps', '-q', 'server'], text=True).strip()
    if not server:
        raise RuntimeError('Server container is not running')
    if args.action == 'restore':
        console = subprocess.check_output(stack + ['ps', '-q', 'console'], text=True).strip()
        if console:
            raise RuntimeError('Restore with Web Console stopped; install it on fresh volumes after certificate replacement')
        if subprocess.check_output(stack + ['--profile', 'adapter', 'ps', '-q', 'adapter'], text=True).strip():
            raise RuntimeError('Stop the target adapter before restoring server identity')
    run(*stack, 'exec', '-T', 'server', 'install', '-d', '-o', '0', '-g', gid, '-m', '2770', staging)
    if args.action == 'restore':
        run('docker', 'cp', str(path) + '/.', server + ':' + staging)
        run(*stack, 'exec', '-T', 'server', 'chown', '-R', '0:' + gid, staging)
        run(*stack, 'exec', '-T', 'server', 'chmod', '-R', 'g+rwX', staging)
    # The vendor CLI requires the password as an argument. Keep it out of the
    # host command line, terminal, Docker config and journals; redact its output.
    code = '''import json,subprocess,sys
p=json.load(sys.stdin)
a=['/opt/kaspersky/ksc64/sbin/klbackup','-path',p['path'],'-linux_path='+p['path'],'-password',p['password']]
if p['restore']: a.append('-restore')
r=subprocess.run(a,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
print(r.stdout.replace(p['password'],'[REDACTED]'))
sys.exit(r.returncode)
'''
    run(*stack, 'exec', '-T', 'server', 'python3', '-c', code,
        input=json.dumps({'path': staging, 'password': password, 'restore': args.action == 'restore'}), text=True)
    if args.action == 'restore':
        run(*stack, 'exec', '-T', 'server', 'systemctl', 'restart', 'kliam_srv.service')
        for source, name in (('1093/cert/klserver.cer', 'klserver.cer'),
                             ('iam/main_certificate.pem', 'main_certificate.pem'),
                             ('iam/initial_token.txt', 'initial_token.txt')):
            run(*stack, 'exec', '-T', 'server', 'install', '-m', '600',
                '/var/opt/kaspersky/klnagent_srv/' + source, '/trust/' + name)
    if args.action == 'restore':
        # Services restart inside the same container; Docker's old healthy status
        # can outlive that restart. Wait for the new KSC instance explicitly.
        run(*stack, 'exec', '-T', 'server', 'timeout', '600s',
            '/opt/kaspersky/ksc64/sbin/klnagchk', '-nagwait', stdout=subprocess.DEVNULL)
    if args.action == 'backup':
        run('docker', 'cp', server + ':' + staging + '/.', str(path))
        for item in path.rglob('*'):
            item.chmod(0o700 if item.is_dir() else 0o600)
    # Keep shared staging on failure for diagnosis; remove only on success.
    run(*stack, 'exec', '-T', 'server', 'rm', '-rf', staging)
    print(f'{args.action} completed: {path}')


if __name__ == '__main__':
    main()

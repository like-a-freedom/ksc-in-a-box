"""Exercise the host launcher with real files and a disposable Docker boundary."""
import json
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]
DOCKER = '''import json, os, pathlib, sys
args = sys.argv[1:]
with open(os.environ['DOCKER_CALLS'], 'a') as f:
    f.write(json.dumps(args) + '\\n')
if os.environ.get('DOCKER_ENV_LOG'):
    with open(os.environ['DOCKER_ENV_LOG'], 'a') as f:
        f.write(json.dumps({
            'args': args,
            'KSCL_ENDPOINT_HOSTNAME': os.environ.get('KSCL_ENDPOINT_HOSTNAME'),
            'COMPOSE_PROFILES': os.environ.get('COMPOSE_PROFILES'),
        }) + '\\n')
if 'up' in args and '--wait' not in args and os.environ.get('EXPECT_BUNDLED'):
    assert not os.environ.get('KSCL_ADAPTER_IMAGE')
if os.environ.get('EXPECT_IMAGE') and ('adapter' in args or 'up' in args and '--wait' not in args):
    assert os.environ.get('KSCL_ADAPTER_IMAGE') == os.environ['EXPECT_IMAGE']
    assert 'build' not in args
if args[0] == 'run':
    mount = args[args.index('--mount') + 1]
    work = pathlib.Path(mount.split('src=')[1].split(',')[0])
    assert (work / 'ca.pem').read_text() == 'public cert'
    if args[args.index('--account') + 1] == 'reader':
        assert (work / 'password').read_text() == 'reader fixture'
    else:
        assert (work / 'password').read_bytes() == (work.parent / 'admin_password').read_bytes()
    (work / 'adapter').mkdir(mode=0o700)
    (work / 'adapter/operator.token').write_text('private-token')
    (work / 'adapter/operator.token').chmod(0o600)
    sys.exit(0)
if args[0] != 'compose':
    sys.exit(9)
if 'config' in args:
    path = pathlib.Path(args[args.index('--env-file') + 1])
    values = dict(line.split('=', 1) for line in path.read_text().splitlines() if '=' in line and not line.startswith('#'))
    values.update({k: v for k, v in os.environ.items() if k.startswith('KSCL_')})
    ports = {'console': [{'published': values['KSCL_CONSOLE_PORT']}],
             'adapter': [{'published': os.environ.get('API_PORT', '8443')}]}
    print(json.dumps({'name': os.environ.get('COMPOSE_PROJECT_NAME', values['KSCL_PROJECT_NAME']), 'services': {**{k: {'ports': v} for k, v in ports.items()}, 'server': {'environment': values}}}))
elif 'exec' in args:
    print('public cert', end='')
elif 'build' in args:
    sys.exit(0)
elif 'up' in args:
    if 'endpoint' in args and os.environ.get('DOCKER_ENDPOINT_UP_EXIT'):
        sys.exit(int(os.environ['DOCKER_ENDPOINT_UP_EXIT']))
    sys.exit(int(os.environ.get('DOCKER_UP_EXIT', '0')))
else:
    sys.exit(8)
'''


class LaunchTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.base = pathlib.Path(self.temp.name)
        self.root = self.base / 'checkout'
        self.root.mkdir()
        for directory in ('scripts', 'container'):
            (self.root / directory).mkdir()
        for name in ('scripts/stack', 'scripts/configure.py', 'scripts/launch.py', 'scripts/adapter.py', 'scripts/endpoint.py', 'container/runtime.py'):
            if (ROOT / name).exists():
                shutil.copy2(ROOT / name, self.root / name)
        binary = self.base / 'bin'
        binary.mkdir()
        docker = binary / 'docker'
        docker.write_text(f'#!{sys.executable}\n' + DOCKER)
        docker.chmod(0o755)
        self.calls = self.base / 'calls.jsonl'
        self.env_log = self.base / 'env.jsonl'
        self.env = {k: v for k, v in os.environ.items() if not k.startswith('KSCL_')}
        self.env.update(PATH=str(binary) + os.pathsep + os.environ['PATH'],
                        DOCKER_CALLS=str(self.calls), DOCKER_ENV_LOG=str(self.env_log),
                        PYTHONDONTWRITEBYTECODE='1')

    def run_launch(self, *args):
        return subprocess.run([str(self.root / 'scripts/stack'), 'launch', *args],
                              cwd=self.base, env=self.env, input='', text=True, capture_output=True)

    def accepted(self, *args):
        return self.run_launch('--accept-eula', '--accept-privacy', *args)

    def values(self):
        return dict(line.split('=', 1) for line in (self.root / 'stack.env').read_text().splitlines())

    def test_fresh_launch_creates_private_defaults_and_waits_for_readiness(self):
        result = self.accepted()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.values()['KSCL_SERVER_ADDRESS'], 'ksc.localhost')
        self.assertEqual(self.values()['KSCL_ACCEPT_PRIVACY'], 'yes')
        self.assertIn('https://console.localhost:8080', result.stdout)
        self.assertIn(str(self.root / 'secrets/admin_password'), result.stdout)
        for password in (self.root / 'secrets').rglob('*'):
            if password.is_dir():
                continue
            self.assertEqual(password.stat().st_mode & 0o777, 0o600)
            self.assertNotIn(password.read_text().strip(), result.stdout + result.stderr)
        calls = list(map(json.loads, self.calls.read_text().splitlines()))
        self.assertIn(['build','adapter'], [c[-2:] for c in calls])
        self.assertEqual(calls[-1][-1], 'adapter')
        self.assertIn('kscadmin', next(c for c in calls if c[0]=='run'))
        up = next(c for c in calls if 'up' in c)
        self.assertEqual(up[up.index('up'):], ['up', '-d', '--wait', '--wait-timeout', '1800', '--build'])

    def test_missing_consent_creates_nothing(self):
        for flags in ((), ('--accept-eula',), ('--accept-privacy',)):
            result = self.run_launch(*flags)
            self.assertNotEqual(result.returncode, 0)
            self.assertFalse((self.root / 'stack.env').exists())
            self.assertFalse((self.root / 'secrets').exists())
            self.assertFalse(self.calls.exists())

    def test_repeat_launch_preserves_configuration_and_passwords(self):
        first = self.accepted()
        self.assertEqual(first.returncode, 0, first.stderr)
        before = {p.relative_to(self.root): p.read_bytes() for p in
                  [self.root / 'stack.env', *(self.root / 'secrets').rglob('*')] if p.is_file()}
        second = self.run_launch()
        self.assertEqual(second.returncode, 0, second.stderr)
        self.assertEqual(before, {p: (self.root / p).read_bytes() for p in before})
        self.assertNotIn('--build', json.loads(self.calls.read_text().splitlines()[-1]))

    def test_partial_configuration_is_not_repaired(self):
        first = self.accepted()
        self.assertEqual(first.returncode, 0, first.stderr)
        password = self.root / 'secrets/admin_password'
        password.unlink()
        before = self.calls.read_text()
        result = self.run_launch()
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse(password.exists())
        self.assertEqual(self.calls.read_text(), before)

    def test_new_overrides_win_over_environment_and_are_persisted(self):
        self.env['KSCL_SERVER_ADDRESS'] = 'wrong.lab.test'
        result = self.accepted('--server', 'ksc.lab.test', '--console', 'console.lab.test',
                               '--port', '18443', '--project', 'other-lab')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.values()['KSCL_SERVER_ADDRESS'], 'ksc.lab.test')
        self.assertIn('https://console.lab.test:18443', result.stdout)

    def test_existing_addresses_cannot_be_changed_by_launch(self):
        first = self.accepted()
        self.assertEqual(first.returncode, 0, first.stderr)
        before = (self.root / 'stack.env').read_bytes()
        result = self.run_launch('--server', 'different.lab.test')
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual((self.root / 'stack.env').read_bytes(), before)
        self.assertNotEqual(json.loads(self.calls.read_text().splitlines()[-1])[-1], '1800')

    def test_failed_compose_start_does_not_report_success_or_replace_secrets(self):
        self.env['DOCKER_UP_EXIT'] = '17'
        result = self.accepted()
        self.assertEqual(result.returncode, 17, result.stderr)
        self.assertNotIn('Lab is ready', result.stdout)
        self.assertTrue((self.root / 'secrets/admin_password').exists())

    def test_saved_settings_win_over_changed_shell_defaults(self):
        first = self.accepted()
        self.assertEqual(first.returncode, 0, first.stderr)
        before = (self.root / 'stack.env').read_bytes()
        self.env.update(KSCL_SERVER_ADDRESS='different.lab.test', KSCL_CONSOLE_PORT='9999',
                        KSCL_PROJECT_NAME='different-project', KSCL_DEPLOYMENT_ID='different-id')
        result = self.run_launch()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn('https://ksc.localhost:4444', result.stdout)
        self.assertIn('https://console.localhost:8080', result.stdout)
        self.assertIn('Compose project: kscl17', result.stdout)
        self.assertEqual((self.root / 'stack.env').read_bytes(), before)

    def test_compose_project_environment_cannot_override_the_chosen_project(self):
        self.env['COMPOSE_PROJECT_NAME'] = 'ambient-project'
        result = self.accepted('--project', 'chosen-lab')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.values()['KSCL_PROJECT_NAME'], 'chosen-lab')
        self.assertIn('Compose project: chosen-lab', result.stdout)

    def test_environment_consent_is_saved_for_later_launches(self):
        result = subprocess.run([sys.executable, str(self.root / 'scripts/configure.py'),
                                 '--directory', str(self.root)], env=self.env,
                                capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.env.update(KSCL_ACCEPT_EULA='yes', KSCL_ACCEPT_PRIVACY='yes')
        result = self.run_launch()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.values()['KSCL_ACCEPT_EULA'], 'yes')
        self.assertEqual(self.values()['KSCL_ACCEPT_PRIVACY'], 'yes')

    def test_interactive_consent_and_refusal(self):
        import pty
        for reply, succeeds in ((b'no\n', False), (b'yes\nyes\n', True)):
            with self.subTest(succeeds=succeeds):
                master, slave = pty.openpty()
                try:
                    process = subprocess.Popen([str(self.root / 'scripts/stack'), 'launch'],
                                               cwd=self.base, env=self.env, stdin=slave,
                                               stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
                    os.close(slave)
                    slave = None
                    os.write(master, reply)
                    stdout, stderr = process.communicate(timeout=10)
                finally:
                    os.close(master)
                    if slave is not None:
                        os.close(slave)
                self.assertEqual(process.returncode == 0, succeeds, stderr)
                self.assertEqual((self.root / 'stack.env').exists(), succeeds)
                self.assertEqual((self.root / 'secrets').exists(), succeeds)
                self.assertIn('[y/N]', stdout)

    def test_failed_consent_write_retains_original_configuration(self):
        from unittest import mock
        sys.path.insert(0, str(ROOT / 'scripts'))
        import launch
        config = self.root / 'stack.env'
        original = 'KSCL_DEPLOYMENT_ID=keep-this-id\nKSCL_ACCEPT_EULA=no\n'
        config.write_text(original)
        def failed_write(path, text):
            pathlib.Path(path).write_text('partial write')
            raise OSError('simulated disk failure')
        with mock.patch.object(launch, 'private_write', side_effect=failed_write):
            with self.assertRaises(OSError):
                launch.save_agreement(config, {'KSCL_ACCEPT_EULA': 'yes'})
        self.assertEqual(config.read_text(), original)
        self.assertEqual(list(self.root.glob('.stack.env-*')), [])

    def test_adapter_missing_inputs_fail_before_touching_the_lab(self):
        result = self.accepted('--without-adapter', '--adapter-image','invalid')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('--without-adapter', result.stderr)
        self.assertFalse(self.calls.exists())
        result = self.accepted('--with-adapter', '--adapter-image', 'local:test')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('--adapter-account', result.stderr)
        self.assertFalse(self.calls.exists())

    def test_custom_image_survives_repeat_and_recreation(self):
        self.assertEqual(self.accepted().returncode, 0)
        self.env['EXPECT_IMAGE'] = 'localhost:5000/adapter:test'
        for flags in [('--adapter-image', self.env['EXPECT_IMAGE']), ()]:
            result = self.run_launch(*flags)
            self.assertEqual(result.returncode, 0, result.stderr)
        result = subprocess.run([str(self.root / 'scripts/stack'), 'up', '-d'],
                                env=self.env, capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_lifecycle_ignores_ambient_adapter_image(self):
        self.assertEqual(self.accepted().returncode, 0)
        self.env.update(KSCL_ADAPTER_IMAGE='other:local', EXPECT_BUNDLED='yes')
        result = subprocess.run([str(self.root / 'scripts/stack'), 'up', '-d'],
                                env=self.env, capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_overlay_port_collision_fails_before_start(self):
        files = ('-f', 'compose.yaml', '-f', 'api-port.yaml')
        self.env['API_PORT'] = '18443'
        result = self.accepted('--port', '18443', *files)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('18443', result.stderr)
        self.assertFalse(any('up' in json.loads(line) for line in self.calls.read_text().splitlines()))
        self.env['API_PORT'] = '28443'
        result = self.accepted('--port', '18443', *files)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_conflicting_console_port_is_rejected_before_setup(self):
        result = self.accepted('--port', '8443')
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse(self.calls.exists())
        self.assertFalse((self.root / 'stack.env').exists())

    def test_existing_lab_can_add_reader_without_using_original_admin_password(self):
        self.assertEqual(self.accepted('--without-adapter').returncode, 0)
        password = self.base / 'reader'
        password.write_text('reader fixture')
        ca = self.base / 'cert'
        ca.write_text('public cert')
        result = self.run_launch('--adapter-account', 'reader', '--adapter-password-file',
                                 str(password), '--adapter-ca-file', str(ca))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn('reader fixture', result.stdout + result.stderr + self.calls.read_text())
        self.assertNotIn('kscadmin', self.calls.read_text())
        self.assertEqual(self.run_launch().returncode, 0)
        self.assertEqual(sum(json.loads(line)[0] == 'run'
                             for line in self.calls.read_text().splitlines()), 1)

    def test_core_only_launch(self):
        result = self.accepted('--without-adapter')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn('adapter',self.calls.read_text())
        self.assertFalse((self.root / 'secrets/adapter').exists())

    def test_help_has_no_setup_side_effects(self):
        result = self.run_launch('--help')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn('--accept-eula', result.stdout)
        self.assertIn('--with-endpoint', result.stdout)
        self.assertIn('--without-endpoint', result.stdout)
        self.assertIn('--endpoint-hostname', result.stdout)
        self.assertFalse((self.root / 'stack.env').exists())
        self.assertFalse(self.calls.exists())

    def test_endpoint_disabled_by_default(self):
        result = self.accepted('--without-adapter')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn('endpoint', self.calls.read_text())
        self.assertNotIn('KSCL_ENDPOINT_ENABLED', self.values())

    def test_endpoint_validation_rejects_conflicting_flags_before_side_effects(self):
        for flags in (
            ('--without-endpoint', '--endpoint-hostname', 'ep1'),
            ('--endpoint-hostname', 'ep1'),
        ):
            with self.subTest(flags=flags):
                result = self.accepted('--without-adapter', *flags)
                self.assertNotEqual(result.returncode, 0)
                self.assertFalse((self.root / 'stack.env').exists())
                self.assertFalse(self.calls.exists())

    def test_endpoint_launch_persists_settings_and_repeat_uses_no_recreate(self):
        first = self.accepted('--without-adapter', '--with-endpoint', '--endpoint-hostname', 'lab-ep')
        self.assertEqual(first.returncode, 0, first.stderr)
        self.assertEqual(self.values()['KSCL_ENDPOINT_ENABLED'], 'yes')
        self.assertEqual(self.values()['KSCL_ENDPOINT_HOSTNAME'], 'lab-ep')
        self.assertEqual((self.root / 'stack.env').stat().st_mode & 0o777, 0o600)
        self.assertIn('Endpoint is healthy: lab-ep', first.stdout)
        entries = list(map(json.loads, self.env_log.read_text().splitlines()))
        ep_up = next(e for e in entries if e['args'][-1] == 'endpoint')
        self.assertEqual(ep_up['KSCL_ENDPOINT_HOSTNAME'], 'lab-ep')
        self.assertIn('--build', ep_up['args'])
        self.assertIn('--profile', ep_up['args'])

        before = (self.root / 'stack.env').read_bytes()
        self.env_log.unlink()
        second = self.run_launch('--without-adapter')
        self.assertEqual(second.returncode, 0, second.stderr)
        self.assertEqual((self.root / 'stack.env').read_bytes(), before)
        entries = list(map(json.loads, self.env_log.read_text().splitlines()))
        core_up = next(e for e in entries if 'up' in e['args'] and e['args'][-1] != 'endpoint')
        self.assertIn('--no-recreate', core_up['args'])
        ep_up = next(e for e in entries if e['args'][-1] == 'endpoint')
        self.assertEqual(ep_up['KSCL_ENDPOINT_HOSTNAME'], 'lab-ep')
        self.assertIn('--no-recreate', ep_up['args'])
        self.assertNotIn('--build', ep_up['args'])

    def test_endpoint_failed_start_does_not_persist_enabled(self):
        self.env['DOCKER_ENDPOINT_UP_EXIT'] = '23'
        result = self.accepted('--without-adapter', '--with-endpoint', '--endpoint-hostname', 'lab-ep')
        self.assertEqual(result.returncode, 23, result.stderr)
        self.assertNotIn('KSCL_ENDPOINT_ENABLED', self.values())
        self.assertNotIn('Endpoint is healthy', result.stdout)

    def test_endpoint_hostname_mismatch_is_rejected_before_docker_calls(self):
        first = self.accepted('--without-adapter', '--with-endpoint', '--endpoint-hostname', 'lab-ep')
        self.assertEqual(first.returncode, 0, first.stderr)
        before_env = (self.root / 'stack.env').read_bytes()
        before_calls = self.calls.read_text()
        result = self.run_launch('--without-adapter', '--endpoint-hostname', 'other-ep')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('--endpoint-hostname', result.stderr)
        self.assertEqual((self.root / 'stack.env').read_bytes(), before_env)
        self.assertEqual(self.calls.read_text(), before_calls)

    def test_endpoint_without_flag_skips_endpoint_and_keeps_saved_settings(self):
        first = self.accepted('--without-adapter', '--with-endpoint', '--endpoint-hostname', 'lab-ep')
        self.assertEqual(first.returncode, 0, first.stderr)
        self.env_log.unlink()
        second = self.run_launch('--without-adapter', '--without-endpoint')
        self.assertEqual(second.returncode, 0, second.stderr)
        self.assertEqual(self.values()['KSCL_ENDPOINT_ENABLED'], 'yes')
        entries = list(map(json.loads, self.env_log.read_text().splitlines()))
        self.assertFalse(any(e['args'][-1] == 'endpoint' for e in entries))

    def test_stack_auto_enables_endpoint_profile_when_saved(self):
        self.assertEqual(self.accepted('--without-adapter').returncode, 0)
        self.env_log.unlink()
        res = subprocess.run([str(self.root / 'scripts/stack'), 'up', '-d'],
                             env=self.env, capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, res.stderr)
        entry = json.loads(self.env_log.read_text().splitlines()[-1])
        self.assertIsNone(entry['COMPOSE_PROFILES'])

        self.assertEqual(self.run_launch('--without-adapter', '--with-endpoint').returncode, 0)
        self.env_log.unlink()
        res = subprocess.run([str(self.root / 'scripts/stack'), 'up', '-d'],
                             env=self.env, capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, res.stderr)
        entry = json.loads(self.env_log.read_text().splitlines()[-1])
        self.assertIn('endpoint', (entry['COMPOSE_PROFILES'] or '').split(','))

    def test_endpoint_can_be_added_to_existing_lab(self):
        self.assertEqual(self.accepted('--without-adapter').returncode, 0)
        self.env_log.unlink()
        result = self.run_launch('--without-adapter', '--with-endpoint', '--endpoint-hostname', 'added-ep')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.values()['KSCL_ENDPOINT_ENABLED'], 'yes')
        self.assertEqual(self.values()['KSCL_ENDPOINT_HOSTNAME'], 'added-ep')
        entries = list(map(json.loads, self.env_log.read_text().splitlines()))
        core_up = next(e for e in entries if 'up' in e['args'] and e['args'][-1] != 'endpoint')
        self.assertIn('--no-recreate', core_up['args'])
        ep_up = next(e for e in entries if e['args'][-1] == 'endpoint')
        self.assertIn('--build', ep_up['args'])
        self.assertEqual(ep_up['KSCL_ENDPOINT_HOSTNAME'], 'added-ep')

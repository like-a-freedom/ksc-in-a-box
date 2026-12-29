import importlib.util
import pathlib
import tempfile
import sys
import json
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]

class RuntimeTests(unittest.TestCase):
    def setUp(self):
        path = ROOT / 'container/runtime.py'
        self.assertTrue(path.exists(), 'runtime validation is missing')
        spec = importlib.util.spec_from_file_location('runtime', path)
        self.runtime = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.runtime)

    def test_generated_units_survive_loss_of_container_layer(self):
        with tempfile.TemporaryDirectory() as tmp:
            source = pathlib.Path(tmp, 'usr'); source.mkdir()
            target = pathlib.Path(tmp, 'etc'); target.mkdir()
            names = ('kladminserver_srv', 'kliam_srv', 'klnagent_srv', 'klwebsrv_srv', 'klactprx_srv', 'klcssnmp_srv')
            for name in names:
                (source / (name + '.service')).write_text('[Service]\nExecStart=/vendor/program\n')
            self.runtime.persist_units(source, target)
            for path in source.iterdir(): path.unlink()
            for name in names:
                self.assertIn('ExecStart=/vendor/program', (target / (name + '.service')).read_text())
                self.assertEqual((target / (name + '.service')).stat().st_mode & 0o777, 0o644)

    def test_replaced_database_with_same_deployment_is_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = pathlib.Path(tmp, 'database-kscdb')
            self.runtime.bind_database(path, 'deployment-123:cluster-1', 'deployment-123', False)
            self.runtime.bind_database(path, 'deployment-123:cluster-1', 'deployment-123', True)
            with self.assertRaises(ValueError):
                self.runtime.bind_database(path, 'deployment-123:cluster-2', 'deployment-123', True)
            path.unlink()
            with self.assertRaises(ValueError):
                self.runtime.bind_database(path, 'deployment-123:cluster-1', 'deployment-123', True)

    def test_admin_policy_is_validated_before_installation(self):
        for value in ('a'*32, 'abcdef0123456789abcdef0123456789', 'Ab1_kscadmin123456789'):
            with self.subTest(value=value), self.assertRaises(ValueError):
                self.runtime.admin_password(value)
        self.assertEqual(self.runtime.admin_password('Aa1_' + 'f'*32), 'Aa1_' + 'f'*32)

    def test_volume_pairing_rejects_missing_or_mixed_volume(self):
        with tempfile.TemporaryDirectory() as tmp:
            paths = [pathlib.Path(tmp, name, '.kscl-pair') for name in ('state', 'etc', 'data', 'dpkg')]
            self.runtime.check_volume_pairing(paths, False)
            self.runtime.pair_volumes(paths)
            self.runtime.check_volume_pairing(paths, True)
            with self.assertRaises(ValueError):
                self.runtime.check_volume_pairing(paths, False)
            original = paths[2].read_text()
            paths[2].write_text('another-installation')
            with self.assertRaises(ValueError):
                self.runtime.check_volume_pairing(paths, True)
            paths[2].write_text(original)
            paths[2].unlink()
            with self.assertRaises(ValueError):
                self.runtime.check_volume_pairing(paths, True)

    def test_password_cannot_inject_another_answer_or_shell_command(self):
        for value in ('abc\nEULA_ACCEPTED=1', "$(touch /tmp/injected)", 'short'):
            with self.subTest(value=value), self.assertRaises(ValueError):
                self.runtime.password(value)
        self.assertEqual(self.runtime.password('Abcd_1234567890-xyz'), 'Abcd_1234567890-xyz')

    def test_server_and_iam_use_same_stable_address(self):
        answer = self.runtime.server_answers('ksc.example.test', 'A'*24, 'B'*24)
        values = dict(line.split('=', 1) for line in answer.splitlines())
        self.assertEqual(values['KLSRV_UNATT_SERVERADDRESS'], 'ksc.example.test')
        self.assertEqual(values['KLSRV_UNATT_IAM_ADDRESS'], 'ksc.example.test')
        self.assertNotEqual(values['KLSRV_UNATT_DB_NAME'], values['KLSRV_UNATT_DB_IAM_NAME'])

    def test_console_trust_is_json_object(self):
        data = self.runtime.console_answers('console.example.test', 'ksc.example.test')
        self.assertEqual(data['trusted']['KSC']['iamOAuthPort'], 4444)
        self.assertEqual(data['trusted']['KSC']['kscPort'], 13299)
        self.assertIs(data['acceptEula'], True)

    def test_console_port_matches_its_advertised_oauth_callback(self):
        data = self.runtime.console_answers('console.example.test', 'ksc.example.test', 18080)
        self.assertEqual(data['port'], 18080)
        for port in (0, 65536):
            with self.assertRaises(ValueError):
                self.runtime.console_answers('console.example.test', 'ksc.example.test', port)

    def test_interrupted_setup_and_changed_manifest_fail_closed(self):
        expected = {'deployment_id': 'deployment-A', 'version': '17',
                    'server_address': 'ksc.example.test', 'console_address': 'console.example.test',
                    'image_fingerprint': 'packages-A'}
        with tempfile.TemporaryDirectory() as tmp:
            state = pathlib.Path(tmp)
            self.runtime.check_state(state, expected)
            (state / 'initializing').touch()
            with self.assertRaisesRegex(ValueError, 'interrupted'):
                self.runtime.check_state(state, expected)
            (state / 'initializing').unlink()
            (state / 'ready').write_text(json.dumps(expected))
            self.runtime.check_state(state, expected)
            for key, value in [('deployment_id', 'deployment-B'), ('version', '18'),
                               ('server_address', 'new.example.test'),
                               ('console_address', 'other.example.test'),
                               ('image_fingerprint', 'packages-B')]:
                with self.subTest(key=key), self.assertRaises(ValueError):
                    self.runtime.check_state(state, {**expected, key: value})

    def test_installer_output_is_redacted_and_exit_status_is_preserved(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = pathlib.Path(tmp) / 'installer.log'
            code = "import sys; print('password=Abcd123456789xyz'); sys.exit(7)"
            status = self.runtime.run_private([sys.executable, '-c', code], ['Abcd123456789xyz'], path)
            self.assertEqual(status, 7)
            self.assertEqual(path.read_text(), 'password=[REDACTED]\n')
            self.assertEqual(path.stat().st_mode & 0o777, 0o600)

    def test_private_files_are_not_world_readable(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = pathlib.Path(tmp) / 'answers'
            self.runtime.private_write(path, 'sensitive')
            self.assertEqual(path.stat().st_mode & 0o777, 0o600)

    def test_endpoint_agent_answers_validates_server_and_sets_defaults(self):
        answer = self.runtime.endpoint_agent_answers('ksc.example.test')
        values = dict(line.split('=', 1) for line in answer.splitlines())
        self.assertEqual(values, {
            'KLNAGENT_AUTOINSTALL': '1',
            'EULA_ACCEPTED': '1',
            'KLNAGENT_SERVER': 'ksc.example.test',
            'KLNAGENT_PORT': '14000',
            'KLNAGENT_SSLPORT': '13000',
            'KLNAGENT_USESSL': '1',
            'KLNAGENT_GW_MODE': '2',
        })
        for invalid in ('bad host', 'ksc.example.test\nEULA_ACCEPTED=0', ''):
            with self.subTest(invalid=invalid), self.assertRaises(ValueError):
                self.runtime.endpoint_agent_answers(invalid)

    def test_endpoint_kesl_answers_contains_expected_settings(self):
        answer = self.runtime.endpoint_kesl_answers()
        values = dict(line.split('=', 1) for line in answer.splitlines())
        self.assertEqual(values, {
            'EULA_AGREED': 'yes',
            'PRIVACY_POLICY_AGREED': 'yes',
            'USE_KSN': 'no',
            'LOCALE': 'en_US.utf8',
            'UPDATER_SOURCE': 'SCServer',
            'PROXY_SERVER': 'none',
            'UPDATE_EXECUTE': 'no',
            'KERNEL_SRCS_INSTALL': 'no',
            'GROUP_CLEAN': 'no',
            'CONFIGURE_SELINUX': 'no',
            'INTERCEPTOR_MODE': 'UseFanotify',
            'INTERCEPTOR_FALLBACK_STRATEGY': 'FallbackToLimitedMode',
            'KSVLA_MODE': 'no',
            'ENDPOINT_AGENT_MODE': 'no',
            'EDR_EXPERT_CLOUD_MODE': 'no',
        })

    def test_volume_markers_for_each_role(self):
        base = ['/var/lib/kscl-state', '/etc', '/var/opt/kaspersky', '/var/lib/dpkg']
        self.assertEqual(
            [str(p.parent) for p in self.runtime.volume_markers('server')],
            base + ['/trust'],
        )
        self.assertEqual(
            [str(p.parent) for p in self.runtime.volume_markers('console')],
            base + ['/var/lib/ksc-web-console'],
        )
        self.assertEqual(
            [str(p.parent) for p in self.runtime.volume_markers('endpoint')],
            base,
        )
        with self.assertRaises(ValueError):
            self.runtime.volume_markers('unknown')

    def test_endpoint_units_and_symlinks_survive_loss_of_container_layer(self):
        import os
        with tempfile.TemporaryDirectory() as tmp:
            source = pathlib.Path(tmp, 'usr'); source.mkdir()
            target = pathlib.Path(tmp, 'etc'); target.mkdir()
            wants = target / 'multi-user.target.wants'; wants.mkdir()
            for name in ('klnagent64', 'kesl'):
                (source / (name + '.service')).write_text(f'[Service]\nExecStart=/opt/{name}\n')
                (wants / (name + '.service')).symlink_to(source / (name + '.service'))
            (target / 'klnagent.service').symlink_to(source / 'klnagent64.service')
            self.runtime.persist_units(source, target, role='endpoint')
            for path in source.iterdir():
                path.unlink()
            for name in ('klnagent64', 'kesl'):
                unit = target / (name + '.service')
                self.assertIn(f'ExecStart=/opt/{name}', unit.read_text())
                self.assertEqual(unit.stat().st_mode & 0o777, 0o644)
                self.assertEqual(os.readlink(wants / (name + '.service')), str(unit))
            self.assertEqual(os.readlink(target / 'klnagent.service'), str(target / 'klnagent64.service'))
            with self.assertRaises(ValueError):
                self.runtime.persist_units(source, target, role='unknown')

    def test_restore_endpoint_links_recreates_symlinks_and_validates_source(self):
        import os
        with tempfile.TemporaryDirectory() as tmp:
            install_root = pathlib.Path(tmp, 'var-opt/kesl/install-current')
            opt_kesl = pathlib.Path(tmp, 'opt/kesl')
            bin_link = pathlib.Path(tmp, 'usr-bin/kesl-control')
            log_dir = pathlib.Path(tmp, 'var-log/kesl')
            with self.assertRaises(ValueError):
                self.runtime.restore_endpoint_links(install_root, opt_kesl, bin_link, log_dir)
            payload = install_root / 'opt/kaspersky/kesl'
            (payload / 'bin').mkdir(parents=True)
            (payload / 'bin/kesl-control').write_text('#!/bin/sh\n')
            (payload / 'lib64').mkdir()
            (payload / 'resource').write_text('res')
            # Pre-populate a stale directory and wrong symlink in opt_kesl.
            (opt_kesl / 'lib64').mkdir(parents=True)
            (opt_kesl / 'bin').symlink_to('/missing/bin')
            self.runtime.restore_endpoint_links(install_root, opt_kesl, bin_link, log_dir)
            self.assertEqual(opt_kesl.stat().st_mode & 0o777, 0o711)
            self.assertEqual(log_dir.stat().st_mode & 0o777, 0o700)
            for name in ('bin', 'lib64', 'resource'):
                self.assertEqual(os.readlink(opt_kesl / name), str(payload / name))
            self.assertEqual(os.readlink(bin_link), str(payload / 'bin/kesl-control'))
            # Second call is idempotent.
            self.runtime.restore_endpoint_links(install_root, opt_kesl, bin_link, log_dir)
            self.assertEqual(os.readlink(bin_link), str(payload / 'bin/kesl-control'))

if __name__ == '__main__':
    unittest.main()

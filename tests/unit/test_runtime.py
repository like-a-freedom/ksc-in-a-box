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

if __name__ == '__main__':
    unittest.main()

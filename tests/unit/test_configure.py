import pathlib
import subprocess
import sys
import tempfile
import unittest

SCRIPT = pathlib.Path(__file__).resolve().parents[2] / 'scripts/configure.py'

class ConfigureTests(unittest.TestCase):
    def test_creates_private_credentials_and_refuses_to_replace_them(self):
        self.assertTrue(SCRIPT.exists(), 'credential preparation command is missing')
        with tempfile.TemporaryDirectory() as tmp:
            args = [sys.executable, str(SCRIPT), '--directory', tmp,
                    '--server', 'ksc.localhost', '--console', 'console.localhost']
            first = subprocess.run(args, capture_output=True, text=True)
            self.assertEqual(first.returncode, 0, first.stderr)
            directory = pathlib.Path(tmp)
            original = (directory / 'secrets/admin_password').read_bytes()
            mfa = directory / 'secrets/mfa_admin_password'
            self.assertTrue(mfa.exists(), 'MFA administrator needs its own runtime password')
            self.assertEqual(mfa.stat().st_mode & 0o777, 0o600)
            self.assertNotEqual(mfa.read_bytes(), original)
            self.assertNotIn(mfa.read_text().strip(), first.stdout + first.stderr)
            classes = [any(c.isupper() for c in original.decode()),
                       any(c.islower() for c in original.decode()),
                       any(c.isdigit() for c in original.decode()),
                       any(c in '_-' for c in original.decode())]
            self.assertGreaterEqual(sum(classes), 3, 'KSC requires three password character groups')
            self.assertEqual((directory / 'secrets/admin_password').stat().st_mode & 0o777, 0o600)
            self.assertNotIn(original.decode().strip(), first.stdout + first.stderr)
            self.assertIn('KSCL_ACCEPT_EULA=no', (directory / 'stack.env').read_text())
            second = subprocess.run(args, capture_output=True, text=True)
            self.assertNotEqual(second.returncode, 0)
            self.assertEqual((directory / 'secrets/admin_password').read_bytes(), original)

    def test_defaults_create_a_local_lab_without_accepting_vendor_terms(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = subprocess.run([sys.executable, str(SCRIPT), '--directory', tmp],
                                    capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            values = dict(line.split('=', 1) for line in
                          pathlib.Path(tmp, 'stack.env').read_text().splitlines())
            self.assertEqual(values['KSCL_SERVER_ADDRESS'], 'ksc.localhost')
            self.assertEqual(values['KSCL_CONSOLE_ADDRESS'], 'console.localhost')
            self.assertEqual(values['KSCL_CONSOLE_PORT'], '8080')
            self.assertEqual(values['KSCL_PROJECT_NAME'], 'kscl17')
            self.assertEqual(values['KSCL_ACCEPT_EULA'], 'no')
            self.assertEqual(values['KSCL_ACCEPT_PRIVACY'], 'no')
            self.assertEqual(len(list(pathlib.Path(tmp, 'secrets').iterdir())), 5)

    def test_custom_settings_and_explicit_consent_are_saved(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = subprocess.run([sys.executable, str(SCRIPT), '--directory', tmp,
                                     '--server', 'ksc.lab.test', '--console', 'console.lab.test',
                                     '--port', '18443', '--project', 'my-lab',
                                     '--accept-eula', '--accept-privacy'],
                                    capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            values = dict(line.split('=', 1) for line in
                          pathlib.Path(tmp, 'stack.env').read_text().splitlines())
            self.assertEqual(values['KSCL_CONSOLE_PORT'], '18443')
            self.assertEqual(values['KSCL_PROJECT_NAME'], 'my-lab')
            self.assertEqual(values['KSCL_SERVER_ADDRESS'], 'ksc.lab.test')
            self.assertEqual(values['KSCL_ACCEPT_EULA'], 'yes')
            self.assertEqual(values['KSCL_ACCEPT_PRIVACY'], 'yes')

    def test_invalid_port_or_project_creates_nothing(self):
        for option, value in (('--port', '0'), ('--port', '65536'),
                              ('--project', '../other'), ('--project', '')):
            with self.subTest(option=option, value=value), tempfile.TemporaryDirectory() as tmp:
                result = subprocess.run([sys.executable, str(SCRIPT), '--directory', tmp,
                                         option, value], capture_output=True, text=True)
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(list(pathlib.Path(tmp).iterdir()), [])

    def test_invalid_hostname_does_not_create_credentials(self):
        self.assertTrue(SCRIPT.exists(), 'credential preparation command is missing')
        with tempfile.TemporaryDirectory() as tmp:
            result = subprocess.run([sys.executable, str(SCRIPT), '--directory', tmp,
                                     '--server', 'x\nEULA=yes', '--console', 'console.localhost'],
                                    capture_output=True, text=True)
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(list(pathlib.Path(tmp).iterdir()), [])

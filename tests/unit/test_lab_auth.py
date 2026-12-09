"""Verify lab account policy at the vendor HTTP boundary."""
import importlib.util
import io
import json
import pathlib
import tempfile
import unittest
import urllib.error
from unittest.mock import patch

ROOT = pathlib.Path(__file__).resolve().parents[2]


class LabAuthTests(unittest.TestCase):
    def setUp(self):
        path = ROOT / 'container/lab_auth.py'
        self.assertTrue(path.exists(), 'Lab authentication bootstrap is missing')
        spec = importlib.util.spec_from_file_location('lab_auth', path)
        self.auth = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.auth)

    def run_flow(self, steps, seed):
        def respond(request, **kwargs):
            self.assertTrue(steps, 'Unexpected API request')
            method, body, result = steps.pop(0)
            self.assertTrue(request.full_url.endswith('/' + method))
            self.assertEqual(json.loads(request.data), body)
            if method == 'TotpRegistration.SaveSecretForCurrentUser':
                self.assertEqual(seed.stat().st_mode & 0o777, 0o600)
                self.assertIn('secret', json.loads(seed.read_text()))
            if method == 'Session.StartSession' and 'KSCBasic' in request.headers.get('Authorization', ''):
                self.assertIn('a3NjbWZhYWRtaW4=' if not seed.exists() else 'a3NjYWRtaW4=', request.headers['Authorization'])
            if isinstance(result, str):
                raise urllib.error.HTTPError(request.full_url, 401, 'challenge',
                                             {'X-KSC-Session': 'challenge', 'WWW-Authenticate': result}, io.BytesIO())
            return io.BytesIO(json.dumps(result).encode())
        with patch('urllib.request.urlopen', side_effect=respond):
            self.auth.configure_lab_login(self.auth.Client('ksc.example.test', context=object()),
                                          'helper-password', 'admin-password', 71, seed)
        self.assertFalse(steps, 'Missing API request')

    def enrollment_steps(self):
        return [
            ('Session.StartSession', {}, 'KSCMFA type="totpreg"'),
            ('TotpRegistration.GenerateSecret', {}, {'PxgRetVal': 'secret-id', 'pSecret': {
                'TotpSecret': 'GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ',
                'TotpSecretUri': 'otpauth://totp/test?period=30&digits=6&algorithm=SHA1'}}),
            ('TotpRegistration.SaveSecretForCurrentUser', {'wstrSecretId': 'secret-id', 'wstrValidationCode': '287082'}, {}),
            ('Session.StartSession', {}, {'PxgRetVal': 'mfa-session'}),
            ('TotpUserSettings.IfEnabled2FaForUser', {'llTrusteeId': 0}, {'PxgRetVal': 2}),
            ('SecurityPolicy.GetCurrentUserTrusteeId', {}, {'PxgRetVal': 72}),
        ]

    def test_second_admin_excludes_only_kscadmin_and_verifies_password_login(self):
        with tempfile.TemporaryDirectory() as directory, patch('time.time', return_value=59):
            seed = pathlib.Path(directory) / 'mfa-admin-totp.json'
            steps = self.enrollment_steps() + [
                ('TotpUserSettings.AddUserToTotpRequrementExceptions', {'llTrusteeId': 71, 'bInExceptions': True}, {}),
                ('Session.EndSession', {}, {}),
                ('Session.StartSession', {}, {'PxgRetVal': 'password-session'}),
                ('SecurityPolicy.GetCurrentUserTrusteeId', {}, {'PxgRetVal': 71}),
                ('TotpUserSettings.IfEnabled2FaForUser', {'llTrusteeId': 0}, {'PxgRetVal': 0}),
                ('Session.EndSession', {}, {}),
            ]
            self.run_flow(steps, seed)
            self.assertEqual(seed.stat().st_mode & 0o777, 0o600, 'Keep the MFA administrator recovery seed private')

    def test_failure_retains_seed_and_redacts_vendor_error_message(self):
        with tempfile.TemporaryDirectory() as directory, patch('time.time', return_value=59):
            seed = pathlib.Path(directory) / 'mfa-admin-totp.json'
            steps = self.enrollment_steps() + [
                ('TotpUserSettings.AddUserToTotpRequrementExceptions', {'llTrusteeId': 71, 'bInExceptions': True},
                 {'PxgError': {'code': 1184, 'module': 'KLSTD', 'subcode': 0, 'message': 'helper-password'}}),
                ('Session.EndSession', {}, {}),
            ]
            with self.assertRaisesRegex(RuntimeError, r'KSC error 1184 .*KLSTD.*0') as raised:
                self.run_flow(steps, seed)
            self.assertNotIn('helper-password', str(raised.exception))
            self.assertTrue(seed.exists())

    def test_refuses_to_replace_missing_existing_enrollment(self):
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(RuntimeError, 'existing.*seed'):
                self.run_flow([('Session.StartSession', {}, 'KSCMFA type="totp"'),
                               ('Session.EndSession', {}, {})], pathlib.Path(directory) / 'absent')

    def test_requires_enrolled_mfa_on_the_second_administrator(self):
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(RuntimeError, 'MFA administrator must have'):
                self.run_flow([('Session.StartSession', {}, {'PxgRetVal': 'password-session'}),
                               ('TotpUserSettings.IfEnabled2FaForUser', {'llTrusteeId': 0}, {'PxgRetVal': 0}),
                               ('Session.EndSession', {}, {})], pathlib.Path(directory) / 'absent')

    def test_rfc_6238_vector(self):
        self.assertEqual(self.auth.totp({'secret': 'GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ',
                                        'digits': 8, 'period': 30, 'algorithm': 'sha1'}, now=59), '94287082')

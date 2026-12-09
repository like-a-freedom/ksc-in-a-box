#!/usr/bin/env python3
"""Set the initial lab administrator's per-account 2FA exception through KSC OpenAPI."""
import argparse
import base64
import hashlib
import hmac
import json
import os
import pathlib
import ssl
import struct
import time
import urllib.error
import urllib.parse
import urllib.request


def totp(settings, now=None):
    secret = settings['secret']
    key = base64.b32decode(secret + '=' * ((-len(secret)) % 8))
    counter = int(time.time() if now is None else now) // settings['period']
    digest = hmac.new(key, struct.pack('>Q', counter), getattr(hashlib, settings['algorithm'])).digest()
    offset = digest[-1] & 15
    return str((struct.unpack('>I', digest[offset:offset + 4])[0] & 0x7fffffff)
               % 10 ** settings['digits']).zfill(settings['digits'])


class Client:
    def __init__(self, address, context=None):
        self.url = f'https://{address}:13299/api/v1.0/'
        self.context = context or ssl.create_default_context(cafile='/trust/klserver.cer')
        self.session = None

    def call(self, method, body=None, authorization=None):
        headers = {'Content-Type': 'application/json'}
        if self.session:
            headers['X-KSC-Session'] = self.session
        if authorization:
            headers['Authorization'] = authorization
        request = urllib.request.Request(self.url + method, data=json.dumps(body or {}).encode(), headers=headers)
        try:
            with urllib.request.urlopen(request, context=self.context, timeout=30) as response:
                data = json.load(response)
        except urllib.error.HTTPError as error:
            with error:
                self.session = error.headers.get('X-KSC-Session', self.session)
                if error.code == 401 and self.session:
                    return {'challenge': error.headers.get('WWW-Authenticate', '')}
                raise RuntimeError(f'{method}: HTTP {error.code}') from None
        if 'PxgError' in data:
            error = data['PxgError']
            # Vendor messages may contain request data. Report identifiers only.
            raise RuntimeError(f'{method}: KSC error {error.get("code")} '
                               f'(module {error.get("module")}, subcode {error.get("subcode")})')
        if method == 'Session.StartSession' and data.get('PxgRetVal'):
            self.session = data['PxgRetVal']
        return data

    def basic(self, username, password):
        encode = lambda text: base64.b64encode(text.encode()).decode()
        return self.call('Session.StartSession', authorization=
                         f'KSCBasic user="{encode(username)}", pass="{encode(password)}", internal="1"')

    def close(self):
        if self.session:
            try:
                self.call('Session.EndSession')
            finally:
                self.session = None

    def enroll(self, seed_file):
        result = self.call('TotpRegistration.GenerateSecret')
        query = urllib.parse.parse_qs(urllib.parse.urlparse(result['pSecret']['TotpSecretUri']).query)
        settings = {'secret': result['pSecret']['TotpSecret'], 'period': int(query.get('period', ['30'])[0]),
                    'digits': int(query.get('digits', ['6'])[0]),
                    'algorithm': query.get('algorithm', ['SHA1'])[0].lower()}
        # Keep a private recovery copy before committing registration. Never replace one.
        fd = os.open(seed_file, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
        with os.fdopen(fd, 'w') as stream:
            json.dump(settings, stream)
        self.call('TotpRegistration.SaveSecretForCurrentUser',
                  {'wstrSecretId': result['PxgRetVal'], 'wstrValidationCode': totp(settings)})
        return settings


def login_mfa_admin(client, password, seed_file):
    result = client.basic('kscmfaadmin', password)
    challenge = result.get('challenge', '')
    if 'totpreg' in challenge:
        client.enroll(seed_file)
        result = client.call('Session.StartSession', authorization='KSCMFA totpregistered="1"')
    elif challenge:
        if not seed_file.exists():
            raise RuntimeError('An existing MFA enrollment requires its existing private seed')
        settings = json.loads(seed_file.read_text())
        result = client.call('Session.StartSession', authorization=f'KSCMFA totp="{totp(settings)}"')
    if not result.get('PxgRetVal'):
        raise RuntimeError('MFA administrator authentication did not establish a session')
    if client.call('TotpUserSettings.IfEnabled2FaForUser', {'llTrusteeId': 0})['PxgRetVal'] != 2:
        raise RuntimeError('The MFA administrator must have registered 2FA')


def configure_lab_login(client, mfa_password, admin_password, trustee, seed_file):
    if not isinstance(trustee, int) or trustee <= 0:
        raise ValueError('Invalid kscadmin trustee ID')
    try:
        login_mfa_admin(client, mfa_password, seed_file)
        if client.call('SecurityPolicy.GetCurrentUserTrusteeId')['PxgRetVal'] == trustee:
            raise RuntimeError('The MFA administrator must differ from kscadmin')
        # The misspelling Requrement is part of the vendor API name.
        client.call('TotpUserSettings.AddUserToTotpRequrementExceptions',
                    {'llTrusteeId': trustee, 'bInExceptions': True})
    finally:
        client.close()
    try:
        if not client.basic('kscadmin', admin_password).get('PxgRetVal'):
            raise RuntimeError('Password-only login was not established')
        if client.call('SecurityPolicy.GetCurrentUserTrusteeId')['PxgRetVal'] != trustee:
            raise RuntimeError('The authenticated administrator does not match the created account')
        if client.call('TotpUserSettings.IfEnabled2FaForUser', {'llTrusteeId': 0})['PxgRetVal'] != 0:
            raise RuntimeError('Password-only login still requires MFA')
    finally:
        client.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--admin-id', type=pathlib.Path, default=pathlib.Path('/run/kscl/admin-id.json'))
    parser.add_argument('--mfa-password-file', type=pathlib.Path,
                        default=pathlib.Path('/run/secrets/mfa_admin_password'))
    args = parser.parse_args()
    configure_lab_login(Client(os.environ['KSCL_SERVER_ADDRESS']), args.mfa_password_file.read_text().strip(),
                        pathlib.Path('/run/secrets/admin_password').read_text().strip(),
                        json.loads(args.admin_id.read_text())['TrusteeID'],
                        pathlib.Path('/var/lib/kscl-state/mfa-admin-totp.json'))
    print('Lab login configured: kscadmin uses its password; kscmfaadmin retains 2FA.')


if __name__ == '__main__':
    try:
        main()
    except (RuntimeError, OSError, ValueError, KeyError) as error:
        raise SystemExit(str(error)) from None

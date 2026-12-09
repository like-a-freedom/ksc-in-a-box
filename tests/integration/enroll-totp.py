#!/usr/bin/env python3
"""Explicit test-only MFA enrollment. Run inside an isolated server to opt kscadmin into MFA.
Keeps the authenticator seed private in server_state. Never disables MFA.
"""
import base64
import hashlib
import hmac
import json
import os
import pathlib
import ssl
import struct
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

seed_file = pathlib.Path('/var/lib/kscl-state/admin-totp.json')
if seed_file.exists():
    raise SystemExit('TOTP test seed already exists; refusing to replace it')
context = ssl.create_default_context(cafile='/trust/klserver.cer')
session = None


def call(method, body=None, auth=None):
    global session
    headers = {'Content-Type': 'application/json'}
    if session:
        headers['X-KSC-Session'] = session
    if auth:
        headers['Authorization'] = auth
    request = urllib.request.Request(
        f'https://{os.environ["KSCL_SERVER_ADDRESS"]}:13299/api/v1.0/{method}',
        data=json.dumps(body or {}).encode(), headers=headers)
    try:
        with urllib.request.urlopen(request, context=context, timeout=30) as response:
            data = json.load(response)
    except urllib.error.HTTPError as error:
        session = error.headers.get('X-KSC-Session', session)
        if error.code == 401 and session:
            return {'challenge': error.headers.get('WWW-Authenticate', '')}
        raise RuntimeError(f'{method}: HTTP {error.code}') from None
    if 'PxgError' in data:
        error = data['PxgError']
        raise RuntimeError(f'{method}: KSC error {error.get("code")} '
                           f'(module {error.get("module")}, subcode {error.get("subcode")})')
    return data


encode = lambda text: base64.b64encode(text.encode()).decode()
password = pathlib.Path('/run/secrets/admin_password').read_text().strip()
try:
    result = call('Session.StartSession', auth=
        f'KSCBasic user="{encode("kscadmin")}", pass="{encode(password)}", internal="1"')
    if result.get('PxgRetVal'):
        session = result['PxgRetVal']
    elif 'totpreg' not in result.get('challenge', ''):
        raise RuntimeError('Administrator already requires an existing authenticator')
    if result.get('PxgRetVal'):
        # Registration alone leaves a vendor exclusion entry that restore can use
        # to discard the new secret. A different MFA administrator removes it first.
        trustee = call('SecurityPolicy.GetCurrentUserTrusteeId')['PxgRetVal']
        call('Session.EndSession')
        session = None
        sys.path.insert(0, '/usr/local/lib/kscl')
        from lab_auth import Client, login_mfa_admin
        helper = Client(os.environ['KSCL_SERVER_ADDRESS'])
        try:
            login_mfa_admin(helper, pathlib.Path('/run/secrets/mfa_admin_password').read_text().strip(),
                            pathlib.Path('/var/lib/kscl-state/mfa-admin-totp.json'))
            helper.call('TotpUserSettings.AddUserToTotpRequrementExceptions',
                        {'llTrusteeId': trustee, 'bInExceptions': False})
            helper.call('TotpUserSettings.AddUserToSetupAllowedList', {'llTrusteeId': trustee, 'bAdd': True})
        finally:
            helper.close()
        result = call('Session.StartSession', auth=
            f'KSCBasic user="{encode("kscadmin")}", pass="{encode(password)}", internal="1"')
        if 'totpreg' not in result.get('challenge', ''):
            raise RuntimeError('Expected MFA registration after removing the lab exception')
    registration_challenge = 'totpreg' in result.get('challenge', '')
    result = call('TotpRegistration.GenerateSecret')
    secret = result['pSecret']['TotpSecret']
    query = urllib.parse.parse_qs(urllib.parse.urlparse(result['pSecret']['TotpSecretUri']).query)
    settings = {'secret': secret, 'period': int(query.get('period', ['30'])[0]),
                'digits': int(query.get('digits', ['6'])[0]),
                'algorithm': query.get('algorithm', ['SHA1'])[0].lower()}
    # Persist BEFORE committing registration, so a failed HTTP response cannot
    # discard the only copy of an already-enrolled authenticator seed.
    fd = os.open(seed_file, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    with os.fdopen(fd, 'w') as stream:
        json.dump(settings, stream)
    key = base64.b32decode(secret + '=' * ((-len(secret)) % 8))
    digest = hmac.new(key, struct.pack('>Q', int(time.time()) // settings['period']),
                      getattr(hashlib, settings['algorithm'])).digest()
    offset = digest[-1] & 15
    code = str((struct.unpack('>I', digest[offset:offset+4])[0] & 0x7fffffff)
               % 10 ** settings['digits']).zfill(settings['digits'])
    call('TotpRegistration.SaveSecretForCurrentUser',
         {'wstrSecretId': result['PxgRetVal'], 'wstrValidationCode': code})
    # Finish a registration challenge only when login was initially incomplete.
    # An excluded user's authenticated session stays valid during self-enrollment.
    if registration_challenge:
        result = call('Session.StartSession', auth='KSCMFA totpregistered="1"')
        session = result.get('PxgRetVal', session)
        if not result.get('PxgRetVal'):
            raise RuntimeError('MFA enrollment did not establish a session')
    print('MFA enrolled; TLS certificate and hostname verified; seed kept private.')
finally:
    if session:
        call('Session.EndSession')

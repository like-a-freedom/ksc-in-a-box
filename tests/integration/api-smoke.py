#!/usr/bin/env python3
"""Run inside server: authenticated OpenAPI 17 read with verified TLS and explicit login expectations."""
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
import urllib.request

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--create-group', action='store_true')
parser.add_argument('--hosts', action='store_true')
parser.add_argument('--expect-group', action='store_true')
parser.add_argument('--expect-host-id')
auth = parser.add_mutually_exclusive_group()
auth.add_argument('--password-only', action='store_true')
auth.add_argument('--require-mfa', action='store_true')
args = parser.parse_args()
context = ssl.create_default_context(cafile='/trust/klserver.cer')
address = os.environ['KSCL_SERVER_ADDRESS']
session = None


def call(method, body=None, authorization=None):
    global session
    headers = {'Content-Type': 'application/json'}
    if session:
        headers['X-KSC-Session'] = session
    if authorization:
        headers['Authorization'] = authorization
    request = urllib.request.Request(f'https://{address}:13299/api/v1.0/{method}',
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


def totp(settings):
    secret = settings['secret']
    key = base64.b32decode(secret + '=' * ((-len(secret)) % 8))
    counter = struct.pack('>Q', int(time.time()) // settings['period'])
    digest = hmac.new(key, counter, getattr(hashlib, settings['algorithm'])).digest()
    offset = digest[-1] & 15
    return str((struct.unpack('>I', digest[offset:offset+4])[0] & 0x7fffffff)
               % 10 ** settings['digits']).zfill(settings['digits'])


encode = lambda value: base64.b64encode(value.encode()).decode()
password = pathlib.Path('/run/secrets/admin_password').read_text().strip()
try:
    result = call('Session.StartSession', authorization=
                  f'KSCBasic user="{encode("kscadmin")}", pass="{encode(password)}", internal="1"')
    used_mfa = 'challenge' in result
    if args.password_only and used_mfa:
        raise RuntimeError('Expected password-only lab login, but KSC requires MFA')
    if args.require_mfa and not used_mfa:
        raise RuntimeError('Expected MFA, but KSC accepted the password alone')
    if used_mfa:
        if 'totpreg' in result['challenge']:
            raise RuntimeError('Enroll administrator TOTP first; no automatic MFA bypass')
        settings = json.loads(pathlib.Path('/var/lib/kscl-state/admin-totp.json').read_text())
        result = call('Session.StartSession', authorization=f'KSCMFA totp="{totp(settings)}"')
    session = result.get('PxgRetVal', session)
    if not result.get('PxgRetVal'):
        raise RuntimeError('Authenticated session was not established')
    root = call('HostGroup.GroupIdGroups')['PxgRetVal']
    info = call('HostGroup.GetGroupInfoEx', {'nGroupId': root, 'pArrAttributes': ['id', 'name']})
    print('Authenticated TLS read (' + ('MFA' if used_mfa else 'password-only') + '):', json.dumps(info['PxgRetVal']))
    if args.create_group or args.expect_group:
        try:
            group = call('HostGroup.GetGroupId', {'nParent': root, 'strName': 'Docker acceptance'})['PxgRetVal']
        except RuntimeError:
            group = None
        if args.expect_group and (not group or group < 0):
            raise RuntimeError('Acceptance group was not preserved')
        if not group or group < 0:
            group = call('HostGroup.AddGroup', {'pInfo': {'name': 'Docker acceptance', 'parentId': root}})['PxgRetVal']
        info = call('HostGroup.GetGroupInfoEx', {'nGroupId': group, 'pArrAttributes': ['id', 'name']})
        print('Acceptance group:', json.dumps(info['PxgRetVal']))
    if args.hosts or args.expect_host_id:
        fields = ['KLHST_WKS_HOSTNAME', 'KLHST_WKS_DN', 'KLHST_WKS_FQDN', 'KLHST_WKS_LAST_NAGENT_CONNECTED']
        found = call('HostGroup.FindHosts', {'wstrFilter': '', 'vecFieldsToReturn': fields,
                     'vecFieldsToOrder': [], 'pParams': {'KLGRP_FIND_FROM_CUR_VS_ONLY': True}, 'lMaxLifeTime': 600})
        accessor = found['strAccessor']
        try:
            hosts = call('ChunkAccessor.GetItemsChunk', {'strAccessor': accessor, 'nStart': 0, 'nCount': 100})
            print('Hosts:', json.dumps(hosts))
            if args.expect_host_id and not any(item['value'].get('KLHST_WKS_HOSTNAME') == args.expect_host_id
                    for item in hosts['pChunk']['KLCSP_ITERATOR_ARRAY']):
                raise RuntimeError('Original Network Agent identity was not preserved')
        finally:
            call('ChunkAccessor.Release', {'strAccessor': accessor})
finally:
    if session:
        call('Session.EndSession')

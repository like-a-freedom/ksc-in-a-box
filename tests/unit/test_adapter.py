"""Verify optional launcher state preservation and Docker isolation boundaries."""
import argparse
import pathlib
import sys
import tempfile
import unittest
from unittest import mock

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[2] / 'scripts'))
import adapter


class AdapterTests(unittest.TestCase):
    def test_init_is_offline_and_restarts_preserve_identity(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            (root / 'secrets').mkdir()
            password = root / 'password'
            password.write_text('private password')
            ca = root / 'ca.pem'
            ca.write_text('verified public certificate')
            args = argparse.Namespace(directory=root, with_adapter=True, adapter_image='local:test',
                                      adapter_account='reader', adapter_password_file=password, adapter_ca_file=ca)
            model = {'services': {'server': {'environment': {'KSCL_SERVER_ADDRESS': 'ksc.localhost'}}}}
            calls = []
            def run(command, **kwargs):
                calls.append(command)
                if command[:2] == ['docker', 'run']:
                    mount = command[command.index('--mount') + 1]
                    work = pathlib.Path(mount.split('src=')[1].split(',')[0])
                    (work / 'adapter').mkdir(mode=0o700)
                    (work / 'adapter/config.json').write_text('preserved')
            with mock.patch.object(adapter.subprocess, 'run', side_effect=run):
                adapter.validate(args)
                adapter.start(args, ['docker', 'compose'], {}, model)
                self.assertIn('--network=none', calls[0])
                self.assertIn('--pull=never', calls[0])
                self.assertIn('--no-deps', calls[1])
                self.assertNotIn('private password', repr(calls))
                args.adapter_account = args.adapter_password_file = args.adapter_ca_file = None
                adapter.validate(args)
                adapter.start(args, ['docker', 'compose'], {}, model)
                self.assertEqual(len(calls), 3)
                self.assertEqual((root / 'secrets/adapter/config.json').read_text(), 'preserved')

"""Restoration must not replace the identity behind an active API."""
import importlib.util
import pathlib
import tempfile
import unittest
from unittest import mock

SCRIPT = pathlib.Path(__file__).resolve().parents[2] / 'scripts/vendor-backup.py'
spec = importlib.util.spec_from_file_location('vendor_backup', SCRIPT)
backup = importlib.util.module_from_spec(spec)
spec.loader.exec_module(backup)


class RestoreTests(unittest.TestCase):
    def test_running_target_adapter_blocks_restore_before_staging(self):
        with tempfile.TemporaryDirectory() as work:
            password = pathlib.Path(work) / 'password'
            password.write_text('fixture')
            args = ['vendor-backup.py', 'restore', work, '--password-file', str(password),
                    '--project', 'target', '--replace-target']
            with mock.patch('sys.argv', args), mock.patch.object(backup.os, 'umask'), \
                    mock.patch.object(backup, 'run') as run, \
                    mock.patch.object(backup.subprocess, 'check_output',
                                      side_effect=['42', 'server-id', '', 'adapter-id']) as read:
                with self.assertRaisesRegex(RuntimeError, 'adapter'):
                    backup.main()
                self.assertEqual(read.call_args.args[0],
                                 [backup.STACK, '-p', 'target', '--profile', 'adapter', 'ps', '-q', 'adapter'])
                run.assert_not_called()

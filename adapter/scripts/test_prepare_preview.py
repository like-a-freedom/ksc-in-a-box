"""Offline regression tests for signed preview inventory checks."""

from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from build_candidate import sha256
from prepare_preview import check_inventory, verify


class PreviewTest(unittest.TestCase):
    def test_inventory_rejects_modified_extra_and_unsafe_artifacts(self):
        for failure in ("changed", "extra", "traversal", "dotdot", "duplicate", "symlink"):
            with self.subTest(failure=failure), tempfile.TemporaryDirectory() as work:
                root = Path(work)
                artifact = root / "build.json"
                artifact.write_bytes(b"original")
                entry = f"{sha256(b'original')}  build.json\n"
                if failure == "changed":
                    artifact.write_bytes(b"modified")
                elif failure == "extra":
                    (root / "unexpected").write_bytes(b"extra")
                elif failure == "traversal":
                    entry = f"{sha256(b'original')}  ../build.json\n"
                elif failure == "dotdot":
                    entry = f"{sha256(b'original')}  ..\n"
                elif failure == "duplicate":
                    entry += entry
                else:
                    artifact.unlink()
                    artifact.symlink_to(root / "absent")
                (root / "SHA256SUMS").write_text(entry)
                (root / "SHA256SUMS.sigstore.json").write_text("bundle")
                with patch("prepare_preview.subprocess.run"), self.assertRaises(ValueError):
                    verify(root, root / "trusted.pub")

    def test_candidate_rejects_unlisted_files_before_signing(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            (root / "build.json").write_bytes(b"original")
            (root / "SHA256SUMS").write_text(f"{sha256(b'original')}  build.json\n")
            (root / "accidental.secret").write_bytes(b"extra")
            with self.assertRaises(ValueError):
                check_inventory(root)

    def test_external_signer_is_checked_before_artifacts(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            with patch("prepare_preview.subprocess.run", side_effect=RuntimeError("wrong key")) as run:
                with self.assertRaisesRegex(RuntimeError, "wrong key"):
                    verify(root, root / "independently-trusted.pub")
                self.assertIn(str(root / "independently-trusted.pub"), run.call_args.args[0])


if __name__ == "__main__":
    unittest.main()

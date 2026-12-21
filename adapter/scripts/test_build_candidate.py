"""Offline checks for the local Linux packager."""

import io
import json
from pathlib import Path
import tarfile
import tempfile
import unittest
from unittest.mock import patch

from build_candidate import archive_binary, finalize, read_image


NOTICES = (Path(__file__).resolve().parents[1] / "NOTICES.txt").read_bytes()


def tar_bytes(entries):
    data = io.BytesIO()
    with tarfile.open(fileobj=data, mode="w") as archive:
        for name, body in entries:
            info = tarfile.TarInfo(name)
            info.size = len(body)
            info.mode = 0o755 if name == "ksc-api-adapter" else 0o644
            archive.addfile(info, io.BytesIO(body))
    return data.getvalue()


def image_bytes(*extras):
    layer = tar_bytes([
        ("ksc-api-adapter", b"program"),
        ("etc/ssl/certs/ca-certificates.crt", b"bundle"),
        ("NOTICES.txt", NOTICES),
        *extras,
    ])
    manifest = json.dumps([{"Layers": ["layer.tar"]}]).encode()
    return tar_bytes([("manifest.json", manifest), ("layer.tar", layer)])


class CandidateTest(unittest.TestCase):
    def test_incomplete_candidates_leave_no_new_tags(self):
        platforms = {arch: {"tag": f"candidate:{arch}", "image_id": arch}
                     for arch in ("amd64", "arm64")}
        for failure, initial in [
            ("conflict", {"candidate:arm64": "other"}),
            ("second tag", {}),
            ("rename", {"candidate:arm64": "arm64"}),
        ]:
            with self.subTest(failure=failure), tempfile.TemporaryDirectory() as work:
                tags = initial.copy()
                created = []

                def docker(binary, resource, action, *args):
                    self.assertEqual((binary, resource), ("docker", "image"))
                    name = args[-1]
                    if action == "ls":
                        return tags.get(name, "")
                    if action == "tag":
                        if failure == "second tag" and created:
                            raise OSError("tag failed")
                        tags[name] = args[0]
                        created.append(name)
                    elif action == "rm":
                        del tags[name]
                    else:
                        self.fail(f"unexpected image command {action}")

                out = Path(work) / "out"
                out.mkdir()
                dest = Path(work) / "dest"
                if failure == "rename":
                    dest.write_bytes(b"existing")
                with patch("build_candidate.command", docker), self.assertRaises((ValueError, OSError)):
                    finalize(out, dest, platforms)
                self.assertEqual(tags, initial)
                if failure == "conflict":
                    self.assertEqual(created, [])
                if failure == "rename":
                    self.assertEqual(dest.read_bytes(), b"existing")

    def test_exact_image_contents(self):
        self.assertEqual(read_image(image_bytes()), (b"program", b"bundle"))
        for path in ["adapter/operator.token", "ksc-api-adapter", ".wh.ksc-password"]:
            with self.subTest(path=path), self.assertRaises(ValueError):
                read_image(image_bytes((path, b"unexpected")))

    def test_archive_has_one_executable_and_no_host_metadata(self):
        with tempfile.TemporaryDirectory() as work:
            a = Path(work) / "first.tar.gz"
            b = Path(work) / "second.tar.gz"
            archive_binary(a, b"program")
            archive_binary(b, b"program")
            self.assertEqual(a.read_bytes(), b.read_bytes())
            with tarfile.open(a) as archive:
                self.assertEqual(archive.getnames(), ["ksc-api-adapter", "NOTICES.txt"])
                self.assertEqual(archive.extractfile("NOTICES.txt").read(), NOTICES)
                item = archive.getmembers()[0]
                self.assertEqual((item.uid, item.gid, item.mtime, item.mode), (0, 0, 0, 0o755))
                self.assertEqual(archive.extractfile(item).read(), b"program")

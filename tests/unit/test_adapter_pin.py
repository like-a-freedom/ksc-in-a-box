"""The compose adapter pin must track the latest ksc-api-adapter release.

The pin is a full commit SHA so builds are reproducible and match the
configuration that acceptance ran against. A bare SHA is easy to forget,
so this test resolves the newest vX.Y.Z release tag of the adapter
repository and fails here — in CI, not at build time — until the pin in
compose.yaml (and the blob links it governs) is bumped deliberately.
"""
import pathlib
import re
import subprocess
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]
ADAPTER_REPO = 'https://github.com/like-a-freedom/ksc-api-adapter'


def pinned_adapter_commit() -> str:
    service = (ROOT / 'compose.yaml').read_text().split('\n  adapter:\n', 1)[1]
    service = re.split(r'^  \S', service, flags=re.MULTILINE)[0]
    build = re.search(
        rf'(?m)^    build: "{re.escape(ADAPTER_REPO)}\.git#([0-9a-f]{{40}})"$',
        service,
    )
    if build is None:
        raise AssertionError('Pin the adapter to a full commit ID in compose.yaml')
    return build[1]


def latest_release_commit() -> tuple[str, str]:
    """Return (tag, commit) of the newest vX.Y.Z release tag, peeled."""
    proc = subprocess.run(
        ['git', 'ls-remote', ADAPTER_REPO + '.git', 'refs/tags/v*'],
        capture_output=True, text=True, timeout=60, check=False,
    )
    if proc.returncode != 0:
        raise unittest.SkipTest(f'git ls-remote unavailable: {proc.stderr.strip()[:200]}')
    peeled = {}
    plain = {}
    for line in proc.stdout.splitlines():
        sha, _, ref = line.partition('\t')
        name = ref.removeprefix('refs/tags/')
        if name.endswith('^{}'):
            peeled[name[:-3]] = sha
        else:
            plain[name] = sha
    def version_key(tag: str):
        return tuple(int(part) for part in tag[1:].split('.'))
    releases = [tag for tag in plain if re.fullmatch(r'v\d+\.\d+\.\d+', tag)]
    if not releases:
        raise unittest.SkipTest('no vX.Y.Z release tags found in adapter repository')
    latest = max(releases, key=version_key)
    return latest, peeled.get(latest, plain[latest])


class AdapterPinTests(unittest.TestCase):
    def test_pin_tracks_latest_adapter_release(self):
        tag, commit = latest_release_commit()
        self.assertEqual(
            pinned_adapter_commit(), commit,
            f'compose.yaml pins an outdated adapter commit; latest release '
            f'{tag} is {commit}. Bump the pin in compose.yaml and the blob '
            f'links in README.md and docs/adapter-sidecar.md.',
        )


if __name__ == '__main__':
    unittest.main()

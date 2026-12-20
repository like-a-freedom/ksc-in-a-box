"""Publication contracts: portable links and documented pinned downloads."""
import pathlib
import re
import unittest
from urllib.parse import unquote, urlsplit

ROOT = pathlib.Path(__file__).resolve().parents[2]


class DocumentationTests(unittest.TestCase):
    def test_local_links_stay_inside_the_repository_and_exist(self):
        documents = [*ROOT.glob('*.md')]
        for directory in ('adapter', 'docs', 'container', 'scripts', 'tests', '.github'):
            documents.extend(ROOT.joinpath(directory).rglob('*.md'))
        for document in documents:
            for link in re.findall(r'\[[^\]]+\]\(([^)]+)\)', document.read_text()):
                target = urlsplit(link.strip('<>'))
                if target.scheme or not target.path:
                    continue
                path = (document.parent / unquote(target.path)).resolve()
                with self.subTest(document=document.name, link=link):
                    self.assertTrue(path.is_relative_to(ROOT), 'Link leaves the repository')
                    self.assertTrue(path.exists(), 'Broken local link')

    def test_download_checksums_are_documented(self):
        versions = (ROOT / 'docs/versions.md').read_text()
        for source in ('container/Dockerfile', 'tests/integration/agent/Dockerfile'):
            for checksum in re.findall(r"echo '([0-9a-f]{64})  /", (ROOT / source).read_text()):
                with self.subTest(source=source, checksum=checksum):
                    self.assertIn(checksum, versions)

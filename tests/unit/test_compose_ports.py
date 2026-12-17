"""Check the published server ports needed by managed devices and hierarchies."""
import pathlib
import re
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]


class ComposePortTests(unittest.TestCase):
    def test_server_publishes_required_ports_only(self):
        text = (ROOT / 'compose.yaml').read_text()
        server = text.split('\n  server:\n', 1)[1].split('\n  console:\n', 1)[0]
        ports = set(re.findall(r'^\s+- "([^"]+)"', server, re.M))
        expected = {
            '4444:4444/tcp',
            '8060:8060/tcp', '8061:8061/tcp',
            '13000:13000/tcp', '13000:13000/udp',
            '13111:13111/tcp', '13299:13299/tcp',
            '15111:15111/udp', '17000:17000/tcp', '17111:17111/tcp',
        }
        self.assertEqual(expected, ports)
        for closed in ('14000:14000/tcp', '13291:13291/tcp', '19170:19170/tcp',
                       '13292:13292/tcp', '443:443/tcp', '5432:5432/tcp',
                       '9050:9050/tcp'):
            self.assertNotIn(closed, ports)


if __name__ == '__main__':
    unittest.main()

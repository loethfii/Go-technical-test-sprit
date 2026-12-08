import json
from pathlib import Path
import tempfile
import tomllib
import unittest
from unittest.mock import patch
from types import SimpleNamespace
from configure_mcp import configure, register_codex


class ConfigureMCPTest(unittest.TestCase):
    def test_merge_rerun_and_custom_ports_preserve_unrelated_settings(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / '.codex').mkdir()
            (root / '.codex/config.toml').write_text('model = "existing-model"\n[mcp_servers.other]\nurl = "http://example.invalid/mcp"\n')
            (root / '.mcp.json').write_text(json.dumps({'mcpServers': {'other': {'command': 'existing'}}, 'other_setting': True}))
            configure(root)
            before = {p.relative_to(root): p.read_bytes() for p in root.rglob('*') if p.is_file()}
            configure(root)
            after = {p.relative_to(root): p.read_bytes() for p in root.rglob('*') if p.is_file()}
            self.assertEqual(before, after)
            configure(root, 18081, 18082)
            data = tomllib.loads((root / '.codex/config.toml').read_text())
            self.assertEqual(data['model'], 'existing-model')
            self.assertIn('other', data['mcp_servers'])
            self.assertEqual(data['mcp_servers']['local_postgres']['url'], 'http://127.0.0.1:18081/mcp')
            claude = json.loads((root / '.mcp.json').read_text())
            self.assertTrue(claude['other_setting'])
            self.assertEqual(claude['mcpServers']['other']['command'], 'existing')

    def test_custom_existing_server_is_not_overwritten(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / '.mcp.json').write_text('{"mcpServers":{"local_redis":{"command":"keep-me"}}}')
            with self.assertRaises(ValueError):
                configure(root)
            self.assertFalse((root / '.codex/config.toml').exists())

    def test_codex_registration_only_adds_missing_local_servers(self):
        urls = {'local_postgres': 'http://127.0.0.1:8081/mcp', 'local_redis': 'http://127.0.0.1:8082/mcp'}
        configured = [{'name': 'other', 'transport': {'url': 'http://example.invalid/mcp'}},
                      {'name': 'local_postgres', 'transport': {'url': urls['local_postgres']}}]
        with patch('configure_mcp.shutil.which', return_value='codex'), patch('configure_mcp.subprocess.run') as run:
            run.side_effect = [SimpleNamespace(returncode=0, stdout=json.dumps(configured)), SimpleNamespace(returncode=0)]
            register_codex(urls)
            self.assertEqual(run.call_count, 2)
            self.assertEqual(run.call_args.args[0], ['codex', 'mcp', 'add', 'local_redis', '--url', urls['local_redis']])

    def test_codex_conflicting_existing_connection_is_preserved(self):
        with patch('configure_mcp.shutil.which', return_value='codex'), patch('configure_mcp.subprocess.run') as run:
            run.return_value = SimpleNamespace(returncode=0, stdout=json.dumps([{'name': 'local_postgres', 'transport': {'url': 'http://custom.invalid/mcp'}}]))
            with self.assertRaises(ValueError):
                register_codex({'local_postgres': 'http://127.0.0.1:8081/mcp'})
            self.assertEqual(run.call_count, 1)

    def test_rejects_invalid_or_identical_ports(self):
        with tempfile.TemporaryDirectory() as directory:
            for ports in [(0, 8082), (8081, 65536), (8081, 8081)]:
                with self.assertRaises(ValueError):
                    configure(Path(directory), *ports)


if __name__ == '__main__':
    unittest.main()

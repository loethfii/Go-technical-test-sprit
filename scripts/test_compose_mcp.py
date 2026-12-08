"""Validate MCP env forwarding without connecting to databases or printing secrets."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class ComposeMCPTest(unittest.TestCase):
    def config(self, values):
        # Isolate these tests from real .env and exported provider credentials.
        env = {k: v for k, v in os.environ.items()
               if not k.startswith(('DB_', 'REDIS_', 'APP_', 'COMPOSE_', 'JWT_'))}
        with tempfile.NamedTemporaryFile(mode='w') as fixture:
            fixture.write('\n'.join(f'{k}={v}' for k, v in values.items()))
            fixture.flush()
            result = subprocess.run(
                ['docker', 'compose', '--env-file', fixture.name, '-f',
                 str(ROOT / 'docker-compose.yml'), 'config', '--format', 'json'],
                env=env, capture_output=True, text=True)
        if result.returncode:
            self.fail('Compose configuration validation failed (output withheld)')
        return json.loads(result.stdout)['services']

    def test_local_fallbacks(self):
        services = self.config({})
        pg = services['mcp-postgres']['environment']
        self.assertEqual((pg['DB_HOST'], pg['DB_PORT'], pg['DB_USER'],
                          pg['DB_PASSWORD'], pg['DB_NAME'], pg['DB_SSLMODE']),
                         ('postgres', '5432', 'postgres', 'postgres', 'meeting_room_booking', 'disable'))
        redis = services['mcp-redis']['environment']
        self.assertEqual((redis['REDIS_HOST'], redis['REDIS_PORT'],
                          redis['REDIS_DB'], redis['REDIS_TLS']),
                         ('redis', '6379', '0', 'false'))

    def test_cloud_forwarding_does_not_redirect_bootstrap(self):
        values = {'APP_PORT': '3100', 'DB_HOST': 'db.example.invalid', 'DB_PORT': '6543',
                  'DB_USER': 'reader', 'DB_PASSWORD': 'synthetic-secret',
                  'DB_NAME': 'cloud_booking', 'DB_SSLMODE': 'verify-full',
                  'REDIS_HOST': 'cache.example.invalid', 'REDIS_PORT': '6380',
                  'REDIS_USERNAME': 'cache-reader', 'REDIS_PASSWORD': 'synthetic-cache',
                  'REDIS_DB': '4', 'REDIS_TLS': 'true'}
        services = self.config(values)
        for key, value in values.items():
            service = 'app' if key == 'APP_PORT' else ('mcp-postgres' if key.startswith('DB_') else 'mcp-redis')
            self.assertEqual(services[service]['environment'][key], value)
        for key, value in values.items():
            self.assertEqual(services['app']['environment'][key], value)
        self.assertEqual(services['seed']['environment']['DB_HOST'], 'postgres')
        self.assertEqual(services['seed']['environment']['DB_PORT'], '6543')
        self.assertEqual(services['seed']['environment']['DB_NAME'], 'cloud_booking')
        self.assertEqual(services['seed']['environment']['DB_SSLMODE'], 'disable')
        self.assertIn('@postgres:6543/', services['migrate']['command'][-1])
        self.assertNotIn('db.example.invalid', services['migrate']['command'][-1])
        self.assertEqual(services['postgres']['environment']['POSTGRES_USER'], 'reader')
        self.assertEqual(services['postgres']['environment']['PGPORT'], '6543')
        self.assertEqual(services['postgres']['command'], ['postgres', '-p', '6543'])
        self.assertEqual(services['redis']['command'][-2:], ['--port', '6380'])
        for service, port in [('app', 3100), ('postgres', 6543), ('redis', 6380),
                              ('mcp-postgres', 8081), ('mcp-redis', 8082)]:
            mapping = services[service]['ports'][0]
            self.assertEqual(mapping['published'], str(port))
            self.assertEqual(mapping['target'], 8080 if service.startswith('mcp-') else port)

    def test_mcp_startup_does_not_depend_on_local_bootstrap(self):
        services = self.config({"DB_HOST": "db.example.invalid"})
        for name in ["mcp-postgres", "mcp-redis"]:
            self.assertFalse(services[name].get("depends_on"))

    def test_explicit_empty_postgres_password(self):
        pg = self.config({'DB_PASSWORD': ''})['mcp-postgres']['environment']
        self.assertEqual(pg['DB_PASSWORD'], '')


if __name__ == '__main__':
    unittest.main()

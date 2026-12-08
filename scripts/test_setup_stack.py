import unittest

from setup_stack import startup_commands


def services(pg, redis):
    return {'app': {'environment': {'DB_HOST': pg, 'REDIS_HOST': redis}}}


class StartupTest(unittest.TestCase):
    def test_external_database_never_starts_bootstrap(self):
        for host in ['db.example.invalid', 'localhost', '127.0.0.1', '::1']:
            for redis in ['cache.example.invalid', 'redis']:
                commands = startup_commands(services(host, redis))
                self.assertFalse(any('seed' in c or 'migrate' in c or 'postgres' in c
                                     for c in commands))
                self.assertIn('--no-deps', commands[-1])
                self.assertEqual(any(c[-1] == 'redis' for c in commands), redis == 'redis')

    def test_local_database_bootstraps_before_api(self):
        commands = startup_commands(services('postgres', 'redis'))
        self.assertEqual(commands[0][-1], 'seed')
        self.assertNotIn('--no-deps', commands[0])
        self.assertEqual(commands[-1][-3:], ['app', 'mcp-postgres', 'mcp-redis'])

    def test_local_postgres_external_redis_stays_independent(self):
        commands = startup_commands(services('postgres', 'cache.example.invalid'))
        self.assertEqual(len(commands), 2)
        self.assertEqual(commands[0][-1], 'seed')


if __name__ == '__main__':
    unittest.main()

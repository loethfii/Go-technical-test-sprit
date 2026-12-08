import json
from types import SimpleNamespace
import unittest
from unittest.mock import patch

from local_migration_status import main


class LocalMigrationStatusTest(unittest.TestCase):
    def test_uses_rendered_local_url_without_shell_interpolation(self):
        url = 'postgres://reader:synthetic$(literal)@postgres:6543/booking?sslmode=disable'
        command = ['migrate', 'apply', '--dir', 'file:///migrations', '--url', url]
        rendered = {'services': {'migrate': {'command': command}}}
        with patch('local_migration_status.subprocess.run') as run, patch('builtins.print'):
            run.side_effect = [SimpleNamespace(returncode=0, stdout=json.dumps(rendered)),
                               SimpleNamespace(returncode=0, stdout='status ok')]
            main()
            self.assertEqual(run.call_args.args[0], ['docker', 'compose', 'run', '--rm',
                             '--no-deps', 'migrate', 'migrate', 'status', '--dir',
                             'file:///migrations', '--url', url])
            self.assertNotIn('shell', run.call_args.kwargs)

    def test_failure_withholds_provider_output(self):
        with patch('local_migration_status.subprocess.run') as run:
            run.return_value = SimpleNamespace(returncode=1, stderr='synthetic-secret')
            with self.assertRaises(SystemExit) as error:
                main()
            self.assertNotIn('synthetic-secret', str(error.exception))


if __name__ == '__main__':
    unittest.main()

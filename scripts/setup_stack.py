#!/usr/bin/env python3
"""Start configured API/MCP backends without bootstrapping external PostgreSQL."""
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


def startup_commands(services):
    postgres_local = services['app']['environment']['DB_HOST'] == 'postgres'
    redis_local = services['app']['environment']['REDIS_HOST'] == 'redis'
    commands = []
    if postgres_local:
        # Only the Compose postgres hostname opts into automatic migration/seeding.
        commands.append(['up', '-d', '--build', '--wait', 'seed'])
    if redis_local:
        commands.append(['up', '-d', '--wait', 'redis'])
    # API's local seed dependency must not run when the database is external.
    commands.append(['up', '-d', '--build', '--no-deps', '--wait',
                     'app', 'mcp-postgres', 'mcp-redis'])
    return commands


def main():
    result = subprocess.run(['docker', 'compose', 'config', '--format', 'json'],
                            cwd=ROOT, capture_output=True, text=True)
    if result.returncode:
        sys.exit('Cannot read Compose configuration; details withheld to protect credentials.')
    services = json.loads(result.stdout)['services']
    local = services['app']['environment']['DB_HOST'] == 'postgres'
    print('Setup: local PostgreSQL bootstrap.' if local else
          'Setup: external PostgreSQL; skipping local migration/seed.', flush=True)
    for args in startup_commands(services):
        subprocess.run(['docker', 'compose', *args], cwd=ROOT, check=True)


if __name__ == '__main__':
    main()

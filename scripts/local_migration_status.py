#!/usr/bin/env python3
"""Run Atlas status with the local migration service's effective configuration."""
import json
import subprocess
import sys
from pathlib import Path


def main():
    root = Path(__file__).resolve().parents[1]
    config = subprocess.run(['docker', 'compose', 'config', '--format', 'json'],
                            cwd=root, capture_output=True, text=True)
    if config.returncode:
        sys.exit('Cannot read Compose migration configuration; details withheld.')
    args = json.loads(config.stdout)['services']['migrate']['command']
    # Read the rendered URL from Compose instead of interpolating credentials into shell code.
    args[1] = 'status'
    result = subprocess.run(['docker', 'compose', 'run', '--rm', '--no-deps',
                             'migrate', *args], cwd=root, capture_output=True, text=True)
    if result.returncode:
        sys.exit('Local migration status failed; check local database availability/configuration. Details withheld to protect credentials.')
    print(result.stdout, end='')


if __name__ == '__main__':
    main()

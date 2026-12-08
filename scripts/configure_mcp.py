#!/usr/bin/env python3
"""Merge local MCP endpoints into project client configs; never change global settings."""
import argparse
import json
from pathlib import Path
import re
import shutil
import subprocess
import tomllib

BEGIN = '# BEGIN managed local database MCP'
END = '# END managed local database MCP'


def configure(root, postgres_port=8081, redis_port=8082):
    if not all(1 <= p <= 65535 for p in (postgres_port, redis_port)) or postgres_port == redis_port:
        raise ValueError('MCP ports must be distinct values between 1 and 65535')
    urls = {'local_postgres': f'http://127.0.0.1:{postgres_port}/mcp',
            'local_redis': f'http://127.0.0.1:{redis_port}/mcp'}
    files = {}
    codex = root / '.codex/config.toml'
    existing = codex.read_text() if codex.exists() else ''
    parsed = tomllib.loads(existing)
    managed = BEGIN in existing and END in existing
    if not managed and set(urls) & set(parsed.get('mcp_servers', {})):
        raise ValueError('Existing local MCP Codex entries are not managed by this script; merge them manually first')
    block = BEGIN + '\n' + '\n'.join(
        f'[mcp_servers.{name}]\nurl = {json.dumps(url)}\nstartup_timeout_sec = 20\ntool_timeout_sec = 15\n'
        for name, url in urls.items()) + END + '\n'
    if managed:
        rendered = re.sub(re.escape(BEGIN) + r'.*?' + re.escape(END) + r'\n?', lambda _: block, existing, flags=re.S)
    else:
        rendered = existing.rstrip() + ('\n\n' if existing.strip() else '') + block
    tomllib.loads(rendered)
    files[codex] = rendered
    for name, key, transport in [('.mcp.json', 'mcpServers', 'claude'),
                                 ('.vscode/mcp.json', 'servers', 'vscode'),
                                 ('.agents/mcp_config.json', 'mcpServers', 'antigravity')]:
        path = root / name
        data = json.loads(path.read_text()) if path.exists() else {}
        servers = data.setdefault(key, {})
        for server, url in urls.items():
            expected = {'serverUrl': url} if transport == 'antigravity' else {'type': 'http', 'url': url}
            old = servers.get(server)
            if old and (old.get('command') or any(k not in expected for k in old)):
                raise ValueError(f'{name}: refusing to replace customized {server}; merge it manually')
            servers[server] = expected
        files[path] = json.dumps(data, indent=2) + '\n'
    # Render/validate everything before writes. Keep unrelated server definitions and settings.
    for path, content in files.items():
        path.parent.mkdir(parents=True, exist_ok=True)
        if not path.exists() or path.read_text() != content:
            path.write_text(content)
    return urls


def register_codex(urls):
    binary = shutil.which('codex')
    if not binary:
        print('Codex CLI not found; use the generated project profiles in your AI client.')
        return
    result = subprocess.run([binary, 'mcp', 'list', '--json'], capture_output=True, text=True)
    if result.returncode:
        raise ValueError('Cannot inspect existing Codex MCP entries; no global entries changed')
    existing = {item['name']: item for item in json.loads(result.stdout)}
    for name, url in urls.items():
        if name in existing and existing[name].get('transport', {}).get('url') != url:
            raise ValueError(f'Codex already has a different {name}; refusing to replace it')
    for name, url in urls.items():
        if name in existing:
            continue
        result = subprocess.run([binary, 'mcp', 'add', name, '--url', url], capture_output=True, text=True)
        if result.returncode:
            raise ValueError(f'Codex could not register {name}; check config permissions')
        print(f'Registered {name} in Codex user configuration; unrelated servers preserved.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--register-codex', action='store_true', help='Register missing local endpoints in Codex user config if its CLI is installed')
    parser.add_argument('--root', type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument('--postgres-port', type=int, default=8081)
    parser.add_argument('--redis-port', type=int, default=8082)
    args = parser.parse_args()
    try:
        urls = configure(args.root, args.postgres_port, args.redis_port)
        if args.register_codex:
            register_codex(urls)
    except (OSError, ValueError) as exc:
        parser.exit(1, f'MCP project configuration failed: {exc}\n')
    print('Project MCP configurations ready: ' + ', '.join(urls))
    print('Clients may require project trust/approval and a reload or a new session to load the tools.')


if __name__ == '__main__':
    main()

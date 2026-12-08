#!/usr/bin/env python3
"""Check local Markdown links and, optionally, documentation in a Git diff."""
import argparse
from pathlib import Path
import re
import subprocess
import sys
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parent.parent


def git(*args):
    return subprocess.check_output(['git', *args], cwd=ROOT, stderr=subprocess.PIPE).decode()


def check_links():
    errors = []
    documents = [*ROOT.glob('*.md'), *ROOT.glob('docs/**/*.md'),
                 *ROOT.glob('.github/**/*.md'), *ROOT.glob('.agent/rules/*.md')]
    for document in documents:
        # Inline Markdown links to files; headings and external URLs are excluded.
        for target in re.findall(r'\[[^\]]*\]\(([^)]+)\)', document.read_text()):
            target = target.strip().strip('<>')
            url = urlsplit(target)
            if url.scheme or url.netloc or not url.path:
                continue
            path = document.parent / unquote(url.path)
            if not path.exists():
                errors.append(f'{document.relative_to(ROOT)}: missing link target {target}')
    return errors


def check_changes(base):
    # Resolve user input as a commit, not as a Git command option.
    commit = git('rev-parse', '--verify', '--end-of-options', base + '^{commit}').strip()
    paths = set(git('diff', '--name-only', '-z', commit, '--').split('\0'))
    paths.update(git('ls-files', '--others', '--exclude-standard', '-z').split('\0'))
    paths.discard('')
    if not paths:
        return []
    errors = []
    changelog = 'docs/CHANGELOG.md'
    if changelog not in paths or not (ROOT / changelog).is_file():
        errors.append('Every change must update docs/CHANGELOG.md.')
    if any(not p.startswith('docs/') for p in paths):
        if not any(p.startswith('docs/') and p.endswith('.md') and p != changelog
                   and (ROOT / p).is_file() for p in paths):
            errors.append('Changes outside docs/ must update a topic document in docs/ too.')
    return errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--base', help='Commit before the change; also inspect Git diff and untracked files')
    args = parser.parse_args()
    errors = check_links()
    if args.base:
        try:
            errors += check_changes(args.base)
        except subprocess.CalledProcessError as exc:
            errors.append('Cannot check Git history: ' + exc.stderr.decode().strip())
    for error in errors:
        print(error, file=sys.stderr)
    if errors:
        return 1
    print('Documentation checks passed' + (' (links and change coverage).' if args.base else ' (local links only).'))
    return 0


if __name__ == '__main__':
    sys.exit(main())

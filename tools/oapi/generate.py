#!/usr/bin/env python3
"""Reproduce the embedded OAPI from DSL; --check leaves generated files unchanged."""
import argparse
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--go', default='go')
    parser.add_argument('--goctl', default='goctl')
    parser.add_argument('--check', action='store_true')
    args = parser.parse_args()
    env = {**os.environ, 'GOTOOLCHAIN': 'local'}
    with tempfile.TemporaryDirectory(prefix='secfabric-oapi-') as temporary:
        env['TMPDIR'] = temporary
        subprocess.run([args.goctl, 'api', 'swagger', '--api', 'internal/app/restful/api/oapi.api',
                        '--dir', temporary, '--filename', 'swagger'], cwd=ROOT, env=env, check=True)
        destination = temporary if args.check else str(ROOT / 'internal/oapi')
        subprocess.run([args.go, 'run', './internal/app/restful/cmd/oapigen', '--swagger',
                        str(Path(temporary) / 'swagger.json'), '--out', destination], cwd=ROOT, env=env, check=True)
        if args.check:
            for name in ('openapi.json', 'openapi30.json'):
                if (Path(temporary) / name).read_bytes() != (ROOT / 'internal/oapi' / name).read_bytes():
                    raise SystemExit(f'OAPI generated artifact drift: {name}; run make oapi')
            print('OAPI generation: no drift (DSL → Swagger → OpenAPI 3.0 → 3.1)')

if __name__ == '__main__':
    main()

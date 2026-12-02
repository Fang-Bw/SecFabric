#!/usr/bin/env python3
"""Install the three retired S1 identities with the pre-S1 binary, then upgrade.

The historical checkout is extracted into TMPDIR. Both servers use an owned
random listener; only the historical CLI imports the original package files.
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile

import upgrade

BASELINE = 'dbdaf492ce859bb924205844d0c4ad5d2cbaf758'
RETIRED = (
    'firewall/threatbook-onesig-v2-5-3-d20250710',
    'firewall/threatbook-onesig-v2-5-3-d20260321',
    'ndr/threatbook-tdp-host',
)
SUCCESSORS = {
    'onesig-v2-5-3-d20250710': 'threatbook-onesig-v2-5-3-20250710',
    'onesig-v2-5-3-d20260321': 'threatbook-onesig-v2-5-3-20260321',
    'threatbook-tdp-host': 'threatbook-tdp',
}


def import_originals(binary, source, config, env):
    installed = []
    for relative in RETIRED:
        response = subprocess.check_output(
            [str(binary), 'pkg', 'import', str(source / 'packages' / relative),
             '--config', str(config)], env=env, text=True)
        package = json.loads(response)['package']
        installed.append({key: package[key] for key in ('id', 'name', 'version', 'digest')})
    return installed


def verify_readable(client, installed):
    client.login(upgrade.ADMIN_PASSWORD)
    for item in installed:
        detail = client.request('GET', f"/api/v1/packages/{item['id']}")
        for key in ('name', 'version', 'digest'):
            upgrade.ensure(item[key] == detail[key], f'Original package {key} changed')
        upgrade.ensure(detail['operations'], 'Original operations are unreadable')
        item['visible_operations'] = len(detail['operations'])
        current = upgrade.install_renamed_package(client, item, SUCCESSORS[item['name']])
        item.update(can_upgrade_before_install=True, successor_name=current['name'],
                    successor_version=current['version'])


def exercise(binary, work, env, evidence, report):
    old, commit, toolchain = upgrade.build_baseline(BASELINE, 'go', work, env, evidence)
    report.update(baseline_commit=commit, go_version=toolchain)
    # build_baseline already extracted this exact revision without a checkout.
    source = work / 'baseline-source'
    port = upgrade.free_port()
    origin = f'http://127.0.0.1:{port}'
    config = work / 'config.yaml'
    config.write_text(
        f'Name: s1-upgrade\nHost: 127.0.0.1\nPort: {port}\nDataDir: {work}/data\n'
        'Catalog:\n  AutoInstallBuiltin: false\nSecurity:\n  CookieSecure: false\n'
        'Log:\n  Level: error\n')
    with upgrade.running([str(old), 'serve', '--config', str(config)], env,
                         evidence / 'baseline.log', origin) as client:
        client.login(upgrade.BOOTSTRAP_PASSWORD)
        client.request('POST', '/api/v1/auth/change-password', {
            'currentPassword': upgrade.BOOTSTRAP_PASSWORD,
            'newPassword': upgrade.ADMIN_PASSWORD,
        })
    installed = import_originals(old, source, config, env)
    database = work / 'data/secfabric.db'
    before = upgrade.package_snapshot(database)
    with upgrade.running([str(binary), 'serve', '--config', str(config)], env,
                         evidence / 'current.log', origin) as client:
        verify_readable(client, installed)
    upgrade.validate_preserved(before, upgrade.package_snapshot(database))
    report.update(status='passed', original_packages_unchanged=True, packages=installed)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', type=Path, default=upgrade.ROOT / 'bin/secfabric')
    parser.add_argument('--evidence', type=Path,
                        default=upgrade.ROOT / '.cache/s1-threatbook/upgrade-identities-final')
    args = parser.parse_args()
    binary, evidence = args.binary.resolve(), args.evidence.resolve()
    evidence.relative_to(upgrade.ROOT)
    evidence.mkdir(parents=True, exist_ok=True)
    env = {key: value for key, value in os.environ.items() if not key.startswith('SF_')}
    env.update(GOTOOLCHAIN='local', GOFLAGS='-p=2',
               SF_MASTER_KEY=base64.b64encode(upgrade.FAKE_MASTER_KEY).decode(),
               SF_BOOTSTRAP_ADMIN_PASSWORD=upgrade.BOOTSTRAP_PASSWORD)
    report = {'status': 'failed', 'baseline': BASELINE,
              'current_binary_sha256': hashlib.sha256(binary.read_bytes()).hexdigest()}
    try:
        with tempfile.TemporaryDirectory(prefix='secfabric-s1-threatbook-identities-') as temporary:
            exercise(binary, Path(temporary), env, evidence, report)
    except Exception as error:
        report['error'] = str(error)
        raise
    finally:
        (evidence / 'result.json').write_text(json.dumps(report, indent=2) + '\n')
    print('PASS: all three retired identities remain readable and offer explicit upgrades; original spec/digest unchanged')


if __name__ == '__main__':
    main()

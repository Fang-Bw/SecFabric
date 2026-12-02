"""Checks the S1 review ledger against the published package fields."""
import hashlib
import json
from pathlib import Path
import unittest
from package_history import historical_document

ROOT = Path(__file__).resolve().parents[2]
EVIDENCE = ROOT / 'docs/rounds/batches/s1-threatbook-evidence'


def digest(value):
    return hashlib.sha256(value.encode()).hexdigest()


def pointer(document, path):
    for key in path.lstrip('/').split('/'):
        key = key.replace('~1', '/').replace('~0', '~')
        document = document[int(key)] if isinstance(document, list) else document[key]
    return document


class S1ThreatBookResidualReview(unittest.TestCase):
    def test_operation_map_resolves_merged_aliases(self):
        mapping = json.loads((EVIDENCE / 'operation-map.json').read_text())
        for previous, entry in mapping.items():
            with self.subTest(package=previous):
                root = ROOT / 'packages' / entry['package'] / 'operations'
                current = {operation['id'] for path in root.glob('*.yaml')
                           for operation in json.loads(path.read_text())['operations']}
                self.assertTrue(current)
                self.assertLessEqual(set(entry['operations'].values()), current)
                for alias, canonical in entry.get('mergedAliases', {}).items():
                    self.assertEqual(entry['operations'][alias], canonical)

    def test_every_residual_has_a_verified_disposition(self):
        residual = json.loads((ROOT / 'docs/conversion/r15-residual-fields.json').read_text())
        expected = {(path, item['field'], item['sha256'])
                    for path, items in residual['files'].items() if '/threatbook-' in path
                    for item in items}
        audit_path = EVIDENCE / 'residual-review.json'
        self.assertTrue(audit_path.exists(), 'The complete field review is missing')
        audit = json.loads(audit_path.read_text())
        actual = {(item['file'], item['field'], item['beforeSHA256']) for item in audit}
        self.assertEqual(expected, actual)
        self.assertEqual(len(expected), len(audit), 'Every candidate has exactly one disposition')
        revisions = json.loads((ROOT / 'tools/acceptance/r16a_metadata_revisions.json').read_text())
        current = {(item['file'], item['field']): item for item in revisions}
        self.assertEqual(len(current), len(revisions))
        self.assertEqual(set(current), {(item['targetFile'], item['targetField']) for item in audit
                         if item['targetField'] in ['/metadata/displayName/en', '/metadata/displayName/zh']})
        for item in audit:
            with self.subTest(file=item['file'], field=item['field']):
                self.assertTrue(item['reason'])
                self.assertIn(item['disposition'], ['rewritten', 'provenance', 'wire_fact',
                              'synthetic_fixture', 'comparison_algorithm', 'standard_identity',
                              'removed_source_metadata'])
                if item['disposition'] == 'removed_source_metadata':
                    self.assertTrue(item['field'].startswith('/metadata/source/'))
                    continue
                # The audit hashes describe that published release's fields.
                # Current release bytes and retained members are checked by
                # TestR16c0CatalogHistory, including after a legal patch.
                document = historical_document(ROOT, item['targetFile'])
                value = pointer(document, item['targetField'])
                revision = current.get((item['targetFile'], item['targetField']))
                expected_hash = item['afterSHA256']
                if revision:
                    self.assertEqual(item['afterSHA256'], revision['previousSHA256'])
                    self.assertTrue(revision['reason'])
                    expected_hash = revision['currentSHA256']
                self.assertEqual(expected_hash, digest(value))
                if item['disposition'] == 'rewritten':
                    self.assertNotEqual(item['beforeSHA256'], item['afterSHA256'])
                elif item['disposition'] == 'wire_fact':
                    self.assertTrue(item['field'].endswith('/path'))
                    self.assertEqual(item['beforeSHA256'], item['afterSHA256'])
                elif item['disposition'] == 'synthetic_fixture':
                    self.assertTrue(value.startswith('fake-'))
                elif item['disposition'] == 'provenance':
                    self.assertRegex(value, r'^(flocks|octobus)@[a-f0-9]{40}:')


if __name__ == '__main__':
    unittest.main()

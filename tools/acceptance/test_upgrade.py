"""Regression checks for the historical-state upgrade acceptance harness."""
import importlib.util
import gc
from contextlib import closing
from pathlib import Path
import sqlite3
import tempfile
import unittest


MODULE = Path(__file__).with_name("upgrade.py")
SPEC = importlib.util.spec_from_file_location("upgrade", MODULE) if MODULE.exists() else None
upgrade = importlib.util.module_from_spec(SPEC) if SPEC else None
if SPEC:
    SPEC.loader.exec_module(upgrade)


class UpgradeTests(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(upgrade, "Historical upgrade harness has not been implemented")

    def test_r3_demo_does_not_receive_flags_that_did_not_exist(self):
        command = upgrade.demo_command(Path("old"), Path("config.yaml"), "Flags:\n  -h, --help\n")
        self.assertEqual(["old", "demo", "--config", "config.yaml"], command)
        modern = upgrade.demo_command(Path("old"), Path("config.yaml"), "--fault-device int --data-sources bool")
        self.assertIn("--fault-device=0", modern)
        self.assertNotIn("--data-sources=false", modern)

    def test_probe_http_200_with_failure_cannot_pass(self):
        upgrade.validate_probe({"success": True, "productVersion": "1.0.0"}, 7)
        for result in [{"success": False}, {"success": True, "error": {"code": "SF_PACKAGE_CORRUPT"}}]:
            with self.assertRaises(AssertionError):
                upgrade.validate_probe(result, 7)

    def test_historical_query_auth_does_not_change_health_route(self):
        with upgrade.upstream() as origin:
            result = upgrade.Client(origin).request("GET", "/health?api_key=fake-upgrade-device-password")
        self.assertEqual("1.0.0", result["version"])

    def test_package_snapshot_preserves_exact_bytes_not_only_digest(self):
        with tempfile.TemporaryDirectory(prefix="secfabric-upgrade-test-") as temporary:
            database = Path(temporary) / "metadata.db"
            with sqlite3.connect(database) as conn:
                conn.execute("CREATE TABLE sf_package (name TEXT, version TEXT, digest TEXT, spec TEXT)")
                conn.execute("INSERT INTO sf_package VALUES ('demo-firewall', '1.0.0', 'sha256:fake', '{ }')")
            original = upgrade.package_snapshot(database)
            with sqlite3.connect(database) as conn:
                conn.execute("INSERT INTO sf_package VALUES ('demo-firewall', '1.0.1', 'sha256:new', '{}')")
            upgrade.validate_preserved(original, upgrade.package_snapshot(database))
            with sqlite3.connect(database) as conn:
                conn.execute("UPDATE sf_package SET spec='{}' WHERE version='1.0.0'")
            with self.assertRaises(AssertionError):
                upgrade.validate_preserved(original, upgrade.package_snapshot(database))

    def test_stopped_wal_database_snapshot_creates_no_companions(self):
        with tempfile.TemporaryDirectory(prefix="secfabric-upgrade-test-") as temporary:
            database = Path(temporary) / "metadata.db"
            conn = sqlite3.connect(database)
            try:
                conn.execute("PRAGMA journal_mode=WAL")
                conn.execute("CREATE TABLE sf_package (name TEXT, version TEXT, digest TEXT, spec TEXT)")
                conn.execute("INSERT INTO sf_package VALUES ('demo-firewall', '1.0.0', 'sha256:fake', '{}')")
                conn.commit()
                conn.execute("PRAGMA wal_checkpoint(TRUNCATE)")
            finally:
                conn.close()
            self.assertEqual(["metadata.db"], sorted(path.name for path in Path(temporary).iterdir()))
            self.assertEqual({("demo-firewall", "1.0.0"): ("sha256:fake", "{}")},
                             upgrade.package_snapshot(database))
            self.assertEqual(["metadata.db"], sorted(path.name for path in Path(temporary).iterdir()))

    def test_snapshot_rejects_uncheckpointed_wal_instead_of_ignoring_rows(self):
        with tempfile.TemporaryDirectory(prefix="secfabric-upgrade-test-") as temporary:
            database = Path(temporary) / "metadata.db"
            conn = sqlite3.connect(database)
            try:
                conn.execute("PRAGMA journal_mode=WAL")
                conn.execute("CREATE TABLE sf_package (name TEXT, version TEXT, digest TEXT, spec TEXT)")
                conn.commit()
                with self.assertRaises(AssertionError):
                    upgrade.package_snapshot(database)
            finally:
                conn.close()

    def test_missing_device_or_duplicate_device_cannot_pass(self):
        expected = [{"id": 1}, {"id": 2}]
        upgrade.validate_devices(expected, [{"id": 2}, {"id": 1}], 2)
        for devices, total in [([], 0), ([{"id": 1}], 1), ([{"id": 1}, {"id": 1}], 2), (expected, 3)]:
            with self.assertRaises(AssertionError):
                upgrade.validate_devices(expected, devices, total)

    def test_current_run_probes_every_old_device_before_install_and_switch(self):
        class API:
            def __init__(self, persist=True):
                self.probes, self.installed, self.versions = [], False, {1: "1.0.0", 2: "1.0.0"}
                self.persist = persist

            def request(self, method, path, body=None):
                if path.startswith("/api/v1/devices?"):
                    return {"total": 2, "items": [{"id": i, "packageName": "demo-firewall", "packageVersion": version}
                                                  for i, version in self.versions.items()]}
                if path.endswith("/probe"):
                    self.probes.append(int(path.split("/")[-2]))
                    return {"success": True}
                if path == "/api/v1/catalog/demo-firewall/install":
                    if sorted(self.probes) != [1, 2]:
                        raise AssertionError("The old devices must work before catalog installation")
                    self.installed = True
                    return {"package": {"name": "demo-firewall", "version": "1.0.4"}}
                if path.endswith("/package"):
                    if not self.installed:
                        raise AssertionError("Package switch before installation")
                    device_id = int(path.split("/")[-2])
                    if self.persist:
                        self.versions[device_id] = body["packageVersion"]
                    return {"device": {"id": device_id, "packageVersion": body["packageVersion"]}}
                raise AssertionError("Unexpected acceptance request")

        api = API()
        result = upgrade.exercise_current(api, [{"id": 1}, {"id": 2}])
        self.assertEqual(2, result["probed_before_install"])
        self.assertEqual(2, result["switched_devices"])
        self.assertEqual({1: "1.0.4", 2: "1.0.4"}, api.versions)
        self.assertEqual([1, 2, 1, 2], api.probes)
        with self.assertRaises(AssertionError):
            upgrade.exercise_current(API(persist=False), [{"id": 1}, {"id": 2}])


class LayeredUpgradeOptionTests(unittest.TestCase):
    def test_accepts_explicit_legacy_layered_input(self):
        args = upgrade.parse_args(["--baseline", "46aaa74", "--legacy-package", "/tmp/secfabric-fixture/package"])
        self.assertEqual(Path("/tmp/secfabric-fixture/package"), args.legacy_package)


class RenamedUpgradeTests(unittest.TestCase):
    def client(self, changes=None):
        previous = {"id": 7, "name": "old-firewall", "version": "1.0.8"}
        current = {"id": 8, "name": "new-firewall", "version": "1.0.9"}
        before = dict(name=current["name"], version=current["version"], canUpgrade=True,
                      installed=False, installedVersions=[dict(previous)])
        after = dict(before, canUpgrade=False, installed=True,
                     installedVersions=[dict(previous), dict(current)])
        for (stage, key), value in (changes or {}).items():
            {"before": before, "after": after, "current": current}[stage][key] = value

        class Client:
            installed = False

            def request(self, method, path):
                if method == "POST" and path == "/api/v1/catalog/new-firewall/install":
                    self.installed = True
                    return {"package": current}
                if method == "GET" and path == "/api/v1/catalog/new-firewall":
                    return after if self.installed else before
                raise AssertionError("Unexpected acceptance request")
        return Client(), previous

    def test_renamed_package_is_upgradeable_then_installed_and_preserved(self):
        client, previous = self.client()
        result = upgrade.install_renamed_package(client, previous, "new-firewall")
        self.assertEqual({"id": 8, "name": "new-firewall", "version": "1.0.9"}, result)
        self.assertTrue(client.installed)

    def test_readability_alone_cannot_pass_renamed_upgrade_acceptance(self):
        mutations = [
            (("before", "canUpgrade"), False),
            (("before", "installed"), True),
            (("before", "installedVersions"), []),
            (("before", "installedVersions"), [{"id": 99, "name": "old-firewall", "version": "1.0.8"}]),
            (("current", "name"), "old-firewall"),
            (("current", "version"), "1.0.0"),
            (("after", "canUpgrade"), True),
            (("after", "installed"), False),
            (("after", "installedVersions"), [{"id": 8, "name": "new-firewall", "version": "1.0.9"}]),
        ]
        for key, value in mutations:
            with self.subTest(key=key, value=value):
                client, previous = self.client(changes={key: value})
                with self.assertRaises(AssertionError):
                    upgrade.install_renamed_package(client, previous, "new-firewall")


class DispatchMigrationUpgradeTests(unittest.TestCase):
    def test_dispatch_schema_validation_releases_wal_on_success_and_failure(self):
        was_enabled = gc.isenabled()
        gc.disable()
        try:
            for complete in (True, False):
                with self.subTest(complete=complete), tempfile.TemporaryDirectory(prefix="secfabric-upgrade-wal-") as directory:
                    database = Path(directory) / "metadata.db"
                    with closing(sqlite3.connect(database)) as writer:
                        writer.execute("PRAGMA journal_mode=WAL")
                        for migration in sorted((upgrade.ROOT / "deploy/migrations/sqlite").glob("*.up.sql")):
                            writer.executescript(migration.read_text())
                        if complete:
                            upgrade.validate_dispatch_schema(database)
                        else:
                            writer.execute("DROP INDEX sf_dispatch_record_request_key")
                            with self.assertRaises(AssertionError):
                                upgrade.validate_dispatch_schema(database)
                    self.assertFalse(Path(str(database) + "-wal").exists(),
                                     "Schema validation must release its connection before the server stops")
                    self.assertEqual({}, upgrade.package_snapshot(database))
        finally:
            gc.collect()
            if was_enabled:
                gc.enable()

    def test_dispatch_quota_marker_and_index_are_required(self):
        for missing in ("column", "index"):
            with self.subTest(missing=missing), tempfile.TemporaryDirectory(prefix="secfabric-upgrade-quota-") as directory:
                database = Path(directory) / "metadata.db"
                with closing(sqlite3.connect(database)) as db:
                    for migration in sorted((upgrade.ROOT / "deploy/migrations/sqlite").glob("*.up.sql")):
                        db.executescript(migration.read_text())
                    db.execute("DROP INDEX sf_change_rate_source")
                    if missing == "column":
                        db.execute("ALTER TABLE sf_change DROP COLUMN dispatch_generated")
                with self.assertRaisesRegex(AssertionError, "quota"):
                    upgrade.validate_dispatch_schema(database)

    def test_dispatch_tables_and_recovery_marker_are_required(self):
        with tempfile.TemporaryDirectory(prefix="secfabric-upgrade-schema-") as directory:
            database = Path(directory) / "metadata.db"
            with sqlite3.connect(database) as db:
                db.execute("CREATE TABLE sf_change (id INTEGER PRIMARY KEY)")
            with self.assertRaises(AssertionError):
                upgrade.validate_dispatch_schema(database)
            with sqlite3.connect(database) as db:
                db.execute("ALTER TABLE sf_change ADD dispatch_pending BOOLEAN NOT NULL DEFAULT 0")
                db.execute("ALTER TABLE sf_change ADD dispatch_generated BOOLEAN NOT NULL DEFAULT 0")
                db.execute("CREATE INDEX sf_change_rate_source ON sf_change(dispatch_generated)")
                db.execute("CREATE TABLE sf_dispatch_rule (id INTEGER PRIMARY KEY, config TEXT)")
                db.execute("CREATE TABLE sf_dispatch_record (id INTEGER PRIMARY KEY, rule_id INTEGER, dedup_key TEXT, created_at TEXT)")
                db.execute("CREATE INDEX sf_dispatch_record_dedup_time ON sf_dispatch_record(rule_id, dedup_key, created_at)")
            with self.assertRaises(AssertionError):
                upgrade.validate_dispatch_schema(database)
            with sqlite3.connect(database) as db:
                db.execute("CREATE INDEX sf_change_dispatch_pending ON sf_change(dispatch_pending, id)")
                db.execute("ALTER TABLE sf_dispatch_record ADD failure_code TEXT NOT NULL DEFAULT ''")
                db.execute("ALTER TABLE sf_dispatch_record ADD request_key TEXT NOT NULL DEFAULT ''")
                db.execute("CREATE INDEX sf_dispatch_record_request_key ON sf_dispatch_record(request_key)")
            with self.assertRaisesRegex(AssertionError, "enrichment"):
                upgrade.validate_dispatch_schema(database)
            with sqlite3.connect(database) as db:
                db.execute("ALTER TABLE sf_dispatch_record ADD enrichment_method TEXT NOT NULL DEFAULT ''")
            self.assertEqual(["sf_dispatch_rule", "sf_dispatch_record"], upgrade.validate_dispatch_schema(database))


if __name__ == "__main__":
    unittest.main()

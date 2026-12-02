#!/usr/bin/env python3
"""Checks acceptance assertions cannot silently accept incomplete fleets."""
import unittest
import performance


class PerformanceAssertionsTest(unittest.TestCase):
    def test_readback_uses_normalized_capability_target_field(self):
        result = {"summary": {"matched": 1, "ok": 1, "failed": 0, "timeout": 0, "unsupported": 0},
                  "partial": False, "truncated": False,
                  "results": [{"deviceId": 1, "data": {"items": [{"target": "192.0.2.189"}]}}]}
        performance.validate_query(result, [1], "192.0.2.189", True)
        with self.assertRaises(AssertionError):
            performance.validate_query(result, [1], "192.0.2.189", False)
        result["results"][0]["data"]["items"] = []
        performance.validate_query(result, [1], "192.0.2.189", False)

    def test_percentiles_use_nearest_rank(self):
        summary = performance.latency_summary(list(range(1, 21)))
        self.assertEqual(summary["p50_ms"], 10)
        self.assertEqual(summary["p95_ms"], 19)
        self.assertEqual(summary["repetitions"], 20)

    def test_incomplete_duplicate_failed_targets_are_rejected(self):
        good = {"status": "succeeded", "targets": [
            {"deviceId": 1, "status": "succeeded", "error": ""},
            {"deviceId": 2, "status": "succeeded", "error": ""}]}
        performance.validate_targets(good, [1, 2], "succeeded")
        for targets in [good["targets"][:1], [good["targets"][0]] * 2,
                        [{"deviceId": 1, "status": "failed"}, good["targets"][1]]]:
            with self.assertRaises(AssertionError):
                performance.validate_targets({"status": "succeeded", "targets": targets}, [1, 2], "succeeded")

    def test_sqlite_busy_and_lease_conflicts_fail_smoke(self):
        performance.validate_log("server started; operation succeeded")
        for text in ["SQLITE_BUSY", "database is locked", "lease conflict", "SF_CHANGE_BUSY"]:
            with self.assertRaises(AssertionError):
                performance.validate_log(text)


if __name__ == "__main__":
    unittest.main()

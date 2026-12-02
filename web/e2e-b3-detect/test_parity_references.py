"""Published R13h evidence must retain real reference calls for restored cases."""

import json
from pathlib import Path
import unittest


ROOT = Path(__file__).resolve().parents[2]


class RestoredReferenceEvidenceTest(unittest.TestCase):
    def assert_recorded(self, package, count, minimum_requests):
        report = json.loads((ROOT / "packages" / package / "tests/parity/report.json").read_text())
        self.assertTrue(report["referenceUnchanged"])
        self.assertEqual(count, len(report["cases"]))
        for case in report["cases"]:
            with self.subTest(operation=case["operation"]):
                requests = case.get("reference", {}).get("requests", [])
                self.assertGreaterEqual(len(requests), minimum_requests)
                self.assertNotIn(case["status"], ("error", "unavailable"))

    def test_custom_endpoint_cases_reach_the_recorder(self):
        self.assert_recorded("ndr/qianxin-skyeye-v3-0-14-0", 4, 1)
        self.assert_recorded("siem/tophant-xsiem", 5, 2)

    def test_answer_authenticated_cases_use_the_login_session(self):
        package = "ndr/chaitin-answer-platform-v25-05-001"
        self.assert_recorded(package, 15, 1)
        report = json.loads((ROOT / "packages" / package / "tests/parity/report.json").read_text())
        for case in report["cases"]:
            if case["operation"] != "login":
                with self.subTest(operation=case["operation"]):
                    self.assertGreaterEqual(len(case.get("reference", {}).get("requests", [])), 2)

    def test_cloudlock_dependency_repair_preserves_actual_calls(self):
        self.assert_recorded("hids/qianxin-cloudlock-v8-0-8", 1, 1)


if __name__ == "__main__":
    unittest.main()

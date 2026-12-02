import { expect, it } from "vitest";
import { durationLabel, durationSeconds } from "./duration";
import i18n from "./i18n";
it("R7-review renders all Go duration units without dropping subsecond TTLs", async () => {
  await i18n.changeLanguage("en");
  expect(durationSeconds("500ms")).toBe(0.5);
  expect(durationSeconds("250us")).toBe(0.00025);
  expect(durationSeconds("250µs")).toBe(0.00025);
  expect(durationSeconds("1h30m0.5s")).toBe(5400.5);
  expect(durationLabel(0.5, i18n.t.bind(i18n))).toBe("0.5 seconds");
  expect(durationLabel(3600, i18n.t.bind(i18n))).toBe("1 hour");
  await i18n.changeLanguage("zh-CN");
  expect(durationLabel(1800, i18n.t.bind(i18n))).toBe("30 分钟");
});

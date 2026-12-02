import { expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import i18n from "../lib/i18n";
import "./i18n";
import { Reference } from "./drawers";
import { timeName } from "./query-controls";
import type { DataKind, DataField } from "./types";
it("R10 syntax reference covers types across the dictionary, not only the selected kind", () => {
  void i18n.changeLanguage("en");
  const makeField = (
    key: string,
    type: string,
    operators: string[],
  ): DataField => ({
    key,
    type,
    operators,
    title: { en: key },
    tier: "core",
    facet: true,
    default_column: false,
  });
  const event = {
    key: "event",
    title: { en: "Event" },
    fields: [makeField("pname", "STRING", ["eq"])],
    data_types: [],
    reserved: false,
  } as DataKind;
  const other = {
    key: "intel",
    title: { en: "Intel" },
    fields: [
      makeField("tags", "ARRAY", ["array_has"]),
      makeField("exploitable", "BOOL", ["eq"]),
    ],
    data_types: [],
    reserved: false,
  } as DataKind;
  render(
    <Reference
      kind={event}
      kinds={[event, other]}
      mode="syntaxHelp"
      onClose={() => {}}
    />,
  );
  expect(
    screen.getByRole("heading", { name: "ARRAY" }),
  ).toBeVisible();
  expect(
    screen.getByRole("heading", { name: "BOOL" }),
  ).toBeVisible();
  expect(screen.getByText(/array_has.*c2/)).toBeVisible();
});
it("R10 absolute query names use local time without machine timestamp precision", () => {
  const value = timeName(
    {
      kind: "event",
      time: {
        earliest: "2026-10-06T08:20:00.000Z",
        latest: "2026-10-06T09:20:00.000Z",
      },
    },
    (key) => key,
    "en",
  );
  expect(value).not.toContain(".000Z");
  expect(value).toContain("2026");
});

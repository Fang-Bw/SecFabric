import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import i18n from "../lib/i18n";
import "./i18n";
import { createTab } from "./model";
import { QuerySelectors } from "./query-controls";
import type { DataKind } from "./types";

const kinds: DataKind[] = [
  { key: "event", title: { en: "Event" }, reserved: false, data_types: [{ key: "process", title: { en: "Process" } }], fields: [] },
  { key: "alert", title: { en: "Alert" }, reserved: false, data_types: [{ key: "malware", title: { en: "Malware" } }, { key: "c2", title: { en: "C2" } }], fields: [] },
];
function Harness() {
  const [tab, setTab] = useState(() => createTab({ kind: "event", dataTypes: ["process"] }));
  return <QuerySelectors tab={tab} kinds={kinds} sources={[]} limited={false} onChange={setTab} />;
}
it("R12e resets to all subtypes on each manual kind change and keeps explicit subtype choices", async () => {
  await i18n.changeLanguage("en");
  render(<Harness />);
  const user = userEvent.setup();
  await user.selectOptions(screen.getByLabelText("Kind"), "alert");
  expect(screen.getByLabelText("Subtype")).toHaveValue("");
  await user.selectOptions(screen.getByLabelText("Subtype"), "c2");
  expect(screen.getByLabelText("Subtype")).toHaveValue("c2");
  await user.selectOptions(screen.getByLabelText("Kind"), "event");
  expect(screen.getByLabelText("Subtype")).toHaveValue("");
});

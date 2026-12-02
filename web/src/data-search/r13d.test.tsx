import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import i18n from "../lib/i18n";
import "./i18n";
import { createTab, tabSpec } from "./model";
import { QuerySelectors } from "./query-controls";
import { SourceBar, SourceDetail } from "./results";
import type { DataKind, Source } from "./types";

it("state queries retain saved windows and add explicit vendor time filters", async () => {
  await i18n.changeLanguage("en");
  const changed = vi.fn();
  const kinds = [{ key: "risk", title: { en: "Risk" }, time_semantics: "state", reserved: false, data_types: [], fields: [] }] as DataKind[];
  function Harness() {
    const [tab, setTab] = useState(() => createTab({kind:"risk",time:{earliest:"2020-01-01T00:00:00Z", latest:"2020-01-02T00:00:00Z"}}));
    return <QuerySelectors tab={tab} kinds={kinds} sources={[]} limited={false} onChange={t=>{setTab(t);changed(tabSpec(t));}} />;
  }
  render(<Harness />);
  expect(screen.getByText("Current state (collection time)")).toBeVisible();
  expect(screen.queryByRole("option",{name:"Last 1 hour"})).not.toBeInTheDocument();
  const user = userEvent.setup();
  await user.click(screen.getByRole("button",{name:"Filter discovery time"}));
  await user.selectOptions(screen.getByLabelText("Field"), "last_seen");
  await user.type(screen.getByLabelText("From"), "2026-01-01T00:00");
  await user.type(screen.getByLabelText("To"), "2026-02-01T00:00");
  await user.click(screen.getByRole("button",{name:"Confirm"}));
  const spec = changed.mock.lastCall?.[0];
  expect(spec.time.earliest).toBe("2020-01-01T00:00:00Z");
  expect(JSON.stringify(spec.filter)).toContain('"field":"last_seen"');
  expect(JSON.stringify(spec.filter)).toContain('"op":"between"');
});

it.each(["en", "zh-CN"])("source cards and details distinguish device conditions in %s", async language => {
  await i18n.changeLanguage(language);
  const source: Source = {deviceId:1,deviceName:"Fixture",dataset:"baseline",status:"unconfigured",errorCode:"SF_DATA_UNCONFIGURED",requiredConfig:["baseline_task_id"],pushed:[],local:{},timePushed:false,fetched:0,matched:0,truncated:false,latencyMs:0,mappingErrors:0,errors:[]} as Source;
  render(<><SourceBar sources={[source]} onDetail={()=>{}} /><SourceDetail source={[source]} onClose={()=>{}} /></>);
  expect(screen.getAllByText(language==="en"?"Not configured":"未配置").length).toBeGreaterThan(0);
  expect(screen.getAllByText(/baseline_task_id/).length).toBeGreaterThan(1);
  expect(screen.queryByText("queryErrors.SF_DATA_UNCONFIGURED")).not.toBeInTheDocument();
});

import { beforeEach, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import "../lib/i18n";
import "./i18n";
import i18n from "i18next";
import { FilterEditor, SearchInput, FilterChips } from "./filters";
import type { DataField } from "./types";
const fields: DataField[] = [
  {
    key: "host_ip",
    title: { en: "Host IP", zh: "主机IP" },
    type: "IP",
    tier: "common",
    operators: ["eq", "cidr", "exists"],
    facet: true,
    default_column: true,
  },
  {
    key: "severity",
    title: { en: "Severity", zh: "等级" },
    type: "NUMBER",
    tier: "common",
    operators: ["eq", "between"],
    enum: [{ value: 3, title: { en: "High", zh: "高危" } }],
    facet: true,
    default_column: true,
  },
];
beforeEach(() => {
  void i18n.changeLanguage("en");
  vi.restoreAllMocks();
});
it("R10 filter dialog disables conditions until a field is chosen and changes inputs by operator", async () => {
  const user = userEvent.setup(),
    save = vi.fn();
  render(<FilterEditor fields={fields} onSave={save} onClose={() => {}} />);
  expect(screen.getByLabelText("Operator")).toBeDisabled();
  await user.click(screen.getByRole("option", { name: /host_ip/ }));
  await user.selectOptions(screen.getByLabelText("Operator"), "cidr");
  await user.type(
    screen.getByRole("textbox", { name: "Add value" }),
    "bad/99{Enter}",
  );
  await user.click(screen.getByRole("button", { name: "Confirm" }));
  expect(screen.getByRole("alert")).toHaveTextContent("valid");
  expect(save).not.toHaveBeenCalled();
  await user.click(screen.getByRole("button", { name: "Remove bad/99" }));
  await user.type(
    screen.getByRole("textbox", { name: "Add value" }),
    "10.0.0.0/8{Enter}",
  );
  await user.click(screen.getByRole("button", { name: "Confirm" }));
  expect(save).toHaveBeenCalledWith({
    field: "host_ip",
    op: "cidr",
    value: ["10.0.0.0/8"],
  });
});
it("R10 enum and range values remain typed; groups support OR", async () => {
  const user = userEvent.setup(),
    save = vi.fn();
  render(<FilterEditor fields={fields} onSave={save} onClose={() => {}} />);
  await user.click(screen.getByRole("option", { name: /severity/ }));
  await user.selectOptions(screen.getByLabelText("Value"), "3");
  await user.click(screen.getByRole("button", { name: "Add to group" }));
  await user.selectOptions(screen.getByLabelText("Group logic"), "or");
  await user.click(screen.getByRole("option", { name: /severity/ }));
  await user.selectOptions(screen.getByLabelText("Operator"), "between");
  expect(screen.getByLabelText("From")).toBeVisible();
  await user.type(screen.getByLabelText("From"), "1");
  await user.type(screen.getByLabelText("To"), "4");
  await user.click(screen.getByRole("button", { name: "Confirm" }));
  expect(save.mock.calls[0][0].logic).toBe("or");
  expect(save.mock.calls[0][0].children).toHaveLength(2);
});
it("R10 search bar synchronizes parse and chips while retaining OR conditions", async () => {
  const group = {
    logic: "or" as const,
    children: [{ field: "host_ip", op: "eq", value: "10.0.0.1" }],
  };
  const changed = vi.fn();
  vi.stubGlobal(
    "fetch",
    vi.fn(async (_url, options) => {
      const body = JSON.parse(options.body);
      return new Response(
        JSON.stringify(
          body.q !== undefined
            ? {
                filter: { field: "host_ip", op: "eq", value: "10.0.0.2" },
                q: body.q,
                representable: true,
                diagnostics: [],
              }
            : {
                filter: body.filter,
                q: "",
                representable: true,
                diagnostics: [],
              },
        ),
      );
    }),
  );
  const user = userEvent.setup();
  render(
    <SearchInput
      kind="event"
      chips={[{ node: group, enabled: true }]}
      onChange={changed}
      onValid={() => {}}
    />,
  );
  expect(
    screen.getByText("Includes condition groups; edit them in filters."),
  ).toBeVisible();
  await user.type(
    screen.getByRole("textbox", { name: "Search expression" }),
    "host_ip=10.0.0.2",
  );
  await waitFor(() => expect(changed).toHaveBeenCalled());
  expect(changed.mock.calls.at(-1)?.[0]).toEqual([
    { node: group, enabled: true },
    { node: { field: "host_ip", op: "eq", value: "10.0.0.2" }, enabled: true },
  ]);
});
it("R10 chips show mixed pushdown and local filtering with disable/edit/delete controls", () => {
  render(
    <FilterChips
      fields={fields}
      chips={[
        {
          node: { field: "host_ip", op: "eq", value: "10.0.0.1" },
          enabled: true,
        },
      ]}
      sources={[]}
      onChange={() => {}}
      onEdit={() => {}}
    />,
  );
  expect(screen.getByText("Local")).toHaveAttribute(
    "title",
    "Only filters fetched data; results may be incomplete.",
  );
  expect(screen.getByRole("button", { name: /Edit/ })).toBeVisible();
  expect(screen.getByRole("checkbox")).toBeChecked();
});
it("R10 editing an absolute TIME filter keeps its visible local input and instant", async () => {
  const instant = "2026-10-06T08:20:00Z";
  const date = new Date(instant);
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16);
  const save = vi.fn();
  render(
    <FilterEditor
      fields={[
        { ...fields[0], key: "event_time", type: "TIME", operators: ["gte"] },
      ]}
      initial={{ field: "event_time", op: "gte", value: instant }}
      onSave={save}
      onClose={() => {}}
    />,
  );
  expect(screen.getByLabelText("Value")).toHaveValue(local);
  await userEvent.click(screen.getByRole("button", { name: "Confirm" }));
  expect(save).toHaveBeenCalledWith({
    field: "event_time",
    op: "gte",
    value: "2026-10-06T08:20:00.000Z",
  });
});

it('R20 integer rule filters use numeric controls and submit exact range values', async () => {
  const save = vi.fn();
  const integer = { ...fields[1], key: 'rule_seq', title: { en: 'Rule sequence' }, type: 'INT', enum: undefined };
  render(<FilterEditor fields={[integer]} onSave={save} onClose={() => {}} />);
  await userEvent.click(screen.getByRole('option', { name: /rule_seq/ }));
  expect(screen.getByRole('spinbutton', { name: 'Value' })).toBeVisible();
  await userEvent.selectOptions(screen.getByLabelText('Operator'), 'between');
  await userEvent.type(screen.getByRole('spinbutton', { name: 'From' }), '2');
  await userEvent.type(screen.getByRole('spinbutton', { name: 'To' }), '10');
  await userEvent.click(screen.getByRole('button', { name: 'Confirm' }));
  expect(save).toHaveBeenCalledWith({ field: 'rule_seq', op: 'between', value: [2, 10] });
});

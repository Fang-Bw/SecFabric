import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { SchemaFields } from "../components/schema-form";
import i18n from "../lib/i18n";
it("R7-8 credential form respects declaration order and bilingual titles", async () => {
  const schema = {
    type: "object",
    "x-sf-order": ["base_url", "username", "password"],
    properties: {
      base_url: {
        type: "string",
        "x-sf-title": { zh: "设备地址", en: "Device URL" },
      },
      password: {
        type: "string",
        "x-sf-secret": true,
        "x-sf-title": { zh: "密码", en: "Password" },
      },
      username: {
        type: "string",
        "x-sf-title": { zh: "用户名", en: "Username" },
      },
    },
  };
  await i18n.changeLanguage("zh-CN");
  const view = render(
    <SchemaFields schema={schema} value={{}} onChange={() => {}} />,
  );
  expect(
    Array.from(view.container.querySelectorAll("label")).map(
      (e) => e.textContent,
    ),
  ).toEqual(["设备地址", "用户名", "密码"]);
  expect(screen.getByLabelText("密码")).toHaveAttribute("type", "password");
  view.unmount();
  await i18n.changeLanguage("en");
  const english = render(
    <SchemaFields schema={schema} value={{}} onChange={() => {}} />,
  );
  expect(
    Array.from(english.container.querySelectorAll("label")).map(
      (e) => e.textContent,
    ),
  ).toEqual(["Device URL", "Username", "Password"]);
});

import { useTranslation } from "react-i18next";
import type { Capability, Device } from "../lib/resources";
import { Button } from "./ui/button";
import { HealthBadge, Labels } from "./resource-widgets";

export type SelectableDevice = Pick<Device, "id" | "name" | "labels"> & Partial<Pick<Device, "enabled" | "healthStatus">> & { vendor?: string };

export function DeviceSelector({
  devices,
  capability,
  value,
  onChange,
  mutation = false,
}: {
  devices: SelectableDevice[];
  capability: Pick<Capability, "devices">;
  value: number[];
  onChange: (ids: number[]) => void;
  mutation?: boolean;
}) {
  const { t } = useTranslation();
  const supports = (device: SelectableDevice) =>
    capability.devices?.includes(device.name) ?? false;
  const selectable = (device: SelectableDevice) =>
    !mutation ||
    (device.enabled && device.healthStatus !== "down" && supports(device));
  const selectAll = () =>
    onChange(
      Array.from(
        new Set([...value, ...devices.filter(selectable).map((d) => d.id)]),
      ),
    );
  return (
    <fieldset className="device-selector">
      <legend>{t("query.explicit")}</legend>
      <div className="device-selector-toolbar">
        <span className="hint" aria-live="polite">
          {t("selection.count", { count: value.length })}
        </span>
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={selectAll}
          disabled={!devices.some(selectable)}
        >
          {t("selection.all")}
        </Button>
        <Button
          type="button"
          size="sm"
          variant="ghost"
          onClick={() => onChange([])}
          disabled={!value.length}
        >
          {t("selection.clear")}
        </Button>
      </div>
      <div className="device-selector-options">
        {devices.map((device) => (
          <label className="device-selector-option" key={device.id}>
            <input
              type="checkbox"
              aria-label={t("selection.select", { name: device.name })}
              checked={value.includes(device.id)}
              disabled={!selectable(device)}
              onChange={(e) =>
                onChange(
                  e.target.checked
                    ? [...value, device.id]
                    : value.filter((id) => id !== device.id),
                )
              }
            />
            <span className="device-selector-name">
              <strong>{device.name}</strong>
              {device.vendor && <span className="hint">{device.vendor}</span>}
              <Labels value={device.labels} />
            </span>
            <span className="device-selector-status">
              {device.healthStatus && <HealthBadge status={device.healthStatus} />}
              <span className="hint">
                {t(
                  supports(device)
                    ? "selection.supported"
                    : "support.unsupportedReason",
                )}
              </span>
              {device.enabled === false && (
                <span className="hint">{t("governance.disabled")}</span>
              )}
            </span>
          </label>
        ))}
      </div>
      {!devices.length && <p className="muted">{t("selection.empty")}</p>}
      {!mutation && <p className="hint">{t("query.devicesHelp")}</p>}
    </fieldset>
  );
}

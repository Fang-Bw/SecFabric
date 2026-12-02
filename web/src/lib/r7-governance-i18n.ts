const messages: Record<string, [string, string]> = {
  "errors.SF_VERIFY_FAILED": [
    "Device verification failed.",
    "设备执行结果校验失败。",
  ],
  "errors.SF_ROLLBACK_FAILED": ["Device rollback failed.", "设备回滚失败。"],
  "governance.automaticRecovery": ["Automatic recovery", "自动回滚恢复"],
  "common.stepNext": ["Next", "下一步"],
  "common.stepPrevious": ["Previous", "上一步"],
  "selection.select": ["Select {{name}}", "选择 {{name}}"],
  "selection.all": ["Select all matching", "全选当前匹配"],
  "selection.clear": ["Clear selection", "清空选择"],
  "selection.supported": ["Supports capability", "支持该能力"],
  "selection.unsupported": ["Unsupported capability", "不支持该能力"],
  "selection.required": [
    "Select at least one available device to continue.",
    "请至少显式选择一台可用设备后继续。",
  ],
  "selection.count": [
    "{{count}} device(s) selected",
    "已选择 {{count}} 台设备",
  ],
  "selection.empty": [
    "No devices match these labels.",
    "没有匹配这些标签的设备。",
  ],
  "query.devicesHelp": [
    "Leave empty to query all matching devices. Selecting devices limits the query to those devices.",
    "未选择设备时查询全部匹配设备；勾选后仅查询已选设备。",
  ],
  "governance.rollbackReason": ["Rollback reason", "回滚原因"],
  "governance.protectionDescription": ["Description", "说明"],
  "governance.rollbackHistory": ["Rollback requests", "回滚记录"],
  "governance.rollbackActor": ["Requested by", "回滚操作者"],
  "governance.rolledBackEarly": ["Rolled back early", "已提前回滚"],
  "governance.systemActor": ["System", "系统"],
  "governance.durationDay": ["{{count}} day", "{{count}} 天"],
  "governance.durationDay_other": ["{{count}} days", "{{count}} 天"],
  "governance.durationHour": ["{{count}} hour", "{{count}} 小时"],
  "governance.durationHour_other": ["{{count}} hours", "{{count}} 小时"],
  "governance.durationMinute": ["{{count}} minute", "{{count}} 分钟"],
  "governance.durationMinute_other": ["{{count}} minutes", "{{count}} 分钟"],
  "governance.durationSecond": ["{{count}} second", "{{count}} 秒"],
  "governance.durationSecond_other": ["{{count}} seconds", "{{count}} 秒"],
};
export const r7GovernanceEn = Object.fromEntries(
  Object.entries(messages).map(([k, v]) => [k, v[0]]),
);
export const r7GovernanceZh = Object.fromEntries(
  Object.entries(messages).map(([k, v]) => [k, v[1]]),
);

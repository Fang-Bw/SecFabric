import type { TFunction } from 'i18next'
export const identityEn = {
 'identity.scopeHelp':'Choose all devices or add label keys with one or more allowed values. JSON is available in advanced mode.',
  'identity.initialRoles': 'Initial roles',
  'identity.searchUser': 'Search username',
  'identity.exactUser': 'Enter exact username',
  'identity.activeSessions': 'Active sessions',
  'identity.activeTokens': 'Active API tokens',
  'identity.allDevices': 'All devices',
  'identity.labelKey': 'Label key',
  'identity.labelValues': 'Values (comma separated)',
  'identity.addLabel': 'Add label',
  'identity.advanced': 'Advanced JSON',
  'identity.scopeJson': 'Scope JSON',
  'identity.rules': 'Password requirements',
  'identity.min_length': 'At least {{min}} characters',
  'identity.max_bytes': 'At most {{max}} UTF-8 bytes',
  'identity.username': 'Must not contain your username (case insensitive)',
  'identity.common_password': 'Must not be one of the 1,000 common passwords',
  'identity.admin.name': 'Administrator',
  'identity.admin.description': 'Manage all platform features and permissions.',
  'identity.operator.name': 'Operator',
  'identity.operator.description': 'Query devices and create or roll back governed changes.',
  'identity.approver.name': 'Approver',
  'identity.approver.description': 'Review and approve governed changes.',
  'identity.auditor.name': 'Auditor',
  'identity.auditor.description': 'Read platform resources and audit events.',
  'identity.viewer.name': 'Viewer',
  'identity.viewer.description': 'View devices, packages and changes.',
}
export const identityZh = {
 'identity.scopeHelp':'选择全部设备，或添加标签键及一个或多个允许值；高级模式支持查看和编辑 JSON。',
  'identity.initialRoles': '初始角色',
  'identity.searchUser': '搜索用户名',
  'identity.exactUser': '输入完整用户名',
  'identity.activeSessions': '有效会话',
  'identity.activeTokens': '有效 API Token',
  'identity.allDevices': '全部设备',
  'identity.labelKey': '标签键',
  'identity.labelValues': '标签值（逗号分隔）',
  'identity.addLabel': '添加标签',
  'identity.advanced': '高级 JSON',
  'identity.scopeJson': '范围 JSON',
  'identity.rules': '密码要求',
  'identity.min_length': '至少 {{min}} 个字符',
  'identity.max_bytes': '最多 {{max}} 个 UTF-8 字节',
  'identity.username': '不得包含用户名（不区分大小写）',
  'identity.common_password': '不得使用内置 1000 个常见弱密码',
  'identity.admin.name': '管理员',
  'identity.admin.description': '管理平台全部功能与权限。',
  'identity.operator.name': '操作员',
  'identity.operator.description': '查询设备，发起或回滚受治理的变更。',
  'identity.approver.name': '审批员',
  'identity.approver.description': '审核并批准受治理的变更。',
  'identity.auditor.name': '审计员',
  'identity.auditor.description': '只读查看平台资源与审计事件。',
  'identity.viewer.name': '查看者',
  'identity.viewer.description': '查看设备、能力包与变更。',
}
export function roleText(
  role: {
    name: string
    displayName: string
    description: string
    builtin: boolean
  },
  t: TFunction,
) {
  return role.builtin
    ? {
        name: t(`identity.${role.name}.name`),
        description: t(`identity.${role.name}.description`),
      }
    : { name: role.displayName || role.name, description: role.description }
}

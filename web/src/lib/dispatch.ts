import type { FilterNode, SearchSpec } from '../data-search/types';
import type { JsonObject } from './resources';

export interface DispatchTemplate {
  title: string;
  description: string;
  priority: string;
  priorityField?: string;
  priorityMap: Record<string, string>;
  assignmentGroup: string;
  category: string;
  assignee: string;
}
export interface AssignmentSupport { status: string; requirements: string[] }
export interface AssignmentWarning { deviceId: number; deviceName: string; fields: string[]; requirements: string[]; message: string }
export interface DispatchDevice {
  assignment?: Record<string, Record<string, AssignmentSupport>>;
  id: number;
  name: string;
  vendor: string;
  labels: Record<string, string>;
  capabilities: string[];
  ticketTypes: string[];
}
export interface DispatchRule {
  warnings?: AssignmentWarning[];
  targetDevices?: DispatchDevice[];
  hits24h?: number;
  failures24h?: number;
  id: number;
  name: string;
  enabled: boolean;
  order: number;
  type: 'event' | 'change_approval';
  kind: string;
  filter: FilterNode;
  target: NonNullable<SearchSpec['selector']>;
  cmdb?: SearchSpec['selector'];
  ticketType: string;
  template: DispatchTemplate;
  dedupKeyTemplate: string;
  windowSeconds: number;
  windowLimit: number;
  suppressionSeconds: number;
  continueMatching: boolean;
  createdAt?: string;
  updatedAt?: string;
}
export interface DispatchMatch {
  ruleId: number;
  ruleName: string;
  deviceId: number;
  ticket: JsonObject;
  dedupKey: string;
  result: string;
  changeId: number;
  ticketId: string;
  ticketNumber: string;
  ticketUrl: string;
  enrichmentError: string;
  enrichmentMethod?: string;
  failureCode?: string;
  failureMessage?: string;
  deviceName?: string;
  deviceVendor?: string;
  suppressedCount: number;
}
export interface DispatchRecord extends Omit<DispatchMatch, 'ticket'> {
  eventStatus?: string;
  comment?: string;
  id: number;
  sourceChangeId: number;
  failureCode: string;
  createdAt: string;
}
export interface DispatchResponse { warnings?: AssignmentWarning[]; matches: DispatchMatch[] }

export type DispatchRuleInput = Omit<DispatchRule, 'id' | 'createdAt' | 'updatedAt' | 'targetDevices' | 'hits24h' | 'failures24h' | 'warnings'>;

// The strict REST input is smaller than the response DTO. Keep readonly metadata out.
export function dispatchRuleInput(rule: DispatchRule): DispatchRuleInput {
  return {
    name: rule.name,
    enabled: rule.enabled,
    order: rule.order,
    type: rule.type,
    kind: rule.kind,
    filter: rule.filter,
    target: rule.target,
    cmdb: rule.cmdb,
    ticketType: rule.ticketType,
    template: rule.template,
    dedupKeyTemplate: rule.dedupKeyTemplate,
    windowSeconds: rule.windowSeconds,
    windowLimit: rule.windowLimit,
    suppressionSeconds: rule.suppressionSeconds,
    continueMatching: rule.continueMatching,
  };
}

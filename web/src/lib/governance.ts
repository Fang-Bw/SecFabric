import type { JsonObject } from "./resources";
export interface PlanTarget {
  irreversible?: Record<string,string>;
  deviceId: number;
  deviceName: string;
  packageName: string;
  packageVersion: string;
  risk: string;
  riskReasons?: string[];
  rollbackSteps?: { id: string; operation: string; skipIf?: string }[];
  status: string;
  excluded?: string;
  errorCode?: string;
  message?: string;
  before: unknown;
  steps: { id: string; operation: string; skipIf?: string }[];
}
export interface StepRecord {
  id: string;
  operation: string;
  phase: string;
  startedAt: string;
  finishedAt: string;
  status: string;
  errorCode?: string;
  result?: unknown;
}
export interface ChangeTarget {
  id: number;
  deviceId: number;
  deviceName: string;
  status: string;
  errorCode?: string;
  drift: boolean;
  before: unknown;
  after: unknown;
  output?: JsonObject;
  steps: StepRecord[];
  rollbackSteps: StepRecord[];
  attempts: number;
}
export interface Change {
  rollbacks?: {
    actorKind: string;
    actorName: string;
    at: string;
    reason: string;
    retry: boolean;
  }[];
  ttl?: string;
  targetValues?: { kind: string; value: string }[];
  excludedScope?: number;
  id: number;
  capability: string;
  effect?: string;
  capabilityTitle?: Record<string, string>;
  input: JsonObject;
  reason: string;
  risk: string;
  status: string;
  requesterName: string;
  requesterUserId: number;
  canApprove: boolean;
  approvalsRequired: number;
  approvedBy: string;
  expireAt: string | null;
  createdAt: string;
  updatedAt: string;
  drift: boolean;
  error: string;
  plan: PlanTarget[];
  targets: ChangeTarget[];
  timeline: { status: string; at: string }[];
  approvals: {
    approverId: number;
    approverName?: string;
    decision: string;
    comment: string;
    createdAt: string;
  }[];
  guards: string[];
  dryRun: boolean;
  idempotent: boolean;
}
export interface Guardrails {
  guards: {
    escalatePrefixV4: number;
    rejectPrefixV4: number;
    escalatePrefixV6: number;
    rejectPrefixV6: number;
  };
  maxTTLHours: number;
  dispatchRateLimit: number;
  dispatchRateWindowSeconds: number;
  rateLimit: number;
  rateWindowSeconds: number;
  batchThreshold: number;
  approvalsRequired: number;
  allowSelfApproval: boolean;
  concurrency: number;
}
export interface ProtectedTarget {
  id: number;
  kind: string;
  value: string;
  reason: string;
  createdAt: string;
}
export interface Webhook {
  id: number;
  name: string;
  url: string;
  events: string[];
  secretSet: boolean;
  enabled: boolean;
  createdAt: string;
}
export interface Delivery {
  id: number;
  event: string;
  status: string;
  statusCode: number;
  attempts: number;
  lastError: string;
  createdAt: string;
  updatedAt: string;
  nextAttemptAt: string;
}
export const changeStatuses = [
  "pending_approval",
  "approved",
  "applying",
  "verifying",
  "succeeded",
  "partially_failed",
  "failed",
  "unknown",
  "rejected",
  "canceled",
  "rolling_back",
  "rolled_back",
  "rollback_failed",
];
export const webhookEvents = [
  "created",
  "pending_approval",
  "approved",
  "rejected",
  "succeeded",
  "partially_failed",
  "failed",
  "rolled_back",
  "rollback_failed",
].map((s) => "change." + s);

import { expect } from '@playwright/test';

export type VendorChange = {
  id: number;
  targets: {
    deviceId: number;
    status: string;
    verified: boolean;
    steps: { id: string; operation: string; phase: string; status: string }[];
  }[];
};

export function expectRepeatedVendorBlock(change: VendorChange, f5DeviceId: number, deviceIDs: number[]) {
  expect(change.targets.map(target => target.deviceId).sort((a, b) => a - b)).toEqual([...deviceIDs].sort((a, b) => a - b));
  const f5 = change.targets.filter(target => target.deviceId === f5DeviceId);
  expect(f5).toHaveLength(1);
  for (const target of change.targets) {
    expect(target.status).toBe('succeeded');
    expect(target.verified).toBe(true);
    const steps = target.steps.filter(step => step.phase === 'apply');
    expect(steps.length).toBeGreaterThan(0);
    expect(steps.every(step => ['succeeded', 'skipped'].includes(step.status))).toBe(true);
    if (target.deviceId !== f5DeviceId) expect(steps.at(-1)?.status).toBe('skipped');
  }
  expect(f5[0].steps.filter(step => step.phase === 'apply')).toEqual([
    expect.objectContaining({ id: 'policy', operation: 'policy.list', status: 'succeeded' }),
    expect.objectContaining({ id: 'current', operation: 'exception.list', status: 'succeeded' }),
    expect.objectContaining({ id: 'patch', operation: 'exception.block', status: 'skipped' }),
    expect.objectContaining({ id: 'apply', operation: 'policy.apply', status: 'succeeded' }),
  ]);
}

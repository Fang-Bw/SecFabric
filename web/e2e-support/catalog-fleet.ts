import { expect, type APIRequestContext, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import type { CatalogEntry } from '../src/lib/catalog';

// Source catalog is independent of the HTTP/UI result under test.
export const sourceCatalog = JSON.parse(readFileSync(new URL('../../packages/catalog.json', import.meta.url), 'utf8')) as CatalogEntry[];
const baseline = JSON.parse(readFileSync(new URL('../../internal/demo/testdata/r13f-vendors.json', import.meta.url), 'utf8')) as { package: string }[];

export async function allItems<T>(request: APIRequestContext, path: string): Promise<T[]> {
  const items: T[] = [];
  for (let page = 1; ; page++) {
    const separator = path.includes('?') ? '&' : '?';
    const response = await request.get(`${path}${separator}page=${page}&pageSize=17`);
    expect(response.ok()).toBe(true);
    const result = await response.json() as { items: T[]; total: number };
    items.push(...result.items);
    if (items.length >= result.total) {
      expect(items).toHaveLength(result.total);
      return items;
    }
    expect(result.items.length).toBeGreaterThan(0);
  }
}

export type StoryDevice = { id: number; name: string; packageName: string; labels: Record<string, string>; config: { base_url: string } };

export async function storyFleet(request: APIRequestContext): Promise<StoryDevice[]> {
  const devices = await allItems<StoryDevice>(request, '/api/v1/devices');
  const wanted = baseline.map(device => device.package);
  const story = devices.filter(device => wanted.includes(device.packageName));
  expect(story.map(device => device.packageName).sort()).toEqual([...wanted].sort());
  return story;
}

// This fixed story exercises only the original read/verify/rollback contracts.
// New demo opt-ins are covered by the generic Go demo tests, not this C2 story.
const withoutStoryBlock = ['huorong-edr-v1-0', 'sangfor-atrust-v3', 'hillstone-fw-v5-5-r4', 'sangfor-af-v8-0-45', 'hillstone-waf-v5-5-r12', 'qingteng-hids-v3-4', 'qingteng-hids-v5'];
export function storyBlockers(devices: StoryDevice[]): StoryDevice[] {
  return devices.filter(device => !withoutStoryBlock.includes(device.packageName));
}

export async function labelStory(request: APIRequestContext, devices: StoryDevice[], value: string) {
  const key = 'acceptance.story';
  for (const device of devices) {
    const response = await request.patch(`/api/v1/devices/${device.id}`, { data: { labels: { ...device.labels, [key]: value } } });
    expect(response.ok()).toBe(true);
  }
  return { key, value };
}

// Traverse every UI page, including catalogs larger than the API's page limit.
// Product identities are checked against the source inventory, not a second GET.
export async function expectCatalogPages(page: Page, entries = sourceCatalog, language = 'en') {
  const next = page.getByRole('button', { name: language === 'en' ? 'Next' : '下一页', exact: true });
  const previous = page.getByRole('button', { name: language === 'en' ? 'Previous' : '上一页', exact: true });
  for (let offset = 0; offset < entries.length; offset += 20) {
    const batch = entries.slice(offset, offset + 20);
    await expect(page.locator('.catalog-card')).toHaveCount(batch.length);
    await expect(page.locator('.pagination')).toContainText(String(entries.length));
    for (const [index, entry] of batch.entries()) {
      const title = page.locator('.catalog-card').nth(index).getByRole('heading', { level: 2 });
      await expect(page.locator('.catalog-card').nth(index)).toContainText(entry.vendor.title[language === 'en' ? 'en' : 'zh']);
      await expect(title).toContainText(entry.product.title[language === 'en' ? 'en' : 'zh']);
    }
    if (offset + 20 < entries.length) await next.click();
  }
  await expect(next).toBeDisabled();
  while (await previous.isEnabled()) await previous.click();
  await expect(page.locator('.catalog-card')).toHaveCount(Math.min(20, entries.length));
}

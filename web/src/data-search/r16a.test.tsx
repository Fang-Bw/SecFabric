import { beforeEach, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import i18n from '../lib/i18n'
import './i18n'
import { sourceCatalog } from './api'
import { SourceBar, SourceDetail } from './results'
import { pushdownCoverage } from './model'
import type { Source, SourceCatalog } from './types'

beforeEach(async () => { vi.restoreAllMocks(); await i18n.changeLanguage('en') })
it('R16a catalog contains one enabled device with all its active package datasets', async () => {
  const dataset = { id: 'events', kind: 'event', dataTypes: ['process'], pushdown: {}, maxRows: 20, timePushdown: true }
  const devices = [1, 2].map(id => ({ id, name: 'Same name', enabled: true, packageName: 'fixture', packageVersion: '1.0.0' }))
  vi.stubGlobal('fetch', vi.fn(async (url: string) => {
    const body = url.includes('/devices') ? { items: [...devices, { ...devices[0], id: 3, enabled: false }], total: 3 }
      : url.includes('/packages?') ? { items: [{ id: 1, name: 'fixture', version: '1.0.0', status: 'active' }], total: 1 }
      : { name: 'fixture', version: '1.0.0', datasets: [dataset, { ...dataset, id: 'history' }] }
    return new Response(JSON.stringify(body))
  }))
  const catalog = await sourceCatalog()
  expect(catalog).toHaveLength(2)
  expect(catalog.map(s => s.device.id)).toEqual([1, 2])
  expect(catalog[0]).toMatchObject({ datasets: [{ id: 'events' }, { id: 'history' }] })
})
const sources: Source[] = [
  { deviceId: 1, deviceName: 'Device A', dataset: 'events', status: 'ok', fetched: 10, matched: 3, pushed: [], local: {}, timePushed: true, latencyMs: 15, truncated: true, mappingErrors: 0, errors: [] },
  { deviceId: 1, deviceName: 'Device A', dataset: 'history', status: 'unconfigured', requiredConfig: ['history_id'], errorCode: 'SF_DATA_UNCONFIGURED', fetched: 0, matched: 0, pushed: [], local: {}, timePushed: false, latencyMs: 2, truncated: false, mappingErrors: 0, errors: [] },
  { deviceId: 2, deviceName: 'Device A', dataset: 'events', status: 'ok', fetched: 2, matched: 1, pushed: [], local: {}, timePushed: true, latencyMs: 3, truncated: false, mappingErrors: 0, errors: [] },
]
it('R16a results group by device ID, retain mixed statuses and expose each dataset detail', async () => {
  function Harness() {
    const [selected, setSelected] = useState<Parameters<typeof SourceDetail>[0]['source']>()
    return <><SourceBar sources={sources} onDetail={setSelected} />{selected && <SourceDetail source={selected} onClose={() => setSelected(undefined)} />}</>
  }
  const { container } = render(<Harness />)
  expect(container.querySelectorAll('.ds-source')).toHaveLength(2)
  const first = container.querySelector('.ds-source') as HTMLElement
  expect(first).toHaveTextContent('Partial')
  expect(first).toHaveTextContent('history_id')
  await userEvent.click(first)
  const detail = within(screen.getByRole('dialog'))
  expect(detail.getAllByText('Device A', { exact: true })).toHaveLength(1)
  expect(detail.getByText('events', { exact: true })).toBeVisible()
  expect(detail.getByText('history', { exact: true })).toBeVisible()
  expect(detail.getByText('Not configured', { exact: true })).toBeVisible()
})
it('R16a pushdown coverage remains per dataset after grouping by device', () => {
  const sources = [{ device: { id: 1 }, datasets: [{ pushdown: { host_ip: ['eq'] } }, { pushdown: {} }] }] as SourceCatalog[]
  expect(pushdownCoverage({ field: 'host_ip', op: 'eq', value: '192.0.2.1' }, sources)).toEqual({ pushed: 1, total: 2 })
})
it('R16a mixed unsuccessful datasets never imply partial success', () => {
  render(<SourceBar sources={[{ ...sources[0], status: 'error' }, sources[1]]} onDetail={() => {}} />)
  expect(screen.queryByText('Partial', { exact: true })).not.toBeInTheDocument()
  expect(screen.getByText('Unavailable', { exact: true })).toBeVisible()
})

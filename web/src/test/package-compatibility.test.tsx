import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, afterEach, it, expect, vi } from 'vitest'
import App from '../App'
import i18n from '../lib/i18n'

const detail = {
  id: 1, name: 'legacy-package', version: '1.0.0', displayName: { en: 'Legacy package', zh: '旧版包' },
  deviceTypes: ['firewall'], vendor: 'example', product: 'firewall', license: 'Apache-2.0',
  digest: 'fake-digest', status: 'active', redistributable: true, importedAt: '2026-01-01T00:00:00Z',
  operations: [], bindings: [], credentials: {}, manifest: {}, authType: 'basic',
  source: {}, tests: { success: true, cases: [] }, readme: '', conversionReport: '', unclassifiedCount: 3,
}
let unclassifiedCount: number
beforeEach(async () => {
  await i18n.changeLanguage('en')
  localStorage.clear()
  unclassifiedCount = 3
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url.endsWith('/auth/me')) return Response.json({ user: { id: 1, username: 'admin' }, permissions: ['package:read', 'package:import'], scope: { all: true, selectors: [] } })
    if (url.endsWith('/packages/1')) return Response.json({ ...detail, unclassifiedCount })
    if (url.endsWith('/packages/import')) return Response.json({ package: detail, unclassifiedCount, validation: { errors: [], warnings: [] }, tests: { success: true, cases: [] }, testsRun: true })
    return Response.json({ items: [], total: 0 })
  }))
})
afterEach(() => vi.unstubAllGlobals())
function mount(path: string) {
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><MemoryRouter initialEntries={[path]}><App /></MemoryRouter></QueryClientProvider>)
  return userEvent.setup()
}
const languages = [
  { language: 'en', warning: '3 readonly operations are unclassified and remain available as raw operations.', select: 'Select package file', import: 'Import package' },
  { language: 'zh-CN', warning: '3 个只读操作尚未归类，仍可作为原始操作使用。', select: '选择包文件', import: '导入包' },
]
it.each(languages)('shows the unclassified count on legacy package details in $language', async ({ language, warning }) => {
  await i18n.changeLanguage(language)
  mount('/packages/1')
  expect(await screen.findByText(warning)).toBeVisible()
})
it.each(languages)('shows the unclassified count after import in $language', async ({ language, warning, select, import: label }) => {
  await i18n.changeLanguage(language)
  const user = mount('/packages?tab=import')
  const dialog = await screen.findByRole('dialog')
  await user.upload(within(dialog).getByLabelText(select), new File(['fake-archive'], 'legacy.sfpkg', { type: 'application/gzip' }))
  await user.click(within(dialog).getByRole('button', { name: label }))
  expect(await within(dialog).findByText(warning)).toBeVisible()
})
it('omits the compatibility warning for fully classified packages', async () => {
  unclassifiedCount = 0
  mount('/packages/1')
  await screen.findByRole('heading', { name: 'Legacy package' })
  expect(screen.queryByText(/readonly operations are unclassified/)).not.toBeInTheDocument()
})

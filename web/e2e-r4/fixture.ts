import { execFile } from 'node:child_process'
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { join, resolve } from 'node:path'
import { promisify } from 'node:util'

export const capabilityID = 'x-e2e.logs.read'
export const packageName = 'e2e-r4-logs'
const outputSchema = {
  type: 'object', required: ['items'], properties: {
    items: { type: 'array', items: { type: 'object', required: ['message'], properties: {
      message: { type: 'string', title: 'Message', 'x-sf-title': { en: 'Message', zh: '消息' } },
    } } },
  },
}

// Self-authored SFP fixture. The tagged case verifies a request shape; the
// handwritten capability case also checks normalization against the real runner.
export async function archive(base: string, classified = true) {
  const directory = join(base, 'package')
  const files: Record<string, unknown> = {
    'package.yaml': {
      apiVersion: 'secfabric.io/v1', kind: 'Package',
      metadata: { name: packageName, version: '1.0.0', vendor: 'e2e', product: 'logs',
        displayName: { en: 'Browser test logs', zh: '浏览器测试日志' },
        license: 'Apache-2.0', redistributable: true, deviceTypes: ['waf'], source: { kind: 'native' } },
      spec: { engine: '>=0.1.0' },
    },
    'connector.yaml': {
      transport: 'http', http: { baseURL: '${config.base_url}' },
      credentials: { type: 'object', required: ['base_url'], properties: { base_url: { type: 'string', format: 'uri' } } },
      auth: { type: 'none' },
    },
    'operations/logs.yaml': { operations: [{ id: 'logs.list', kind: 'readonly', risk: 'L0',
      input: { type: 'object' }, request: { method: 'GET', path: '/logs' }, response: { data: 'resp.body' } }] },
    'interfaces.yaml': { interfaces: [{ operation: 'logs.list', class: 'capability', target: capabilityID, fieldSource: 'first-party', status: 'confirmed' }] },
    'capabilities.yaml': {
      definitions: [{ id: capabilityID, kind: 'readonly', risk: 'L0', title: { en: 'Read test logs', zh: '查询测试日志' }, input: { type: 'object' }, output: outputSchema }],
      bindings: [{ capability: capabilityID, fieldSource: 'first-party', steps: [{ id: 'list', operation: 'logs.list' }], output: { items: '${steps.list.data.items}' } }],
    },
    'tests/probe.yaml': { probe: { operation: 'logs.list', assert: 'has(result.data.items)' } },
    'tests/cases/logs.yaml': { cases: [
      { name: 'Generated request shape', tags: ['generated'], operation: 'logs.list',
        mock: [{ match: { method: 'GET', path: '/logs' }, respond: { status: 200, body: { items: [] } } }], expect: { success: true } },
      { name: 'Manual normalized output', capability: capabilityID,
        mock: [{ match: { method: 'GET', path: '/logs' }, respond: { status: 200, body: { items: [{ message: 'offline fixture' }] } } }],
        expect: { success: true, assert: "output.items[0].message == 'offline fixture'" } },
    ] },
  }
  if (!classified) delete files['interfaces.yaml']
  for (const [name, data] of Object.entries(files)) {
    const target = join(directory, name)
    await mkdir(join(target, '..'), { recursive: true })
    await writeFile(target, JSON.stringify(data, null, 2))
  }
  await writeFile(join(directory, 'README.md'), '# Browser fixture\nGenerated cases only check request construction.\n')
  const target = join(base, 'r4.sfpkg')
  await promisify(execFile)(resolve(process.env.SF_E2E_BINARY || '../bin/secfabric'), ['pkg', 'pack', directory, '-o', target])
  return readFile(target)
}

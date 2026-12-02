import { test } from 'node:test'
import assert from 'node:assert/strict'
import http from 'node:http'
import { request } from '@playwright/test'
import { apiJSON } from './api.mjs'

test('browser API helper refuses redirects and nonlocal paths', async () => {
  let reached = false
  const target = http.createServer((_, res) => { reached = true; res.end('{}') })
  const redirect = http.createServer((_, res) => {
    res.writeHead(302, { location: `http://127.0.0.1:${target.address().port}/unexpected` })
    res.end()
  })
  await new Promise(resolve => target.listen(0, '127.0.0.1', resolve))
  await new Promise(resolve => redirect.listen(0, '127.0.0.1', resolve))
  const client = await request.newContext({ baseURL: `http://127.0.0.1:${redirect.address().port}` })
  try {
    await assert.rejects(apiJSON(client, 'GET', '/api/v1/devices'), /302/)
    await assert.rejects(apiJSON(client, 'GET', '//example.invalid/api/v1/devices'))
    assert.equal(reached, false)
  } finally {
    await client.dispose()
    await Promise.all([new Promise(resolve => redirect.close(resolve)), new Promise(resolve => target.close(resolve))])
  }
})

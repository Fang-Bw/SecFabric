import assert from 'node:assert/strict'

// APIRequestContext bypasses browser routing; never follow its redirects.
export async function apiJSON(client, method, path, data) {
  assert.match(path, /^\/api\/v1\//)
  const response = await client.fetch(path, { method, data, maxRedirects: 0 })
  assert.ok(response.ok(), `owned REST request returned ${response.status()}`)
  return response.json()
}

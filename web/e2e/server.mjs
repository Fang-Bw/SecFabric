import { mkdtemp, writeFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { spawn } from 'node:child_process'
// Every run owns a new metadata directory; no existing service or database is reused.
const data = await mkdtemp(join(tmpdir(), 'secfabric-e2e-'))
const config = join(data, 'config.yaml')
await writeFile(
  config,
  `Name: secfabric-e2e\nHost: 127.0.0.1\nPort: ${Number(process.env.SF_E2E_PORT ?? 18765)}\nDataDir: ${JSON.stringify(data)}\nCatalog:\n  AutoInstallBuiltin: false\nMetadata:\n  Dialect: sqlite\n  DSN: ""\nSecurity:\n  SessionIdleTimeout: 2h\n  SessionAbsoluteTimeout: 12h\n  LoginMaxFailures: 5\n  LoginLockDuration: 15m\n  CookieSecure: false\nDevServer:\n  Enabled: false\nLog:\n  Mode: console\n  Level: error\n`,
)
const child = spawn(
  resolve(process.env.SF_E2E_BINARY || '../bin/secfabric'),
  [process.env.SF_E2E_DEMO === '1' ? 'demo' : 'serve', ...(process.env.SF_E2E_DEMO === '1' && process.env.SF_E2E_DATA_SOURCES !== '1' ? ['--data-sources=false'] : []), ...(process.env.SF_E2E_DEMO === '1' && process.env.SF_E2E_VENDORS === '1' ? ['--vendors'] : []), '--config', config],
  {
    stdio: 'inherit',
    env: {
      ...process.env,
      SF_META_DSN: '',
      SF_DEVICE_SECRET_DEMO_PASSWORD: 'fake-e2e-device-password',
      SF_BOOTSTRAP_ADMIN_PASSWORD: 'fake-e2e-bootstrap-password',
    },
  },
)
let stopping = false
function stop() {
  if (!stopping) {
    stopping = true
    child.kill('SIGTERM')
  }
}
process.on('SIGTERM', stop)
process.on('SIGINT', stop)
child.on('error', async (error) => {
  console.error(error.message)
  await rm(data, { recursive: true, force: true })
  process.exit(1)
})
child.on('exit', async (code) => {
  await rm(data, { recursive: true, force: true })
  process.exit(stopping ? 0 : (code ?? 1))
})

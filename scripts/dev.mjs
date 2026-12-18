import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { parseEnv } from 'node:util'
if (existsSync('.env.local')) {
  for (const [key, value] of Object.entries(parseEnv(readFileSync('.env.local', 'utf8')))) {
    if (process.env[key] === undefined) process.env[key] = value
  }
}
const local = resolve('.tools/go/bin/go' + (process.platform === 'win32' ? '.exe' : ''))
const go = existsSync(local) ? local : 'go'
mkdirSync('.tools', { recursive: true })
const build = spawn(go, ['build', '-o', '.tools/server.exe', './cmd/server'], { stdio: 'inherit' })
build.on('error', (e) => {
  console.error(e.message)
  process.exit(1)
})
build.on('exit', (code) => {
  if (code !== 0) process.exit(code ?? 1)
  const children = [
    spawn(resolve('.tools/server.exe'), [], { stdio: 'inherit' }),
    spawn(process.execPath, ['node_modules/vite/bin/vite.js', '--host', '0.0.0.0'], {
      stdio: 'inherit',
    }),
  ]
  let stopping = false
  const stop = (code) => {
    if (stopping) return
    stopping = true
    children.forEach((c) => c.kill())
    process.exit(code)
  }
  children.forEach((c) => {
    c.on('error', (e) => {
      console.error(e.message)
      stop(1)
    })
    c.on('exit', (code) => stop(code ?? 0))
  })
  process.on('SIGINT', () => stop(0))
  process.on('SIGTERM', () => stop(0))
})

import { existsSync } from 'node:fs'
import { spawn } from 'node:child_process'
import { resolve } from 'node:path'
const local = resolve('.tools/go/bin/go' + (process.platform === 'win32' ? '.exe' : ''))
const child = spawn(existsSync(local) ? local : 'go', process.argv.slice(2), { stdio: 'inherit' })
child.on('error', (e) => {
  console.error(e.message)
  process.exit(1)
})
child.on('exit', (code) => process.exit(code ?? 1))

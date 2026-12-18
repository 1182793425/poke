import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'
// Development-only bridge for a running legacy backend. Never returns other users' entries.
const legacyRecovery = {
  name: 'legacy-match-recovery',
  configureServer(server) {
    server.middlewares.use(async (req, res, next) => {
      if (req.url?.split('?')[0] !== '/api/recovery') return next()
      if (req.method !== 'GET') {
        res.statusCode = 405
        res.end()
        return
      }
      res.setHeader('Content-Type', 'application/json')
      res.setHeader('Cache-Control', 'no-store')
      try {
        const response = await fetch('http://127.0.0.1:8080/api/me', {
          headers: { Authorization: req.headers.authorization || '' },
          signal: AbortSignal.timeout(3000),
        })
        if (!response.ok) {
          res.statusCode = response.status
          res.end(JSON.stringify({ error: '请重新登录' }))
          return
        }
        const user = await response.json()
        let currentMatch = user.currentMatch || null
        if (!currentMatch) {
          const database = JSON.parse(
            await readFile(resolve(process.env.POKE_DATA_DIR || 'data', 'accounts.json'), 'utf8'),
          )
          const entry = Object.entries(database.Entries || {}).find(([, players]) =>
            Object.hasOwn(players, user.id),
          )
          if (entry) currentMatch = { id: entry[0].split('-')[0] }
        }
        res.end(JSON.stringify({ currentMatch }))
      } catch {
        res.statusCode = 503
        res.end(JSON.stringify({ error: '暂时无法查询当前对局，请重试' }))
      }
    })
  },
}
export default defineConfig({
  plugins: [vue(), legacyRecovery],
  server: { port: 5173, strictPort: true, proxy: { '/api': 'http://127.0.0.1:8080' } },
})

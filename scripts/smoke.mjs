const base = 'http://127.0.0.1:5173'
let token = '',
  auth = ''
async function req(path, body) {
  const r = await fetch(base + '/api/rooms' + path, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-Player-Token': token,
      Authorization: 'Bearer ' + auth,
    },
    body: JSON.stringify(body),
  })
  const d = await r.json()
  if (!r.ok) throw Error(d.error)
  return d
}
const login = await fetch(base + '/api/auth/register', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    username: 'smoke_' + Date.now(),
    password: 'smoke-test-password',
    name: '联调测试',
  }),
}).then((r) => r.json())
auth = login.token
if (!auth) throw Error('Registration failed')
const e = await req('', { name: '联调测试' })
token = e.token
const path = '/' + e.room.id
await req(path + '/fill', {})
let g = await req(path + '/start', {})
if (g.phase !== 'confirming') throw Error('Confirmation missing')
g = await req(path + '/ready', { value: true })
await req(path + '/pause', { value: true })
if (
  g.version !== 'happy-tournament-0.7' ||
  g.phase !== 'dealer' ||
  g.players.some((p) => p.hole.length)
)
  throw Error('Opening secrecy/version failed')
for (let i = 0; i < 100 && g.phase === 'dealer'; i++) g = await req(path + '/step', { all: true })
if (g.turn !== g.players[g.dealer].id) throw Error('Dealer must act first')
g = await req(path + '/pause', { value: true })
for (let i = 0; i < 10 && g.street === 'opening'; i++) {
  if (g.turn === 'p1')
    g = await req(path + '/action', { action: { kind: 'bet', amount: g.currentBet } })
  else g = await req(path + '/step', { all: true })
}
if (g.board.length !== 3 || g.players[0].hole.length) throw Error('Flop or hidden own cards failed')
g = await req(path + '/simulate', {})
if (g.phase !== 'finished' || g.players.reduce((n, p) => n + p.chips, 0) !== 1000)
  throw Error('Match failed')
console.log(
  'PASS: black/white dealer, hidden opening, one betting circle, flop, full match, pool conserved and fully settled',
)

const user = await fetch(base + '/api/me', { headers: { Authorization: 'Bearer ' + auth } }).then(
  (r) => r.json(),
)
if (user.balance !== 100000 - 200 + g.players[0].chips || user.history.length !== 1)
  throw Error('Account settlement failed')
console.log(
  'PASS: registration grant, entry confirmation, wallet settlement and persistent history',
)

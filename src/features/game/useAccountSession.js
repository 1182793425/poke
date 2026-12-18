import { ref } from 'vue'
export function useAccountSession(onLogout) {
  const cached = (key) => {
    try {
      return JSON.parse(localStorage.getItem(key) || 'null')
    } catch {
      return null
    }
  }
  const authToken = ref(localStorage.getItem('account-token') || ''),
    account = ref(authToken.value ? cached('account-profile') : null)
  let generation = 0
  function accountUpdate(value) {
    if (account.value?.id && value?.id !== account.value.id) return
    if (
      account.value?.snapshotAt &&
      value?.snapshotAt &&
      value.snapshotAt < account.value.snapshotAt
    )
      return
    account.value = value
    localStorage.setItem('account-profile', JSON.stringify(value))
  }
  function accountAuth(d) {
    account.value = null
    generation++
    authToken.value = d.token
    localStorage.setItem('account-token', d.token)
    accountUpdate(d.user)
  }
  function accountLogout() {
    generation++
    authToken.value = ''
    account.value = null
    localStorage.removeItem('account-token')
    localStorage.removeItem('account-profile')
    onLogout()
  }
  async function refreshAccount() {
    const token = authToken.value,
      current = ++generation
    if (!token) return
    try {
      const r = await fetch('/api/me', { headers: { Authorization: 'Bearer ' + token } })
      const d = await r.json()
      if (current !== generation || token !== authToken.value) return
      if (r.ok) accountUpdate(d)
      else if (r.status === 401) accountLogout()
    } catch {}
  }
  function syncAccountStorage(event) {
    if (event.key !== 'account-token') return
    const token = localStorage.getItem('account-token') || ''
    if (token === authToken.value) return
    generation++
    authToken.value = token
    account.value = null
    onLogout()
    if (token) refreshAccount()
  }
  return {
    authToken,
    account,
    accountUpdate,
    accountAuth,
    accountLogout,
    refreshAccount,
    syncAccountStorage,
  }
}

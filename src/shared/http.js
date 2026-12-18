export class StaleResponse extends Error {
  constructor() {
    super('请求所属页面已切换')
    this.name = 'StaleResponse'
  }
}
// Capture both account and room ownership at dispatch time. Old replies cannot enter a new view.
export function roomClient(getToken, getSession) {
  return async (path, body, session = getSession()) => {
    const token = getToken()
    const res = await fetch('/api/rooms' + path, {
      method: body === undefined ? 'GET' : 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-Player-Token': session?.token || '',
        Authorization: 'Bearer ' + token,
      },
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    })
    const data = await res.json()
    if (token !== getToken() || (session && session !== getSession())) throw new StaleResponse()
    if (!res.ok) throw Error(data.error || '请求失败')
    return data
  }
}

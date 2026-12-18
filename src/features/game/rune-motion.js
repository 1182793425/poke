import { toUiPoint } from '../../shared/ui-scale.js'

// Move the live card element, never a duplicate. A transparent spacer preserves its slot.
export function animateRuneInteraction(event, find) {
  if (event.blocked) return () => {}
  const changes = event.changes || []
  const exchange = ['exchange', 'swap'].includes(event.effect) && changes.length === 2
  if (!exchange && !['random', 'suit', 'rank', 'board_refresh'].includes(event.effect))
    return () => {}
  const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  const plans = changes
    .map((change, i) => {
      const slot = find(change.player, change.index)
      const card = slot?.matches('.playing-card') ? slot : slot?.querySelector('.playing-card')
      const peer = exchange ? changes[1 - i] : change
      const from = find(peer.player, peer.index)
      if (!card || !from || !card.animate || reduced) return null
      const source = from.matches('.playing-card')
        ? from
        : from.querySelector('.playing-card') || from
      return {
        card,
        before: peer.before,
        typography: Object.fromEntries(
          ['value', 'element', 'name', 'seal'].map((part) => {
            const node =
              card.querySelector('.rune-' + part) || source.querySelector('.rune-' + part)
            return [part, node ? getComputedStyle(node).fontSize : 'inherit']
          }),
        ),
        from: source.getBoundingClientRect(),
        to: card.getBoundingClientRect(),
      }
    })
    .filter(Boolean)
  const cleanups = []
  let stopped = false
  function stop() {
    if (stopped) return
    stopped = true
    cleanups.forEach((fn) => fn())
    window.removeEventListener('resize', stop)
    window.removeEventListener('ui-scale-change', stop)
  }
  for (const { card, before, from, to, typography } of plans) {
    const parent = card.parentNode
    const spacer = document.createElement('span')
    spacer.setAttribute('aria-hidden', 'true')
    spacer.style.cssText = `display:block;visibility:hidden;flex:none;width:${toUiPoint(to.width, 0).x}px;height:${toUiPoint(0, to.height).y}px`
    // Freeze computed styling before leaving ancestor-specific selectors.
    const snapshots = [card, ...card.querySelectorAll('*')].map((el) => {
      const saved = el.getAttribute('style')
      const computed = getComputedStyle(el)
      const frozen = ['font-size', 'line-height', 'display', 'font-weight'].map((key) => [
        key,
        computed.getPropertyValue(key),
      ])
      return { el, saved, frozen }
    })
    snapshots.forEach(({ el, frozen }) =>
      frozen.forEach(([key, value]) => el.style.setProperty(key, value)),
    )
    card.classList.add('rune-motion-live')
    for (const [part, size] of Object.entries(typography))
      card.style.setProperty('--motion-' + part + '-size', size)
    parent.insertBefore(spacer, card)
    document.body.append(card)
    const pos = toUiPoint(to.left, to.top),
      size = toUiPoint(to.width, to.height)
    Object.assign(card.style, {
      position: 'fixed',
      left: pos.x + 'px',
      top: pos.y + 'px',
      width: size.x + 'px',
      height: size.y + 'px',
      margin: '0',
      zIndex: '80',
      pointerEvents: 'none',
      animation: 'none',
      transition: 'none',
      transformOrigin: exchange ? '0 0' : '50% 50%',
      overflow: 'hidden',
    })
    const duration = exchange ? 1100 : 1000
    card.dispatchEvent(new CustomEvent('rune-morph', { detail: { before, duration, exchange } }))
    const delta = toUiPoint(from.left - to.left, from.top - to.top)
    const sx = from.width / to.width,
      sy = from.height / to.height
    const start = `perspective(800px) translate(${delta.x}px,${delta.y}px) scale(${sx},${sy}) rotateY(0deg)`
    const middle = `perspective(800px) translate(${delta.x / 2}px,${delta.y / 2 - 12}px) scale(${(sx + 1) / 2},${(sy + 1) / 2}) rotateY(90deg)`
    const frames = exchange
      ? [
          { transform: start },
          { transform: middle, offset: 0.49 },
          { transform: middle, offset: 0.51 },
          { transform: 'perspective(800px) translate(0,0) scale(1,1) rotateY(0deg)' },
        ]
      : [
          { transform: 'perspective(800px) rotateY(0deg)' },
          { transform: 'perspective(800px) rotateY(90deg)', offset: 0.49 },
          { transform: 'perspective(800px) rotateY(90deg)', offset: 0.51 },
          { transform: 'perspective(800px) rotateY(0deg)' },
        ]
    const animation = card.animate(frames, {
      duration,
      easing: 'linear',
      fill: 'both',
    })
    let restored = false
    const restore = () => {
      if (restored) return
      restored = true
      animation.cancel()
      card.classList.remove('rune-motion-live')
      card.dispatchEvent(new CustomEvent('rune-morph-end'))
      if (spacer.isConnected && parent.isConnected && card.isConnected)
        parent.replaceChild(card, spacer)
      else spacer.remove()
      snapshots.forEach(({ el, saved }) =>
        saved === null ? el.removeAttribute('style') : el.setAttribute('style', saved),
      )
    }
    animation.onfinish = restore
    cleanups.push(restore)
  }
  window.addEventListener('resize', stop)
  window.addEventListener('ui-scale-change', stop)
  return stop
}

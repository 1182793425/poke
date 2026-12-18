// Animate only actual increases; mounting, restoring a room and resetting a hand stay still.
const running = new WeakMap()
export const vWagerPulse = {
  updated(el, { value, oldValue }) {
    if (
      !(Number(value) > Number(oldValue)) ||
      !el.animate ||
      window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    )
      return
    running.get(el)?.cancel()
    const animation = el.animate(
      [
        { transform: 'translateY(0) scale(1)' },
        { transform: 'translateY(-3px) scale(1.22)', offset: 0.35 },
        { transform: 'translateY(0) scale(1)' },
      ],
      { duration: 420, easing: 'cubic-bezier(.2,.7,.3,1)' },
    )
    running.set(el, animation)
    animation.onfinish = () => {
      if (running.get(el) === animation) running.delete(el)
    }
  },
  beforeUnmount(el) {
    running.get(el)?.cancel()
    running.delete(el)
  },
}

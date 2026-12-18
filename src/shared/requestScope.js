// A response may commit only while its view and login session still own it.
export function requestScope() {
  let generation = 0
  return {
    invalidate: () => ++generation,
    ticket: () => {
      const current = generation
      return () => current === generation
    },
  }
}

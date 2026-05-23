/** Defer setState out of the synchronous effect body (react-hooks/set-state-in-effect). */
export function deferEffect(fn: () => void) {
  void Promise.resolve().then(fn);
}

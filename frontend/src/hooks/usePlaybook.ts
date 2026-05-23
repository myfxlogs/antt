import { useState } from 'react';

export function usePlaybook(lsKey: string) {
  const [open, setOpen] = useState(() => {
    if (typeof window === 'undefined') return true;
    try { return !localStorage.getItem(lsKey); } catch { return true; }
  });
  const dismiss = () => {
    try { localStorage.setItem(lsKey, '1'); } catch { /* ignore */ }
    setOpen(false);
  };
  return { open, dismiss };
}

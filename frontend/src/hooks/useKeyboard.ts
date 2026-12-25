import { useEffect } from 'react';
import type { Key } from '../logic/expression';
import { keyFromKeyboard } from '../logic/keyboard';

const FORM_CONTROLS = new Set(['INPUT', 'SELECT', 'TEXTAREA']);

export function useKeyboard(onKey: (key: Key) => void) {
  useEffect(() => {
    const handle = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.isComposing) {
        return;
      }
      const target = event.target instanceof HTMLElement ? event.target : null;
      if (target && (FORM_CONTROLS.has(target.tagName) || target.isContentEditable)) {
        return;
      }
      if (target?.tagName === 'BUTTON' && (event.key === 'Enter' || event.key === ' ')) {
        return;
      }
      const key = keyFromKeyboard(event);
      if (key === null) {
        return;
      }
      event.preventDefault();
      onKey(key);
    };
    window.addEventListener('keydown', handle);
    return () => window.removeEventListener('keydown', handle);
  }, [onKey]);
}

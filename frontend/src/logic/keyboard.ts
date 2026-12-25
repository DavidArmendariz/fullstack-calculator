import type { Key } from './expression';

export interface KeyboardInput {
  key: string;
  ctrlKey?: boolean;
  metaKey?: boolean;
  altKey?: boolean;
}

const KEY_MAP: Readonly<Record<string, Key>> = {
  '.': '.',
  '+': '+',
  '-': '-',
  '−': '-',
  '*': '*',
  x: '*',
  X: '*',
  '×': '*',
  '/': '/',
  '÷': '/',
  '^': '^',
  '%': '%',
  '(': '(',
  ')': ')',
  r: 'sqrt',
  R: 'sqrt',
  '√': 'sqrt',
  Enter: 'evaluate',
  '=': 'evaluate',
  Backspace: 'backspace',
  Escape: 'clear',
  Delete: 'clear',
};

export function keyFromKeyboard(input: KeyboardInput): Key | null {
  if (input.ctrlKey || input.metaKey || input.altKey) {
    return null;
  }
  if (/^[0-9]$/.test(input.key)) {
    return input.key as Key;
  }
  return KEY_MAP[input.key] ?? null;
}

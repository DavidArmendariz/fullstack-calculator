import { describe, expect, it } from 'vitest';
import type { Key } from './expression';
import { keyFromKeyboard } from './keyboard';

describe('keyFromKeyboard', () => {
  it.each<[string, Key]>([
    ['0', '0'],
    ['9', '9'],
    ['.', '.'],
    ['+', '+'],
    ['-', '-'],
    ['*', '*'],
    ['x', '*'],
    ['/', '/'],
    ['^', '^'],
    ['%', '%'],
    ['(', '('],
    [')', ')'],
    ['r', 'sqrt'],
    ['R', 'sqrt'],
    ['√', 'sqrt'],
    ['Enter', 'evaluate'],
    ['=', 'evaluate'],
    ['Backspace', 'backspace'],
    ['Escape', 'clear'],
    ['Delete', 'clear'],
  ])('maps %j to %j', (key, expected) => {
    expect(keyFromKeyboard({ key })).toBe(expected);
  });

  it.each(['a', 's', 'q', 't', 'Tab', 'ArrowLeft', ' ', 'F5', '12', ','])('ignores %j', (key) => {
    expect(keyFromKeyboard({ key })).toBeNull();
  });

  it.each([{ ctrlKey: true }, { metaKey: true }, { altKey: true }])('ignores shortcuts with %o', (modifiers) => {
    expect(keyFromKeyboard({ key: 'r', ...modifiers })).toBeNull();
  });
});

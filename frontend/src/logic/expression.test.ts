import { describe, expect, it } from 'vitest';
import {
  MAX_EXPRESSION_LENGTH,
  appendInput,
  deleteLast,
  formatForDisplay,
  formatResult,
  isBinaryOperator,
  isCommand,
  resultAsOperand,
  toSegments,
  type InputKey,
  type Key,
} from './expression';

describe('appendInput', () => {
  it.each<[string, InputKey, string]>([
    ['', '7', '7'],
    ['7', '+', '7+'],
    ['2', 'sqrt', '2sqrt('],
    ['', 'sqrt', 'sqrt('],
    ['1', '.', '1.'],
    ['(1', ')', '(1)'],
    ['2', '^', '2^'],
  ])('appends to %j with %j', (expression, key, expected) => {
    expect(appendInput(expression, key)).toBe(expected);
  });

  it('refuses input beyond the maximum length', () => {
    const full = '1'.repeat(MAX_EXPRESSION_LENGTH);
    expect(appendInput(full, '2')).toBe(full);
    expect(appendInput(full.slice(1), '2')).toHaveLength(MAX_EXPRESSION_LENGTH);
    expect(appendInput('1'.repeat(MAX_EXPRESSION_LENGTH - 2), 'sqrt')).toBe('1'.repeat(MAX_EXPRESSION_LENGTH - 2));
  });
});

describe('deleteLast', () => {
  it.each([
    ['', ''],
    ['7', ''],
    ['12+3', '12+'],
    ['2*sqrt(', '2*'],
    ['sqrt(4', 'sqrt('],
    ['sqrt(4)', 'sqrt(4'],
  ])('deletes the last token of %j', (expression, expected) => {
    expect(deleteLast(expression)).toBe(expected);
  });
});

describe('resultAsOperand', () => {
  it.each([
    ['14', '14'],
    ['0.5', '0.5'],
    ['-4', '(-4)'],
    ['1.5E+40', '(1.5*10^40)'],
    ['1E-7', '(1*10^-7)'],
    ['-2.5E+3010', '(-2.5*10^3010)'],
  ])('turns %j into %j', (result, expected) => {
    expect(resultAsOperand(result)).toBe(expected);
  });
});

describe('toSegments', () => {
  it('maps operators to display symbols and keeps source positions', () => {
    expect(toSegments('2*sqrt(9)-1/4')).toEqual([
      { text: '2', start: 0, end: 1 },
      { text: '×', start: 1, end: 2 },
      { text: '√', start: 2, end: 6 },
      { text: '(', start: 6, end: 7 },
      { text: '9', start: 7, end: 8 },
      { text: ')', start: 8, end: 9 },
      { text: '−', start: 9, end: 10 },
      { text: '1', start: 10, end: 11 },
      { text: '÷', start: 11, end: 12 },
      { text: '4', start: 12, end: 13 },
    ]);
  });

  it('returns no segments for an empty expression', () => {
    expect(toSegments('')).toEqual([]);
  });

  it('formats a whole expression for display', () => {
    expect(formatForDisplay('(-2)^2*50%8/sqrt(4)')).toBe('(−2)^2×50%8÷√(4)');
  });
});

describe('formatResult', () => {
  it.each([
    ['14', '14'],
    ['-4', '−4'],
    ['0.3333', '0.3333'],
    ['1.5E+40', '1.5 × 10^40'],
    ['-1E-7', '−1 × 10^−7'],
  ])('formats %j as %j', (result, expected) => {
    expect(formatResult(result)).toBe(expected);
  });
});

describe('key kinds', () => {
  it.each<[Key, boolean, boolean]>([
    ['+', true, false],
    ['%', true, false],
    ['^', true, false],
    ['7', false, false],
    ['(', false, false],
    ['sqrt', false, false],
    ['evaluate', false, true],
    ['clear', false, true],
    ['backspace', false, true],
  ])('%j: binary operator %s, command %s', (key, binary, command) => {
    expect(isBinaryOperator(key)).toBe(binary);
    expect(isCommand(key)).toBe(command);
  });
});

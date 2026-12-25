export type Digit = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9';
export type BinaryOperator = '+' | '-' | '*' | '/' | '^' | '%';
export type InputKey = Digit | BinaryOperator | '.' | '(' | ')' | 'sqrt';
export type CommandKey = 'backspace' | 'clear' | 'evaluate';
export type Key = InputKey | CommandKey;

export const MAX_EXPRESSION_LENGTH = 1000;

const BINARY_OPERATORS: ReadonlySet<string> = new Set<BinaryOperator>(['+', '-', '*', '/', '^', '%']);
const COMMANDS: ReadonlySet<string> = new Set<CommandKey>(['backspace', 'clear', 'evaluate']);
const SQRT = 'sqrt(';

export function isBinaryOperator(key: Key): key is BinaryOperator {
  return BINARY_OPERATORS.has(key);
}

export function isCommand(key: Key): key is CommandKey {
  return COMMANDS.has(key);
}

export function inputText(key: InputKey): string {
  return key === 'sqrt' ? SQRT : key;
}

export function appendInput(expression: string, key: InputKey): string {
  const next = expression + inputText(key);
  return next.length > MAX_EXPRESSION_LENGTH ? expression : next;
}

export function deleteLast(expression: string): string {
  if (expression.endsWith(SQRT)) {
    return expression.slice(0, -SQRT.length);
  }
  return expression.slice(0, -1);
}

const SCIENTIFIC = /^(-?\d+(?:\.\d+)?)E([+-]\d+)$/;

export function resultAsOperand(result: string): string {
  const scientific = SCIENTIFIC.exec(result);
  if (scientific) {
    const [, mantissa, exponent] = scientific;
    return `(${mantissa}*10^${Number(exponent)})`;
  }
  return result.startsWith('-') ? `(${result})` : result;
}

export interface Segment {
  text: string;
  start: number;
  end: number;
}

const DISPLAY_SYMBOLS: Readonly<Record<string, string>> = {
  '*': '×',
  '/': '÷',
  '-': '−',
};

export function toSegments(expression: string): Segment[] {
  const segments: Segment[] = [];
  let i = 0;
  while (i < expression.length) {
    if (expression.slice(i, i + 4).toLowerCase() === 'sqrt') {
      segments.push({ text: '√', start: i, end: i + 4 });
      i += 4;
      continue;
    }
    const char = expression.charAt(i);
    segments.push({ text: DISPLAY_SYMBOLS[char] ?? char, start: i, end: i + 1 });
    i += 1;
  }
  return segments;
}

export function formatForDisplay(expression: string): string {
  return toSegments(expression)
    .map((segment) => segment.text)
    .join('');
}

export function formatResult(result: string): string {
  return result.replace(/^-/, '−').replace(/E\+?(-?)(\d+)$/, (_, sign: string, digits: string) => ` × 10^${sign ? '−' : ''}${digits}`);
}

import type { MouseEvent } from 'react';
import type { Key } from '../logic/expression';

interface KeyDefinition {
  key: Key;
  label: string;
  name: string;
  variant: 'digit' | 'operator' | 'function' | 'command' | 'equals';
  wide?: boolean;
}

export const KEYPAD: readonly KeyDefinition[] = [
  { key: 'clear', label: 'AC', name: 'Clear', variant: 'command' },
  { key: 'backspace', label: '⌫', name: 'Delete last', variant: 'command' },
  { key: '(', label: '(', name: 'Open parenthesis', variant: 'function' },
  { key: ')', label: ')', name: 'Close parenthesis', variant: 'function' },
  { key: '/', label: '÷', name: 'Divide', variant: 'operator' },
  { key: 'sqrt', label: '√', name: 'Square root', variant: 'function' },
  { key: '7', label: '7', name: '7', variant: 'digit' },
  { key: '8', label: '8', name: '8', variant: 'digit' },
  { key: '9', label: '9', name: '9', variant: 'digit' },
  { key: '*', label: '×', name: 'Multiply', variant: 'operator' },
  { key: '^', label: 'xʸ', name: 'Power', variant: 'function' },
  { key: '4', label: '4', name: '4', variant: 'digit' },
  { key: '5', label: '5', name: '5', variant: 'digit' },
  { key: '6', label: '6', name: '6', variant: 'digit' },
  { key: '-', label: '−', name: 'Minus', variant: 'operator' },
  { key: '%', label: '%', name: 'Percent of', variant: 'function' },
  { key: '1', label: '1', name: '1', variant: 'digit' },
  { key: '2', label: '2', name: '2', variant: 'digit' },
  { key: '3', label: '3', name: '3', variant: 'digit' },
  { key: '+', label: '+', name: 'Plus', variant: 'operator' },
  { key: '0', label: '0', name: '0', variant: 'digit', wide: true },
  { key: '.', label: '.', name: 'Decimal point', variant: 'digit' },
  { key: 'evaluate', label: '=', name: 'Equals', variant: 'equals', wide: true },
];

interface KeypadProps {
  onPress: (key: Key) => void;
}

function keepFocusOnPointer(event: MouseEvent<HTMLButtonElement>) {
  event.preventDefault();
}

export function Keypad({ onPress }: KeypadProps) {
  return (
    <div className="keypad" role="group" aria-label="Keypad">
      {KEYPAD.map((definition) => (
        <button
          key={definition.key}
          type="button"
          className={`key key--${definition.variant}${definition.wide ? ' key--wide' : ''}`}
          aria-label={definition.name}
          onMouseDown={keepFocusOnPointer}
          onClick={() => onPress(definition.key)}
        >
          {definition.label}
        </button>
      ))}
    </div>
  );
}

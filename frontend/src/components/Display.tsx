import type { CalculatorState } from '../logic/calculatorState';
import { formatResult, toSegments } from '../logic/expression';

interface DisplayProps {
  state: CalculatorState;
}

export function Display({ state }: DisplayProps) {
  const { expression, status, result, failure } = state;
  const errorPosition = failure?.kind === 'calculation' ? failure.position : undefined;

  return (
    <section className="display" aria-label="Calculator display">
      <div className="display__expression" role="textbox" aria-readonly="true" aria-label="Expression">
        <ExpressionText expression={expression} errorPosition={errorPosition} />
        {expression === '' && <span className="display__placeholder">0</span>}
      </div>
      <output className={`display__result display__result--${status}`} aria-live="polite" aria-label="Result">
        {status === 'pending' && <span className="display__pending">Calculating…</span>}
        {status === 'result' && result !== null && <span>= {formatResult(result)}</span>}
      </output>
      {failure && (
        <p className={`display__error display__error--${failure.kind}`} role="alert">
          {failure.message}
        </p>
      )}
    </section>
  );
}

interface ExpressionTextProps {
  expression: string;
  errorPosition: number | undefined;
}

function ExpressionText({ expression, errorPosition }: ExpressionTextProps) {
  const segments = toSegments(expression);
  const markEnd = errorPosition !== undefined && errorPosition >= expression.length;
  return (
    <>
      {segments.map((segment) =>
        errorPosition !== undefined && errorPosition >= segment.start && errorPosition < segment.end ? (
          <mark key={segment.start} className="display__error-mark" data-error-position={errorPosition}>
            {segment.text}
          </mark>
        ) : (
          <span key={segment.start}>{segment.text}</span>
        ),
      )}
      {markEnd && (
        <mark className="display__error-mark display__error-mark--end" data-error-position={errorPosition}>
          {' '}
        </mark>
      )}
    </>
  );
}

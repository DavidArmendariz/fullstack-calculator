export type FailureKind = 'calculation' | 'input' | 'network' | 'timeout' | 'server';

export interface CalculationFailure {
  kind: FailureKind;
  message: string;
  code?: string;
  position?: number;
}

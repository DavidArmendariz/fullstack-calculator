export type FailureKind = 'calculation' | 'network' | 'timeout' | 'server';

export interface CalculationFailure {
  kind: FailureKind;
  message: string;
  code?: string;
  position?: number;
}

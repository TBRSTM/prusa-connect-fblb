import type { components } from '@prusa/connect';

/** The sums `get-job-weights` answers. */
export type JobWeightsAnswer = components['schemas']['JobWeights'];

/** How far back the sums reach. */
export type JobWeightsPeriod = 'week' | 'month' | 'year' | 'all';

export interface JobWeightsSource {
  /** The sums, once a read has answered. */
  value: JobWeightsAnswer | undefined;
  /** True while a read is in flight. */
  loading: boolean;
  /** The refusal, as it was thrown. Drawn through `describeFault`. */
  error: unknown;
}

export interface JobWeightsScreenProps {
  weights: JobWeightsSource;
  /** The period the sums cover. */
  period: JobWeightsPeriod;
  onPeriod: (period: JobWeightsPeriod) => void;
  /** The name a printer is shown under, by its id. */
  printerName: (id: string) => string;
  /** Where a printer's own page is, by its id. */
  printerHref?: ((id: string) => string) | undefined;
}

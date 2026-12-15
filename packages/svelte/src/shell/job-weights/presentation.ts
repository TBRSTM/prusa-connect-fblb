// The sums as the screen draws them: a weight a person reads, and the share of
// the whole each row is.
import { formatUnit, t } from '../../i18n';
import type { PrintPurpose } from '../../domain';
import { PURPOSE_KEY } from '../print-picker/presentation';
import type { JobWeightsPeriod } from './types';

const GRAMS_PER_KILOGRAM = 1000;
const PERCENT = 100;

/** The periods offered, in the order the picker lists them. */
export const PERIODS: readonly JobWeightsPeriod[] = [
  'week',
  'month',
  'year',
  'all',
];

/** The catalogue key each period is shown under. */
export const PERIOD_KEY: Readonly<Record<JobWeightsPeriod, string>> = {
  week: 'jobWeights.period.week',
  month: 'jobWeights.period.month',
  year: 'jobWeights.period.year',
  all: 'jobWeights.period.all',
};

/** Grams under a kilogram, kilograms from one up. */
export const weightText = (grams: number): string =>
  grams >= GRAMS_PER_KILOGRAM
    ? formatUnit(grams / GRAMS_PER_KILOGRAM, 'kg', { maximumFractionDigits: 2 })
    : formatUnit(grams, 'g', { maximumFractionDigits: 1 });

/** How much of the whole one row is, in whole percent. */
export const shareOf = (grams: number, total: number): number =>
  total > 0 ? Math.round((grams / total) * PERCENT) : 0;

/** A label value as a person reads it. Empty is a print nobody labelled. */
export const labelText = (value: string): string =>
  value === 'business' || value === 'personal'
    ? t(PURPOSE_KEY[value satisfies PrintPurpose])
    : t('jobWeights.unlabelled');

/** The first instant a period covers, or undefined for all of time. */
export const periodStart = (
  period: JobWeightsPeriod,
  now: Date,
): Date | undefined => {
  const DAY = 24 * 60 * 60 * 1000;
  switch (period) {
    case 'week':
      return new Date(now.getTime() - 7 * DAY);
    case 'month':
      return new Date(now.getTime() - 30 * DAY);
    case 'year':
      return new Date(now.getFullYear(), 0, 1);
    case 'all':
      return undefined;
  }
};

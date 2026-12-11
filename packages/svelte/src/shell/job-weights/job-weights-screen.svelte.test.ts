import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { MONTH_OF_A_FARM } from './fixtures';
import JobWeightsScreen from './job-weights-screen.svelte';
import { periodStart } from './presentation';

const printerName = (id: string): string =>
  id === 'prn-rack-3' ? 'MK4S rack 3' : id;

describe('JobWeightsScreen', () => {
  it('shows the whole, each printer and each label', async () => {
    await render(JobWeightsScreen, {
      props: {
        weights: { value: MONTH_OF_A_FARM, loading: false, error: undefined },
        period: 'month',
        onPeriod: vi.fn(),
        printerName,
      },
    });

    await expect.element(page.getByText('1.27 kg')).toBeVisible();
    await expect
      .element(page.getByRole('cell', { name: 'MK4S rack 3' }))
      .toBeVisible();
    await expect
      .element(
        page
          .getByRole('cell', { name: '930.25 g' })
          .or(page.getByRole('cell', { name: '930.3 g' })),
      )
      .toBeVisible();
    await expect
      .element(page.getByRole('cell', { name: 'Not given' }).first())
      .toBeVisible();
  });

  it('asks for another period when the reader picks one', async () => {
    const onPeriod = vi.fn();
    await render(JobWeightsScreen, {
      props: {
        weights: { value: MONTH_OF_A_FARM, loading: false, error: undefined },
        period: 'month',
        onPeriod,
        printerName,
      },
    });

    await page.getByRole('combobox', { name: 'Period' }).click();
    await page.getByRole('option', { name: 'This year' }).click();

    expect(onPeriod).toHaveBeenCalledWith('year');
  });

  it('says so when nothing finished in the period', async () => {
    await render(JobWeightsScreen, {
      props: {
        weights: {
          value: { prints: 0, grams: 0, devices: [], categories: [] },
          loading: false,
          error: undefined,
        },
        period: 'week',
        onPeriod: vi.fn(),
        printerName,
      },
    });

    await expect
      .element(page.getByText('No finished prints in this period'))
      .toBeVisible();
  });
});

describe('periodStart', () => {
  const now = new Date(2026, 11, 11, 15, 0, 0);

  it('reaches back the length of the period', () => {
    expect(periodStart('week', now)?.getDate()).toBe(4);
    expect(periodStart('year', now)).toEqual(new Date(2026, 0, 1));
    expect(periodStart('all', now)).toBeUndefined();
  });
});

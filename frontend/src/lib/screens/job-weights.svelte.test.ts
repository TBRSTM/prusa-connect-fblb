import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { appContext } from '../../test/app-context';
import { json } from '../../test/stub';
import JobWeightsPage from './job-weights.svelte';

describe('the filament statistics page', () => {
  // The page reads the last 30 days first, and names each printer as the
  // fleet does.
  it('reads the sums of the last month and names the printers', async () => {
    const asked: string[] = [];
    const ctx = appContext({
      'GET /api/v1/devices': json(200, {
        items: [{ id: 'a', name: 'Printer a', kind: 'printer', labels: {} }],
      }),
      'GET /api/v1/jobs/weights': (call) => {
        asked.push(call.query);

        return json(200, {
          prints: 2,
          grams: 42,
          devices: [{ device_id: 'a', prints: 2, grams: 42 }],
          categories: [
            {
              project_type: 'business',
              filament_owner: 'personal',
              prints: 2,
              grams: 42,
            },
          ],
        });
      },
    });

    await render(JobWeightsPage, { props: { ctx } });

    await expect
      .element(page.getByRole('cell', { name: 'Printer a' }))
      .toBeVisible();
    await expect
      .element(page.getByRole('cell', { name: 'Business' }))
      .toBeVisible();
    expect(asked[0]).toContain('from=');
  });
});

// Answers the two questions every print asks, the way a person does: opens
// each list and picks one answer.
import { expect } from 'vitest';
import { page } from 'vitest/browser';

/** The label `answerPrintLabel` picks, as a request carries it. */
export const ANSWERED_LABEL = {
  projectType: 'business',
  filamentOwner: 'personal',
  filamentG: 12.5,
} as const;

export const answerPrintLabel = async (): Promise<void> => {
  const body = page.elementLocator(document.body);
  const answers = [
    ['Project type', 'Business'],
    ['Filament used', 'Personal'],
  ] as const;

  for (const [field, answer] of answers) {
    await body.getByRole('combobox', { name: field }).click();
    await body.getByRole('option', { name: answer }).click();
    // The next list opens only once this one has gone, so its options are
    // the only ones on the page.
    await expect
      .poll(() => document.querySelectorAll('[role="option"]').length)
      .toBe(0);
  }
  await body
    .getByRole('spinbutton', { name: 'Filament weight (g)' })
    .fill(String(ANSWERED_LABEL.filamentG));
};

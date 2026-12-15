import { describe, expect, it } from 'vitest';

import { PrintLabelPrompt } from './print-label-prompt.svelte';

describe('PrintLabelPrompt', () => {
  it('answers the question with what the person chose', async () => {
    const prompt = new PrintLabelPrompt();
    const asked = prompt.ask();
    expect(prompt.open).toBe(true);

    prompt.answer({
      projectType: 'business',
      filamentOwner: 'personal',
      filamentG: 12.5,
    });

    await expect(asked).resolves.toEqual({
      projectType: 'business',
      filamentOwner: 'personal',
      filamentG: 12.5,
    });
    expect(prompt.open).toBe(false);
  });

  // A second question replaces the first, which then starts nothing.
  it('answers an older question as cancelled', async () => {
    const prompt = new PrintLabelPrompt();
    const first = prompt.ask();
    const second = prompt.ask();

    await expect(first).resolves.toBeUndefined();
    prompt.answer(undefined);
    await expect(second).resolves.toBeUndefined();
  });
});

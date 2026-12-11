// The filament the fleet printed, for the statistics page. A store, because
// the sums are server state the page reads again when the period changes
// (svelte-data.md).
import type { PrusaConnect } from '@prusa/connect';
import {
  type JobWeightsAnswer,
  type JobWeightsPeriod,
  periodStart,
} from '@prusa/connect-ui/shell';

/** What this store needs of the SDK, and no more. */
export type JobWeightsClient = Pick<PrusaConnect, 'getJobWeights'>;

export class JobWeights {
  readonly #client: JobWeightsClient;
  readonly #now: () => number;

  #value = $state.raw<JobWeightsAnswer | undefined>(undefined);
  #loading = $state(false);
  #error = $state<unknown>(undefined);
  /** The number of the read started last. Only that read records its answer. */
  #latest = 0;

  constructor(client: JobWeightsClient, now: () => number = Date.now) {
    this.#client = client;
    this.#now = now;
  }

  get value(): JobWeightsAnswer | undefined {
    return this.#value;
  }

  get loading(): boolean {
    return this.#loading;
  }

  get error(): unknown {
    return this.#error;
  }

  /** Reads the sums for one period. A slower answer to an older read is dropped. */
  async load(period: JobWeightsPeriod): Promise<void> {
    this.#latest += 1;
    const read = this.#latest;
    // An instant read once per request, never drawn, so it needs no reactivity.
    // eslint-disable-next-line svelte/prefer-svelte-reactivity
    const from = periodStart(period, new Date(this.#now()));
    this.#loading = true;
    this.#value = undefined;
    this.#error = undefined;
    try {
      const answer = await this.#client.getJobWeights({
        query: from === undefined ? {} : { from: from.toISOString() },
      });
      if (read === this.#latest) this.#value = answer;
    } catch (thrown) {
      if (read === this.#latest) this.#error = thrown;
    } finally {
      if (read === this.#latest) this.#loading = false;
    }
  }
}

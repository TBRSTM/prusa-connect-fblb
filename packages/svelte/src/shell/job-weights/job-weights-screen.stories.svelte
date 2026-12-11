<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';

  import JobWeightsScreen from './job-weights-screen.svelte';
  import { MONTH_OF_A_FARM } from './fixtures';

  const { Story } = defineMeta({
    title: 'Parts/Screen components/Job weights',
    component: JobWeightsScreen,
  });

  const names: Record<string, string> = {
    'prn-rack-3': 'MK4S, print farm rack 3',
    'prn-core': 'CORE One',
  };
  const printerName = (id: string): string => names[id] ?? id;
</script>

<Story
  name="A Month Of A Farm"
  args={{
    weights: { value: MONTH_OF_A_FARM, loading: false, error: undefined },
    period: 'month',
    onPeriod: () => undefined,
    printerName,
  }}
/>

<Story
  name="Loading"
  args={{
    weights: { value: undefined, loading: true, error: undefined },
    period: 'month',
    onPeriod: () => undefined,
    printerName,
  }}
/>

<Story
  name="Nothing Finished In The Period"
  args={{
    weights: {
      value: { prints: 0, grams: 0, devices: [], categories: [] },
      loading: false,
      error: undefined,
    },
    period: 'week',
    onPeriod: () => undefined,
    printerName,
  }}
/>

<Story
  name="The Read Was Refused"
  args={{
    weights: {
      value: undefined,
      loading: false,
      error: Object.assign(new Error('the server could not be reached'), {
        code: 'ui.network/UNREACHABLE',
      }),
    },
    period: 'month',
    onPeriod: () => undefined,
    printerName,
  }}
/>

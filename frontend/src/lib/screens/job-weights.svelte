<script lang="ts">
  import {
    type JobWeightsPeriod,
    JobWeightsScreen,
    printerHref,
  } from '@prusa/connect-ui/shell';

  import type { AppContext } from '../screens';

  let { ctx }: { ctx: AppContext } = $props();

  const fleet = $derived(ctx.fleet);
  const weights = $derived(ctx.jobWeights());

  let period = $state<JobWeightsPeriod>('month');

  $effect(() => {
    void fleet.load();
  });

  $effect(() => {
    void weights.load(period);
  });

  const printerName = (id: string): string =>
    fleet.devices.find((device) => device.id === id)?.name ?? id;
</script>

<JobWeightsScreen
  {weights}
  {period}
  onPeriod={(next: JobWeightsPeriod) => {
    period = next;
  }}
  {printerName}
  {printerHref}
/>

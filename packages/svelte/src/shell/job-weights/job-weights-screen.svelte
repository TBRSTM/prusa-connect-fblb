<!-- The filament the fleet printed, by printer and by what the prints were for. -->
<script lang="ts">
  import ScaleIcon from '@lucide/svelte/icons/scale';

  import { describeFault, formatNumber, t } from '../../i18n';
  import {
    Card,
    CardContent,
    EmptyState,
    FaultAlert,
    ListingSkeleton,
    PageHeader,
    Progress,
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
    Table,
    TableBody,
    TableCaption,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
  } from '../../primitives';
  import {
    labelText,
    PERIOD_KEY,
    PERIODS,
    shareOf,
    weightText,
  } from './presentation';
  import type { JobWeightsPeriod, JobWeightsScreenProps } from './types';

  let {
    weights,
    period,
    onPeriod,
    printerName,
    printerHref,
  }: JobWeightsScreenProps = $props();

  const refusal = $derived(
    weights.error === undefined ? undefined : describeFault(weights.error),
  );
  const value = $derived(weights.value);
  const total = $derived(value?.grams ?? 0);

  const periods = $derived(
    PERIODS.map((one) => ({ value: one, label: t(PERIOD_KEY[one]) })),
  );
</script>

{#snippet share(grams: number, label: string)}
  <div class="flex items-center gap-2">
    <Progress value={shareOf(grams, total)} aria-label={label} class="flex-1" />
    <span class="w-10 shrink-0 text-end tabular-nums">
      {formatNumber(shareOf(grams, total))}%
    </span>
  </div>
{/snippet}

<div class="flex flex-col gap-4">
  <PageHeader title={t('jobWeights.title')}>
    {#snippet actions()}
      <Select
        value={period}
        items={periods}
        onValueChange={(next: string) => {
          // The options are PERIODS, so the value is one of them.
          onPeriod(next as JobWeightsPeriod);
        }}
      >
        <SelectTrigger class="w-48" aria-label={t('jobWeights.period.label')}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {#each periods as one (one.value)}
            <SelectItem value={one.value} label={one.label}>
              {one.label}
            </SelectItem>
          {/each}
        </SelectContent>
      </Select>
    {/snippet}
  </PageHeader>

  <p class="text-sm text-muted-foreground">{t('jobWeights.note')}</p>

  {#if refusal}
    <FaultAlert fault={refusal} />
  {:else if value === undefined}
    <ListingSkeleton label={t('jobWeights.loading')} rows={4} />
  {:else if value.prints === 0}
    <Card density="panel">
      <CardContent class="pt-section-block pb-panel-padding">
        <EmptyState
          icon={ScaleIcon}
          heading={t('jobWeights.empty.heading')}
          headingLevel="h2"
          description={t('jobWeights.empty.note')}
        />
      </CardContent>
    </Card>
  {:else}
    <Card density="panel">
      <CardContent
        class="flex flex-wrap gap-x-8 gap-y-2 pt-section-block pb-panel-padding"
      >
        <div class="flex flex-col">
          <span class="text-sm text-muted-foreground">
            {t('jobWeights.total')}
          </span>
          <span class="text-2xl font-semibold tabular-nums">
            {weightText(value.grams)}
          </span>
        </div>
        <div class="flex flex-col">
          <span class="text-sm text-muted-foreground">
            {t('jobWeights.prints')}
          </span>
          <span class="text-2xl font-semibold tabular-nums">
            {formatNumber(value.prints)}
          </span>
        </div>
      </CardContent>
    </Card>

    <Card density="panel">
      <CardContent
        class="flex flex-col gap-3 pt-section-block pb-panel-padding"
      >
        <h2 class="text-base font-semibold">{t('jobWeights.byPrinter')}</h2>
        <Table>
          <TableCaption class="sr-only"
            >{t('jobWeights.byPrinter')}</TableCaption
          >
          <TableHeader>
            <TableRow>
              <TableHead>{t('jobWeights.printer')}</TableHead>
              <TableHead class="text-end">{t('jobWeights.prints')}</TableHead>
              <TableHead class="text-end">{t('jobWeights.weight')}</TableHead>
              <TableHead class="w-1/3">{t('jobWeights.share')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {#each value.devices as row (row.device_id)}
              {@const name = printerName(row.device_id)}
              <TableRow>
                <TableCell>
                  {#if printerHref}
                    <a
                      href={printerHref(row.device_id)}
                      class="rounded-sm underline underline-offset-4 hover:text-link focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                      >{name}</a
                    >
                  {:else}
                    {name}
                  {/if}
                </TableCell>
                <TableCell class="text-end tabular-nums">
                  {formatNumber(row.prints)}
                </TableCell>
                <TableCell class="text-end tabular-nums">
                  {weightText(row.grams)}
                </TableCell>
                <TableCell>
                  {@render share(row.grams, t('jobWeights.shareOf', { name }))}
                </TableCell>
              </TableRow>
            {/each}
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <Card density="panel">
      <CardContent
        class="flex flex-col gap-3 pt-section-block pb-panel-padding"
      >
        <h2 class="text-base font-semibold">{t('jobWeights.byCategory')}</h2>
        <Table>
          <TableCaption class="sr-only"
            >{t('jobWeights.byCategory')}</TableCaption
          >
          <TableHeader>
            <TableRow>
              <TableHead>{t('jobWeights.projectType')}</TableHead>
              <TableHead>{t('jobWeights.filamentOwner')}</TableHead>
              <TableHead class="text-end">{t('jobWeights.prints')}</TableHead>
              <TableHead class="text-end">{t('jobWeights.weight')}</TableHead>
              <TableHead class="w-1/3">{t('jobWeights.share')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {#each value.categories as row (`${row.project_type}/${row.filament_owner}`)}
              {@const name = `${labelText(row.project_type)}, ${labelText(row.filament_owner)}`}
              <TableRow>
                <TableCell>{labelText(row.project_type)}</TableCell>
                <TableCell>{labelText(row.filament_owner)}</TableCell>
                <TableCell class="text-end tabular-nums">
                  {formatNumber(row.prints)}
                </TableCell>
                <TableCell class="text-end tabular-nums">
                  {weightText(row.grams)}
                </TableCell>
                <TableCell>
                  {@render share(row.grams, t('jobWeights.shareOf', { name }))}
                </TableCell>
              </TableRow>
            {/each}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  {/if}
</div>

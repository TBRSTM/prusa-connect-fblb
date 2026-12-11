<!-- What a print is for, whose filament it uses and how much, asked before every print. -->
<script lang="ts">
  import { PRINT_PURPOSES, type PrintPurpose } from '../../domain';
  import { t } from '../../i18n';
  import {
    Input,
    Label,
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
  } from '../../primitives';
  import { MAX_FILAMENT_G, PURPOSE_KEY } from './presentation';
  import type { PrintLabelDraft } from './types';

  let {
    value,
    onValue,
    disabled = false,
  }: {
    /** The answers so far. A field with none shows its placeholder. */
    value: PrintLabelDraft;
    onValue: (next: PrintLabelDraft) => void;
    disabled?: boolean;
  } = $props();

  const uid = $props.id();

  const items = $derived(
    PRINT_PURPOSES.map((purpose) => ({
      value: purpose,
      label: t(PURPOSE_KEY[purpose]),
    })),
  );

  const fields = [
    { key: 'projectType', label: 'printLabel.projectType' },
    { key: 'filamentOwner', label: 'printLabel.filamentOwner' },
  ] as const;
</script>

<div class="@container">
  <div class="grid gap-3 @sm:grid-cols-2 @lg:grid-cols-3">
    {#each fields as field (field.key)}
      <div class="flex min-w-0 flex-col gap-2">
        <Label for={`${uid}-${field.key}`}>{t(field.label)}</Label>
        <Select
          value={value[field.key] ?? ''}
          {items}
          {disabled}
          onValueChange={(next: string) => {
            // The options are PRINT_PURPOSES, so the value is one of them.
            onValue({ ...value, [field.key]: next as PrintPurpose });
          }}
        >
          <SelectTrigger id={`${uid}-${field.key}`} class="w-full">
            <SelectValue placeholder={t('printLabel.choose')} />
          </SelectTrigger>
          <SelectContent>
            {#each items as item (item.value)}
              <SelectItem value={item.value} label={item.label}>
                {item.label}
              </SelectItem>
            {/each}
          </SelectContent>
        </Select>
      </div>
    {/each}
    <div class="flex min-w-0 flex-col gap-2">
      <Label for={`${uid}-weight`}>{t('printLabel.weight')}</Label>
      <Input
        id={`${uid}-weight`}
        type="number"
        inputmode="decimal"
        min="0.1"
        max={MAX_FILAMENT_G}
        step="0.1"
        {disabled}
        value={value.filamentG ?? ''}
        oninput={(event: Event & { currentTarget: HTMLInputElement }) => {
          const grams = event.currentTarget.valueAsNumber;
          const rest: PrintLabelDraft = {
            ...(value.projectType === undefined
              ? {}
              : { projectType: value.projectType }),
            ...(value.filamentOwner === undefined
              ? {}
              : { filamentOwner: value.filamentOwner }),
          };
          onValue(
            Number.isFinite(grams) ? { ...rest, filamentG: grams } : rest,
          );
        }}
      />
    </div>
  </div>
</div>

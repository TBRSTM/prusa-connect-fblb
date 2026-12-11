<!--
  Asks what a print is for and whose filament it uses, for a print started
  from a control that has no form of its own, such as Print on a file the
  printer holds. Cancel and closing the dialog start nothing.
-->
<script lang="ts">
  import { t } from '../../i18n';
  import {
    Button,
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
  } from '../../primitives';
  import PrintLabelFields from './print-label-fields.svelte';
  import { printLabelOf } from './presentation';
  import type { PrintLabelDialogProps, PrintLabelDraft } from './types';

  let { open, onAnswer }: PrintLabelDialogProps = $props();

  let draft = $state<PrintLabelDraft>({});
  const label = $derived(printLabelOf(draft));

  // Every question starts empty, so an answer is never carried to a print the
  // person did not look at.
  $effect.pre(() => {
    if (open) draft = {};
  });
</script>

<Dialog
  {open}
  onOpenChange={(next: boolean) => {
    if (!next) onAnswer(undefined);
  }}
>
  <DialogContent>
    <DialogHeader>
      <DialogTitle>{t('printLabel.title')}</DialogTitle>
      <DialogDescription>{t('printLabel.note')}</DialogDescription>
    </DialogHeader>
    <PrintLabelFields
      value={draft}
      onValue={(next: PrintLabelDraft) => {
        draft = next;
      }}
    />
    <DialogFooter>
      <Button
        variant="secondary"
        onclick={() => {
          onAnswer(undefined);
        }}
      >
        {t('primitives.cancel')}
      </Button>
      <Button
        disabled={label === undefined}
        onclick={() => {
          if (label !== undefined) onAnswer(label);
        }}
      >
        {t('printLabel.confirm')}
      </Button>
    </DialogFooter>
  </DialogContent>
</Dialog>

<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';

  import PrintLabelDialog from './print-label-dialog.svelte';
  import PrintLabelFields from './print-label-fields.svelte';

  const { Story } = defineMeta({
    title: 'Shell/PrintLabelDialog',
    component: PrintLabelDialog,
  });
</script>

<!-- Asked before a print from a control with no form of its own starts. Print
     waits for both answers. -->
<Story name="Asked" args={{ open: true, onAnswer: () => undefined }} />

<!-- The two questions as the print dialog draws them, one answered. -->
<Story name="Fields, One Answered" asChild>
  <div class="max-w-md p-4">
    <PrintLabelFields
      value={{ projectType: 'business' }}
      onValue={() => undefined}
    />
  </div>
</Story>

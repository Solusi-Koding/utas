<script lang="ts">
  import { Loader2 } from '@lucide/svelte';
  import * as Dialog from '$lib/components/ui/dialog';
  import { Button } from '$lib/components/ui/button';

  let {
    open = $bindable(false),
    title,
    description,
    confirmLabel = 'Hapus',
    busyLabel = 'Memproses...',
    cancelLabel = 'Batal',
    variant = 'destructive',
    busy = false,
    onconfirm
  }: {
    open: boolean;
    title: string;
    description: string;
    confirmLabel?: string;
    busyLabel?: string;
    cancelLabel?: string;
    variant?: 'destructive' | 'default';
    busy?: boolean;
    onconfirm: () => void | Promise<void>;
  } = $props();

  let internalBusy = $state(false);
  const isBusy = $derived(busy || internalBusy);

  async function handleConfirm() {
    if (isBusy) return;
    internalBusy = true;
    try {
      await onconfirm();
    } finally {
      internalBusy = false;
    }
  }
</script>

<Dialog.Root
  {open}
  onOpenChange={(next) => {
    if (isBusy && !next) return;
    open = next;
  }}
>
  <Dialog.Content class="max-w-sm">
    <Dialog.Header>
      <Dialog.Title>{title}</Dialog.Title>
      <Dialog.Description>{description}</Dialog.Description>
    </Dialog.Header>
    <Dialog.Footer class="gap-2">
      <Button variant="outline" disabled={isBusy} onclick={() => (open = false)}>
        {cancelLabel}
      </Button>
      <Button {variant} disabled={isBusy} onclick={handleConfirm} class="gap-2">
        {#if isBusy}
          <Loader2 class="size-4 animate-spin" aria-hidden="true" />
          {busyLabel}
        {:else}
          {confirmLabel}
        {/if}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

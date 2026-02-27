<script lang="ts">
  import ProductView from './ProductView.svelte';
  import type { Product } from '$lib/types/product';
  let { product, onClose } = $props<{ product: Product; onClose: () => void }>();
  function onOverlayClick(e: MouseEvent) { if (e.target === e.currentTarget) onClose?.(); }
  function onOverlayKeyDown(e: KeyboardEvent) { if (e.key === 'Escape' || e.key === 'Enter' || e.key === ' ') onClose?.(); }
</script>

<div class="fixed inset-0 z-[200] flex items-center justify-center bg-black/40 p-2" role="dialog" aria-modal="true" tabindex="0" onclick={onOverlayClick} onkeydown={onOverlayKeyDown}>
  <div class="max-h-[95vh] w-full max-w-5xl overflow-auto rounded-xl bg-white p-4 shadow-xl">
    <div class="flex justify-end">
  <button class="rounded p-2 text-gray-600 hover:bg-gray-100" aria-label="Fermer" onclick={onClose}>✕</button>
    </div>
    <ProductView {product} />
  </div>
  <button class="sr-only" onclick={onClose}>Fermer</button>
</div>

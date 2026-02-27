<script lang="ts">
  import ProductView from '$lib/components/ProductView.svelte';
  import type { Product } from '$lib/types/product';
  import { onMount } from 'svelte';
  import { page } from '$app/state';

  let product = $state<Product | null>(null);
  let loading = $state(true);
  let error = $state('');

  async function load(uuid: string) {
    loading = true;
    error = '';
    product = null;
    try {
      const res = await fetch(`/api/products/${encodeURIComponent(uuid)}`);
      if (!res.ok) throw new Error('not_found');
      product = await res.json();
    } catch (e) {
      error = 'Produit introuvable';
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    const uuid = page.params.uuid as string;
    if (uuid) load(uuid);
  });

  $effect(() => {
    const uuid = page.params.uuid as string;
    if (uuid && (!product || product.uuid !== uuid) && !loading) {
      load(uuid);
    }
  });
</script>

<div class="mx-auto max-w-7xl px-2 py-4 xl:px-0">
  {#if loading}
    <div class="h-64 animate-pulse rounded-lg bg-gray-100"></div>
  {:else if error}
    <div class="rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div>
  {:else if product}
  <ProductView product={product} />
  {/if}
</div>

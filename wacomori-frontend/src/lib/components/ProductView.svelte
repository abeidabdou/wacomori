<script lang="ts">
  let { product, onBack } = $props<{ product: any; onBack?: () => void }>();

  // Build gallery list from primary + extras
  const gallery = $derived((() => {
    const list: string[] = [];
    if (product?.image_url) list.push(product.image_url);
    if (Array.isArray(product?.image_urls)) {
      for (const url of product.image_urls) {
        if (url && !list.includes(url)) list.push(url);
      }
    }
    return list;
  })());

  let active = $state(0);
  function setActive(i: number) {
    if (i < 0 || i >= gallery.length) return;
    active = i;
  }
  function prev() { setActive(active - 1); }
  function next() { setActive(active + 1); }
  
  function handleBack(e: Event) {
    e.preventDefault();
    e.stopPropagation();
    if (onBack) onBack();
  }
</script>

<div class="grid grid-cols-1 gap-6 md:grid-cols-2">
  <!-- Gallery -->
  <div class="flex flex-col gap-3">
    <div class="relative aspect-square w-full overflow-hidden rounded-lg bg-gray-100">
      {#if gallery.length > 0}
        <img src={gallery[active]} alt={product.name} class="h-full w-full object-cover" />
        {#if gallery.length > 1}
          <button type="button" class="absolute left-2 top-1/2 -translate-y-1/2 rounded bg-white/80 px-2 py-1 text-sm shadow hover:bg-white" onclick={prev} aria-label="Image précédente">‹</button>
          <button type="button" class="absolute right-2 top-1/2 -translate-y-1/2 rounded bg-white/80 px-2 py-1 text-sm shadow hover:bg-white" onclick={next} aria-label="Image suivante">›</button>
        {/if}
      {:else}
        <div class="flex h-full w-full items-center justify-center text-gray-400">Aucune image</div>
      {/if}
    </div>
    {#if gallery.length > 1}
      <div class="grid grid-cols-5 gap-2">
        {#each gallery as url, i}
          <button type="button" class="aspect-square overflow-hidden rounded border {i === active ? 'border-yellow-400' : 'border-transparent'}" onclick={() => setActive(i)} aria-label={`Voir image ${i+1}`}>
            <img src={url} alt="" class="h-full w-full object-cover" />
          </button>
        {/each}
      </div>
    {/if}
  </div>

  <!-- Details -->
  <div class="flex flex-col gap-4">
    <h1 class="break-words text-xl font-semibold text-gray-900">{product.name}</h1>
  {#if product.subcategory?.length}
      <div class="flex flex-wrap gap-2">
        {#each product.subcategory as c}
          <span class="rounded border border-gray-200 bg-gray-50 px-2 py-1 text-xs text-gray-700">{c}</span>
        {/each}
      </div>
    {/if}
    {#if product.sizes?.length}
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-sm text-gray-600">Tailles:</span>
        {#each product.sizes as s}
          <span class="rounded border border-yellow-200 bg-yellow-50 px-2 py-0.5 text-xs text-yellow-800">{s}</span>
        {/each}
      </div>
    {/if}
    {#if product.colors?.length}
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-sm text-gray-600">Couleurs:</span>
        {#each product.colors as s}
          <span class="rounded border border-yellow-200 bg-yellow-50 px-2 py-0.5 text-xs text-yellow-800">{s}</span>
        {/each}
      </div>
    {/if}
    <div class="prose max-w-none break-words prose-p:my-2 prose-p:text-gray-800">
      <p class="whitespace-pre-wrap break-words">{product.description}</p>
    </div>

    <div class="mt-2 flex gap-3">
      <button type="button" class="rounded-lg bg-yellow-500 px-4 py-2 text-white shadow hover:bg-yellow-600">Ajouter au panier</button>
      {#if onBack}
        <button type="button" onclick={handleBack} class="rounded-lg border border-gray-200 px-4 py-2 text-gray-700 hover:bg-gray-50">Retour</button>
      {:else}
        <a href="/" class="rounded-lg border border-gray-200 px-4 py-2 text-gray-700 hover:bg-gray-50">Retour</a>
      {/if}
    </div>
  </div>
</div>

<style>
  /* No extra styles */
  :global(.prose) { font-size: 0.95rem; }
</style>

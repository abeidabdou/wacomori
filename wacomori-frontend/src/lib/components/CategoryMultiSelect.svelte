<script lang="ts">
  // Reusable typeahead multi-select for categories (or any string options)
  export let value: string[] = [];
  export let options: string[] = [];
  export let placeholder: string = 'Exemple: Mode & Vêtements, Maison & jardin ...';
  export let id: string = 'categories';
  // When true, show an error state (red border)
  export let error: boolean = false;

  // Optional grouped options: { [category]: [sous-catégories] }
  // If provided and non-empty, the component will show headers and allow selecting sous-catégories.
  export let groupedOptions: Record<string, string[]> | undefined = undefined;

  let query = '';
  let showDropdown = false;
  // Index into displayItems (items can be headers or options). We only highlight option items.
  let highlightedIndex = -1;

  function clickOutside(node: HTMLElement) {
    const handleClick = (event: MouseEvent) => {
      const target = event.target as Node | null;
      if (target && !node.contains(target)) {
        showDropdown = false;
      }
    };
    document.addEventListener('click', handleClick, true);
    return {
      destroy() {
        document.removeEventListener('click', handleClick, true);
      }
    };
  }

  type DisplayItem = { kind: 'group'; group: string } | { kind: 'option'; value: string; group?: string };

  // Build the list shown in the dropdown, with optional group headers
  $: displayItems = (() => {
    const q = query.trim().toLowerCase();
    const items: DisplayItem[] = [];
    const selected = new Set(value);

    if (groupedOptions && Object.keys(groupedOptions).length > 0) {
      for (const group of Object.keys(groupedOptions)) {
        const opts = groupedOptions[group] || [];
        const groupLower = group.toLowerCase();
        const groupResults: DisplayItem[] = [];
        for (const opt of opts) {
          if (selected.has(opt)) continue;
          const ol = opt.toLowerCase();
          const matches = q === '' || ol.includes(q) || groupLower.includes(q);
          if (matches) {
            groupResults.push({ kind: 'option', value: opt, group });
          }
        }
        if (groupResults.length > 0) {
          items.push({ kind: 'group', group });
          items.push(...groupResults);
        }
      }
    } else {
      // fallback: flat options
      const opts = options || [];
      for (const opt of opts) {
        if (selected.has(opt)) continue;
        if (opt.toLowerCase().includes(q)) {
          items.push({ kind: 'option', value: opt });
        }
      }
    }
    return items;
  })();

  // Indices of selectable options (exclude group headers)
  $: optionIndices = displayItems
    .map((item, idx) => (item.kind === 'option' ? idx : -1))
    .filter((idx) => idx >= 0);

  function add(opt: string) {
    if (!opt) return;
    if (!value.includes(opt)) {
      value = [...value, opt];
    }
    query = '';
    highlightedIndex = -1;
    showDropdown = false;
  }

  function removeAt(i: number) {
    value = value.filter((_, idx) => idx !== i);
  }

  function onInputKeydown(e: KeyboardEvent) {
    switch (e.key) {
      case 'ArrowDown': {
        e.preventDefault();
        if (!showDropdown) showDropdown = true;
        if (optionIndices.length > 0) {
          const pos = optionIndices.indexOf(highlightedIndex);
          const nextPos = pos === -1 ? 0 : (pos + 1) % optionIndices.length;
          highlightedIndex = optionIndices[nextPos];
        }
        break;
      }
      case 'ArrowUp': {
        e.preventDefault();
        if (optionIndices.length > 0) {
          const pos = optionIndices.indexOf(highlightedIndex);
          const prevPos = pos === -1 ? optionIndices.length - 1 : (pos - 1 + optionIndices.length) % optionIndices.length;
          highlightedIndex = optionIndices[prevPos];
        }
        break;
      }
      case 'Enter': {
        e.preventDefault();
        if (optionIndices.length > 0) {
          const idx = highlightedIndex >= 0 ? highlightedIndex : optionIndices[0];
          const item = displayItems[idx];
          if (item && item.kind === 'option') add(item.value);
        } else {
          // No matching option: if user typed a freeform value, add it (append)
          const v = query.trim();
          if (v) add(v);
        }
        break;
      }
      case 'Escape': {
        showDropdown = false;
        break;
      }
      case 'Backspace': {
        if (query.length === 0 && value.length > 0) {
          value = value.slice(0, -1);
        }
        break;
      }
    }
  }
</script>

<div class="relative" use:clickOutside>
  <div
    class="flex min-h-[44px] w-full flex-wrap items-center gap-2 rounded-lg border p-2 text-base transition-all focus-within:ring-1 {error ? 'border-red-300 focus-within:border-red-400 focus-within:ring-red-400' : 'border-gray-200 focus-within:border-yellow-400 focus-within:ring-yellow-400'}"
  >
    {#each value as item, i}
      <span
        class="inline-flex items-center gap-1 rounded border border-yellow-200 bg-yellow-50 px-2 py-1 text-sm text-yellow-800"
      >
        {item}
        <button
          type="button"
          class="ml-1 rounded px-1 text-yellow-700 hover:bg-yellow-100 hover:text-yellow-900"
          aria-label={`Supprimer ${item}`}
          on:click={() => removeAt(i)}
        >
          &times;
        </button>
      </span>
    {/each}
    <input
      {id}
      type="text"
  class="flex-1 min-w-[140px] border-0 px-2 py-1 text-sm placeholder-gray-400 focus:outline-none focus:ring-0"
      {placeholder}
  aria-invalid={error}
      bind:value={query}
      on:focus={() => (showDropdown = true)}
      on:input={() => {
        showDropdown = true;
        highlightedIndex = -1;
      }}
      on:keydown={onInputKeydown}
      role="combobox"
      aria-expanded={showDropdown}
      aria-controls={`${id}-listbox`}
      autocomplete="off"
    />
  </div>

  {#if showDropdown}
    <ul
      id={`${id}-listbox`}
      role="listbox"
      class="absolute z-10 mt-1 max-h-56 w-full overflow-auto rounded-md border border-gray-200 bg-white shadow-lg"
    >
      {#if optionIndices.length === 0}
        <li class="px-3 py-2 text-sm text-gray-500">Aucun résultat</li>
      {:else}
        {#each displayItems as item, idx}
          {#if item.kind === 'group'}
            <li class="sticky top-0 z-0 bg-white px-3 py-1 text-xs font-medium text-gray-500" role="presentation">
              {item.group}
            </li>
          {:else}
            <li
              id={`${id}-opt-` + idx}
              role="option"
              class="cursor-pointer px-3 py-2 text-sm hover:bg-yellow-50 {idx === highlightedIndex ? 'bg-yellow-100' : ''}"
              aria-selected={idx === highlightedIndex}
              on:mousedown|preventDefault={() => add(item.value)}
            >
              {#if item.group}
                <span class="mr-2 inline-block rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-600">{item.group}</span>
              {/if}
              {item.value}
            </li>
          {/if}
        {/each}
      {/if}
    </ul>
  {/if}
</div>

<style>
  /* No component-scoped styles beyond utility classes for now. */
</style>

<script lang="ts" context="module">
	export type LocationItem = { island: string; city: string };
</script>

<script lang="ts">
	export let value: LocationItem[] = [];
	export let islands: string[] = [];
	export let citiesByIsland: Record<string, string[]> = {};
	export let id: string = 'locations';
	export let error: boolean = false;

	let islandQuery = '';
	let selectedIsland: string = '';
	let showIslandDropdown = false;
	let highlightedIslandIndex = -1;

	let cityQuery = '';
	let showCityDropdown = false;
	let highlightedCityIndex = -1;

	function clickOutside(node: HTMLElement) {
		const handleClick = (event: MouseEvent) => {
			const target = event.target as Node | null;
			if (target && !node.contains(target)) {
				showIslandDropdown = false;
				showCityDropdown = false;
			}
		};
		document.addEventListener('click', handleClick, true);
		return {
			destroy() {
				document.removeEventListener('click', handleClick, true);
			}
		};
	}

	$: filteredIslands = islands
		.filter((isl) => isl.toLowerCase().includes(islandQuery.trim().toLowerCase()))
		.slice(0, 50);

	$: availableCities = selectedIsland ? (citiesByIsland[selectedIsland] ?? []) : [];
	$: filteredCities = availableCities
		.filter((c) => c.toLowerCase().includes(cityQuery.trim().toLowerCase()))
		.slice(0, 100);

	function isSelected(item: LocationItem) {
		return value.some((v) => v.island === item.island && v.city === item.city);
	}

	function addPair(island: string, city: string) {
		if (!island || !city) return;
		const pair = { island, city };
		if (!isSelected(pair)) {
			value = [...value, pair];
		}
		// reset city, keep island for faster multi-adds in the same island
		cityQuery = '';
		highlightedCityIndex = -1;
		showCityDropdown = false;
	}

	function removeAt(i: number) {
		value = value.filter((_, idx) => idx !== i);
	}

	function onIslandKeydown(e: KeyboardEvent) {
		switch (e.key) {
			case 'ArrowDown':
				e.preventDefault();
				if (!showIslandDropdown) showIslandDropdown = true;
				if (filteredIslands.length > 0) {
					highlightedIslandIndex = (highlightedIslandIndex + 1) % filteredIslands.length;
				}
				break;
			case 'ArrowUp':
				e.preventDefault();
				if (filteredIslands.length > 0) {
					highlightedIslandIndex =
						highlightedIslandIndex <= 0 ? filteredIslands.length - 1 : highlightedIslandIndex - 1;
				}
				break;
			case 'Enter': 
				e.preventDefault();
				if (filteredIslands.length > 0) {
					selectedIsland =
						highlightedIslandIndex >= 0
							? filteredIslands[highlightedIslandIndex]
							: filteredIslands[0];
					islandQuery = selectedIsland;
					showIslandDropdown = false;
					highlightedIslandIndex = -1;
					// After choosing island, focus city input next tick
					const el = document.getElementById(`${id}-city-input`) as HTMLInputElement | null;
					el?.focus();
				}
				break;
			case 'Escape':
				showIslandDropdown = false;
				break;
		}
	}

	function onCityKeydown(e: KeyboardEvent) {
		switch (e.key) {
			case 'ArrowDown':
				e.preventDefault();
				if (!showCityDropdown) showCityDropdown = true;
				if (filteredCities.length > 0) {
					highlightedCityIndex = (highlightedCityIndex + 1) % filteredCities.length;
				}
				break;
			case 'ArrowUp':
				e.preventDefault();
				if (filteredCities.length > 0) {
					highlightedCityIndex =
						highlightedCityIndex <= 0 ? filteredCities.length - 1 : highlightedCityIndex - 1;
				}
				break;
			case 'Enter':
				e.preventDefault();
				if (filteredCities.length > 0 && selectedIsland) {
					const city =
						highlightedCityIndex >= 0 ? filteredCities[highlightedCityIndex] : filteredCities[0];
					addPair(selectedIsland, city);
				}
				break;
			case 'Escape':
				showCityDropdown = false;
				break;
			case 'Backspace':
				if (cityQuery.length === 0 && value.length > 0) {
					value = value.slice(0, -1);
				}
				break;
		}
	}
</script>

<div class="relative" use:clickOutside>
	<!-- Inputs -->
	<div class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-2">
		<!-- Island typeahead -->
		<div class="relative">
			<input
				id={`${id}-island-input`}
				type="text"
				class="w-full rounded-lg border px-3 py-2 text-base placeholder-gray-400 transition-all focus:outline-none focus:ring-1 {error ? 'border-red-300 focus:border-red-400 focus:ring-red-400' : 'border-gray-200 focus:border-blue-400 focus:ring-blue-400'}"
				placeholder="Île"
				bind:value={islandQuery}
				aria-invalid={error}
				on:focus={() => (showIslandDropdown = true)}
				on:input={() => {
					showIslandDropdown = true;
					highlightedIslandIndex = -1;
					selectedIsland = '';
				}}
				on:keydown={onIslandKeydown}
				role="combobox"
				aria-expanded={showIslandDropdown}
				aria-controls={`${id}-island-listbox`}
				autocomplete="off"
			/>
			{#if showIslandDropdown}
				<ul
					id={`${id}-island-listbox`}
					role="listbox"
					class="absolute z-10 mt-1 max-h-56 w-full overflow-auto rounded-md border border-gray-200 bg-white shadow-lg"
				>
					{#if filteredIslands.length === 0}
						<li class="px-3 py-2 text-sm text-gray-500">Aucun résultat</li>
					{:else}
						{#each filteredIslands as isl, idx}
							<li
								id={`${id}-island-opt-` + idx}
								role="option"
								class="cursor-pointer px-3 py-2 text-sm hover:bg-blue-50"
								class:bg-blue-100={idx === highlightedIslandIndex}
								aria-selected={idx === highlightedIslandIndex}
								on:mousedown|preventDefault={() => {
									selectedIsland = isl;
									islandQuery = isl;
									showIslandDropdown = false;
									highlightedIslandIndex = -1;
									const el = document.getElementById(`${id}-city-input`) as HTMLInputElement | null;
									el?.focus();
								}}
							>
								{isl}
							</li>
						{/each}
					{/if}
				</ul>
			{/if}
		</div>

		<!-- City typeahead -->
		<div class="relative">
			<input
				id={`${id}-city-input`}
				type="text"
				class="w-full rounded-lg border px-3 py-2 text-base placeholder-gray-400 transition-all focus:outline-none focus:ring-1 disabled:cursor-not-allowed disabled:bg-gray-50 {error ? 'border-red-300 focus:border-red-400 focus:ring-red-400' : 'border-gray-200 focus:border-blue-400 focus:ring-blue-400'}"
				placeholder="Ville/Village"
				bind:value={cityQuery}
				disabled={!selectedIsland}
				aria-invalid={error}
				on:focus={() => (showCityDropdown = true)}
				on:input={() => {
					showCityDropdown = true;
					highlightedCityIndex = -1;
				}}
				on:keydown={onCityKeydown}
				role="combobox"
				aria-expanded={showCityDropdown}
				aria-controls={`${id}-city-listbox`}
				autocomplete="off"
			/>
			{#if showCityDropdown}
				<ul
					id={`${id}-city-listbox`}
					role="listbox"
					class="absolute z-10 mt-1 max-h-56 w-full overflow-auto rounded-md border border-gray-200 bg-white shadow-lg"
				>
					{#if !selectedIsland}
						<li class="px-3 py-2 text-sm text-gray-500">Choisissez d'abord une île</li>
					{:else if filteredCities.length === 0}
						<li class="px-3 py-2 text-sm text-gray-500">Aucun résultat</li>
					{:else}
						{#each filteredCities as city, idx}
							<li
								id={`${id}-city-opt-` + idx}
								role="option"
								class="cursor-pointer px-3 py-2 text-sm hover:bg-blue-50"
								class:bg-blue-100={idx === highlightedCityIndex}
								aria-selected={idx === highlightedCityIndex}
								on:mousedown|preventDefault={() => addPair(selectedIsland, city)}
							>
								{city}
							</li>
						{/each}
					{/if}
				</ul>
			{/if}
		</div>
	</div>
	<!-- Chips -->
	<div
		class="flex min-h-[44px] w-full flex-wrap items-center gap-2 border-none p-2 pt-5 text-base"
	>
		{#each value as loc, i}
			<span
				class="inline-flex items-center gap-1 rounded border border-blue-200 bg-blue-50 px-2 py-1 text-sm text-blue-800"
			>
				{loc.island} - {loc.city}
				<button
					type="button"
					class="ml-1 rounded px-1 text-blue-700 hover:bg-blue-100 hover:text-blue-900"
					aria-label={`Supprimer ${loc.island} - ${loc.city}`}
					on:click={() => removeAt(i)}
				>
					&times;
				</button>
			</span>
		{/each}
	</div>
</div>

<style>
	/* Utility-first via Tailwind; no extra styles. */
</style>

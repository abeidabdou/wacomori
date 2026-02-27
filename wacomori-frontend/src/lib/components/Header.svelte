<script lang="ts">
	import { goto } from '$app/navigation';
	let search = $state('');

	type Suggestion = { uuid: string; name: string; image_url?: string };
	let suggestions: Suggestion[] = $state([]);
	let showSuggestions = $state(false);
	let loadingSuggestions = $state(false);
	let suggestTimer: number | null = null;
	let inputFocused = $state(false);
	let activeIndex = $state(0); // 0 = "search for ..." row, >0 = suggestion index + 1

	async function fetchSuggestions(q: string) {
		try {
			loadingSuggestions = true;
			const url = new URL('/api/list-products/home', window.location.origin);
			url.searchParams.set('page', '1');
			url.searchParams.set('limit', '5');
			url.searchParams.set('search', q);
			const res = await fetch(url.toString());
			if (!res.ok) {
				suggestions = [];
				return;
			}
			const data = await res.json();
			suggestions = Array.isArray(data.products) ? data.products.slice(0, 5) : [];
			// Keep dropdown open while there's a query; we don't force-close when there are zero suggestions
		} catch {
			suggestions = [];
		} finally {
			loadingSuggestions = false;
		}
	}

	function scheduleSuggest(q: string) {
		if (suggestTimer) clearTimeout(suggestTimer);
		if (!q) {
			suggestions = [];
			showSuggestions = false;
			return;
		}
		suggestTimer = setTimeout(() => fetchSuggestions(q), 200);
	}

	function onInput(e: Event) {
		const target = e.target as HTMLInputElement;
		search = target.value;
		const q = search.trim();
		scheduleSuggest(q);
		// Show dropdown as soon as user types, even if suggestions are still loading
		showSuggestions = !!q;
		activeIndex = 0;
	}

	function handleSearch(e: Event) {
		e.preventDefault();
		const q = search.trim();
		if (q) goto(`/?search=${encodeURIComponent(q)}`);
		else goto(`/`);
	}

	function handleDirectSearch() {
		const q = search.trim();
		if (q) goto(`/?search=${encodeURIComponent(q)}`);
		else goto(`/`);
	}

	function onFocus() {
		inputFocused = true;
		showSuggestions = !!search.trim();
	}
	function onBlur() {
		// Delay to allow clicks on items
		setTimeout(() => {
			inputFocused = false;
			showSuggestions = false;
		}, 120);
	}

	function goToSuggestion(s: Suggestion) {
		goto(`/produit/${s.uuid}`);
	}

	function onKeyDown(e: KeyboardEvent) {
		if (!showSuggestions) return;
		const count = 1 + suggestions.length; // search row + suggestions
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			activeIndex = (activeIndex + 1) % count;
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			activeIndex = (activeIndex - 1 + count) % count;
		} else if (e.key === 'Enter') {
			// Enter activates current item
			if (activeIndex === 0) handleDirectSearch();
			else {
				const s = suggestions[activeIndex - 1];
				if (s) goToSuggestion(s);
			}
		} else if (e.key === 'Escape') {
			showSuggestions = false;
		}
	}

	import WacomoriLogo from '$lib/images/wacomori.png?enhanced';
	import ShoppingCart from '$lib/wacomori-icons/shopping-cart.svg?component';
	import Shop from '$lib/wacomori-icons/shop.svg?component';
	import Account from '$lib/wacomori-icons/account.svg?component';
	import Search from '$lib/wacomori-icons/search.svg?component';
</script>

<nav class="w-full bg-white py-4 text-base">
	<div
		class="container mx-auto flex flex-col items-center gap-2 px-4 md:flex-row md:gap-6 lg:justify-between"
	>
		<!-- Logo/Home button (text only) -->
		<a href="/" aria-label="Accueil">
			<enhanced:img src={WacomoriLogo} alt="Wacomori logo in full" class="h-8 w-auto" />
		</a>

		<!-- Navigation buttons -->
		<div class="flex gap-4 pt-2 lg:gap-10">
			<!-- Seller button -->
			<a
				href={typeof window !== 'undefined' ? window.location.origin.replace(/:\d+$/, ':5174') : 'http://localhost:5174'}
				aria-label="Vendre"
				class="flex gap-2 font-medium text-gray-700 hover:fill-yellow-500 hover:text-yellow-800"
			>
				<Shop class="h-6 w-6" />
				<span>Vendre</span>
			</a>

			<!-- Cart -->
			<a
				href="/panier"
				aria-label="Panier"
				class="flex gap-2 font-medium text-gray-700 hover:fill-yellow-500 hover:text-yellow-800"
			>
				<ShoppingCart class="h-6 w-6" />
				<span>Panier</span>
			</a>

			<!-- Account/Profile -->
			<a
				href="/compte"
				aria-label="Compte"
				class="flex gap-2 font-medium text-gray-700 hover:fill-yellow-500 hover:text-yellow-800"
			>
				<Account class="h-6 w-6" />
				<span>Compte</span>
			</a>
		</div>

		<!-- Search bar: below nav on small screens, right on desktop -->
		<form class="relative pt-2 w-full md:w-80" onsubmit={handleSearch}>
			<input
				type="text"
				placeholder="Rechercher des produits..."
				value={search}
				oninput={onInput}
				onfocus={onFocus}
				onblur={onBlur}
				onkeydown={onKeyDown}
				role="combobox"
				aria-haspopup="listbox"
				aria-autocomplete="list"
				aria-controls="search-suggestions"
				aria-expanded={showSuggestions}
				aria-activedescendant={showSuggestions ? (activeIndex === 0 ? 'opt-search' : `opt-sugg-${activeIndex - 1}`) : undefined}
				class="w-full rounded border-gray-300 bg-white text-sm focus:outline-none focus:ring-0"
			/>
			{#if search.trim().length > 0}
				<button
					type="button"
					aria-label="Effacer la recherche"
					class="absolute right-10 top-4 text-gray-400 hover:text-gray-600"
					onclick={() => { search = ''; suggestions = []; showSuggestions = false; activeIndex = 0; }}
				>
					&times;
				</button>
			{/if}
			<button
				type="submit"
				aria-label="Rechercher"
				class="absolute right-2 top-4 hover:text-yellow-500 cursor-pointer"
			>
				<Search class="h-6 w-6" />
			</button>

	    {#if showSuggestions}
				<div id="search-suggestions" class="absolute left-0 right-0 top-full z-50 mt-1 rounded-lg border border-gray-200 bg-white shadow" role="listbox" aria-label="Suggestions de recherche">
		    <div
		    	id="opt-search"
		    	role="option"
		    	class="flex w-full cursor-pointer items-center gap-2 px-3 py-2 text-sm text-gray-700 hover:bg-gray-50 {activeIndex === 0 ? 'bg-yellow-50' : ''}"
		    	aria-selected={activeIndex === 0}
		    	tabindex="-1"
		    	onclick={handleDirectSearch}
		    	onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') handleDirectSearch(); }}
		    >
						<Search class="h-4 w-4" />
						<span>Rechercher: {search.trim()}</span>
					</div>
					{#if loadingSuggestions}
						<div class="px-3 py-2 text-xs text-gray-500">Recherche...</div>
					{:else if suggestions.length === 0}
						<div class="px-3 py-2 text-xs text-gray-500">Aucune suggestion</div>
					{:else}
						{#each suggestions as s, i}
							<div
								id={`opt-sugg-${i}`}
								role="option"
								class="flex w-full cursor-pointer items-center gap-3 px-3 py-2 text-left text-sm hover:bg-gray-50 {activeIndex === i + 1 ? 'bg-yellow-50' : ''}"
								aria-selected={activeIndex === i + 1}
								tabindex="-1"
								onmouseenter={() => (activeIndex = i + 1)}
								onclick={() => goToSuggestion(s)}
								onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') goToSuggestion(s); }}
							>
								{#if s.image_url}
									<img src={s.image_url} alt="" class="h-8 w-8 rounded object-cover" />
								{:else}
									<div class="h-8 w-8 rounded bg-gray-100"></div>
								{/if}
								<span class="line-clamp-1 text-gray-700">{s.name}</span>
							</div>
						{/each}
					{/if}
				</div>
			{/if}
		</form>
	</div>
</nav>

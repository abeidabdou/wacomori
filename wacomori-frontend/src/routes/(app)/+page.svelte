<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import ProductView from '$lib/components/ProductView.svelte';
	import ShoppingCart from '$lib/wacomori-icons/shopping-cart.svg?component';
	import BannerImage from '$lib/images/baniere-image.png?enhanced';
	import { sousCategories } from '$lib/components/categories';
	import { get } from 'svelte/store';

	import type { Product } from '$lib/types/product';

	type ProductsResponse = {
		products: Product[];
		page: number;
		limit: number;
		total: number;
		has_more: boolean;
	};

	let products = $state<Product[]>([]);
	let loading = $state(true);
	let loadingMore = $state(false);
	let errorMsg = $state('');
	let currentPage = $state(1);
	let hasMore = $state(false);
	let total = $state(0);
	let limit = $state(20);
	let refreshing = $state(false);

	// Category filtering
	let selectedCategory = $state<string | null>(null);
	let expandedCategory = $state<string | null>(null);
	let dropdownPos = $state<{ left: number; top: number; minWidth: number }>({ left: 0, top: 0, minWidth: 220 });
	let dropdownAnchorEl: HTMLElement | null = null;
	let dropdownPanelEl = $state<HTMLElement | null>(null);
	let categoriesScroller: HTMLElement | null = null;

	function updateDropdownPos() {
		if (!expandedCategory || !dropdownAnchorEl) return;
		const rect = dropdownAnchorEl.getBoundingClientRect();
		const minWidth = Math.max(220, rect.width);
		const padding = 8;
		const maxLeft = Math.max(padding, window.innerWidth - minWidth - padding);
		const left = Math.min(Math.max(rect.left, padding), maxLeft);
		const top = rect.bottom + 6;
		dropdownPos = { left, top, minWidth };
	}

	function closeDropdown() {
		expandedCategory = null;
		dropdownAnchorEl = null;
	}

	// Search state
	let searchQuery = $state('');
	let selectedSubcategories = $state<string[]>([]);

	// Filters active?
	const hasSearch = $derived(!!searchQuery.trim());
	const hasActiveFilter = $derived(hasSearch || !!selectedCategory || selectedSubcategories.length > 0);

	// Skeleton placeholders count
	const SKELETONS = Array.from({ length: 6 });

	// Modal state: open product inline via ?produit=UUID while staying on home; supports refresh/share
	let modalProduct = $state<Product | null>(null);
	let modalOpen = $state(false);
	let modalLoading = $state(false);
	let modalError = $state('');

	// Navigate to product by pushing URL - effect will handle opening modal
	function navigateToProduct(uuid: string) {
		const url = new URL(window.location.href);
		url.searchParams.set('produit', uuid);
		goto(url.pathname + url.search, { keepFocus: true, noScroll: true });
	}

	// Fetch and display product (called by effect when URL changes)
	async function openProductModal(uuid: string) {
		try {
			modalLoading = true;
			modalError = '';
			modalProduct = null;
			const res = await fetch(`/api/products/${encodeURIComponent(uuid)}`);
			if (!res.ok) throw new Error('not_found');
			modalProduct = await res.json();
			modalOpen = true;
		} catch (e) {
			modalError = 'Produit introuvable';
			modalOpen = true;
		} finally {
			modalLoading = false;
		}
	}

	function closeProductModal() {
		modalOpen = false;
		modalProduct = null;
		// Go back in history to close modal (removes produit param)
		window.history.back();
	}

	async function fetchProducts(page = 1, append = false) {
		try {
			if (page === 1) loading = true;
			else loadingMore = true;

			const url = new URL('/api/list-products/home', window.location.origin);
			url.searchParams.set('page', String(page));
			url.searchParams.set('limit', String(limit));
			if (searchQuery.trim()) url.searchParams.set('search', searchQuery.trim());
			const sc = get(sousCategories) as Record<string, string[]>;
			if (selectedSubcategories.length > 0) {
				// When user selected specific subcategories, only send those (no category param)
				url.searchParams.set('subcategories', selectedSubcategories.join('|'));
			} else if (selectedCategory) {
				// Derive all subcategories for this category so backend can match by subcategory names
				const allSubs = (sc[selectedCategory] || []).filter(Boolean);
				if (allSubs.length > 0) {
					url.searchParams.set('subcategories', allSubs.join('|'));
				}
			}

			const res = await fetch(url.toString());
			if (!res.ok) {
				const err = await res.json().catch(() => ({}));
				throw new Error(err.error || 'Erreur lors du chargement des produits');
			}

			const data: ProductsResponse = await res.json();
			products = append ? [...products, ...data.products] : data.products;
			currentPage = data.page;
			hasMore = data.has_more;
			total = data.total;
			errorMsg = '';
		} catch (e) {
			console.error(e);
			if (!append) products = [];
			errorMsg = 'Impossible de charger les produits';
			hasMore = false;
			total = 0;
		} finally {
			loading = false;
			loadingMore = false;
			if (page === 1) refreshing = false;
		}
	}

	async function loadMore() {
		if (hasMore && !loadingMore) {
			await fetchProducts(currentPage + 1, true);
		}
	}

	onMount(() => {
		// Initialize search + filters from URL
		try {
			const params = new URLSearchParams(window.location.search);
			const q = params.get('search')?.trim() || '';
			if (q) searchQuery = q;
			const cat = params.get('category');
			const subs = params.get('subcategories');
			selectedCategory = cat || null;
			selectedSubcategories = subs ? subs.split('|').filter(Boolean) : [];
		} catch {}
		// Modal will be opened by the effect watching URL params
		fetchProducts(1, false);
		const onWindowScroll = (evt: Event) => {
			// Ignore scrolls that originate inside the dropdown panel
			const target = evt.target as Node | null;
			if (expandedCategory && dropdownPanelEl && target && dropdownPanelEl.contains(target)) {
				return;
			}
			closeDropdown();
		};
		const onResize = () => updateDropdownPos();
		window.addEventListener('scroll', onWindowScroll, true);
		window.addEventListener('resize', onResize);
		const onCatScroll = () => closeDropdown();
		categoriesScroller?.addEventListener('scroll', onCatScroll);
		return () => {
			window.removeEventListener('scroll', onWindowScroll, true);
			window.removeEventListener('resize', onResize);
			categoriesScroller?.removeEventListener('scroll', onCatScroll);
		};
	});
    
	// React to URL search param changes via SvelteKit $page store
	$effect(() => {
		const url = page.url;
		const q = url.searchParams.get('search')?.trim() || '';
		if (q !== searchQuery) {
			searchQuery = q;
			currentPage = 1;
			refreshing = true;
			fetchProducts(1, false);
		}
	// react to produit param changes
	const pid = url.searchParams.get('produit')?.trim() || '';
		if (pid && (!modalProduct || modalProduct.uuid !== pid) && !modalLoading) {
			void openProductModal(pid);
		} else if (!pid && modalOpen) {
			modalOpen = false;
		}
	});

	function addToPanier(p: Product) {
		try {
			// Minimal local storage-based panier for now
			const raw = typeof localStorage !== 'undefined' ? localStorage.getItem('panier') : null;
			const items: string[] = raw ? JSON.parse(raw) : [];
			if (!items.includes(p.uuid)) items.push(p.uuid);
			localStorage.setItem('panier', JSON.stringify(items));
		} catch (e) {
			console.error('Failed to add to panier:', e);
		}
	}

	function syncFiltersToUrl() {
		try {
			const url = new URL(window.location.href);
			if (selectedCategory) url.searchParams.set('category', selectedCategory);
			else url.searchParams.delete('category');
			if (selectedSubcategories.length > 0) url.searchParams.set('subcategories', selectedSubcategories.join('|'));
			else url.searchParams.delete('subcategories');
			goto(`${url.pathname}?${url.searchParams.toString()}`, { replaceState: true, keepFocus: true, noScroll: true });
		} catch {}
	}

	function onCategoryClick(cat: string) {
		selectedCategory = cat;
		// Do not auto-select all subcategories; let users pick precisely
		selectedSubcategories = [];
		expandedCategory = null;
		currentPage = 1;
		refreshing = true;
		syncFiltersToUrl();
		fetchProducts(1, false);
	}

	function toggleCategoryDropdown(cat: string, e?: MouseEvent) {
		if (expandedCategory === cat) {
			expandedCategory = null;
			dropdownAnchorEl = null;
			return;
		}
		const target = (e?.currentTarget as HTMLElement) || null;
		const host = target?.closest('[data-cat-chip]') as HTMLElement | null;
		dropdownAnchorEl = host || target;
		expandedCategory = cat;
		updateDropdownPos();
	}

	let subFilterDebounce: number | null = null;
	function onToggleSubcategory(sub: string) {
		if (selectedSubcategories.includes(sub)) {
			selectedSubcategories = selectedSubcategories.filter((s) => s !== sub);
		} else {
			selectedSubcategories = [...selectedSubcategories, sub];
		}
		// Keep selectedCategory aligned with parent of this sub if not set
		if (!selectedCategory) {
			// Try to infer category
			const sc = get(sousCategories) as Record<string, string[]>;
			for (const [cat, list] of Object.entries(sc)) {
				if (list.includes(sub)) {
					selectedCategory = cat;
					break;
				}
			}
		}
		// Debounced fetch
		if (subFilterDebounce) clearTimeout(subFilterDebounce);
		subFilterDebounce = setTimeout(() => {
			refreshing = true;
			currentPage = 1;
			syncFiltersToUrl();
			fetchProducts(1, false);
		}, 200);
	}

	function clearFilters() {
		selectedCategory = null;
		selectedSubcategories = [];
		expandedCategory = null;
		currentPage = 1;
		refreshing = true;
		syncFiltersToUrl();
		fetchProducts(1, false);
	}
</script>

<div class="mx-auto">
	<!-- Hero / Banner -->
	<section
		class="relative flex h-60 w-full items-center justify-center overflow-hidden bg-gradient-to-r from-white via-yellow-600 to-white p-6 sm:p-8"
	>
		<div class="flex items-center justify-center gap-6">
			<div class="text-center">
				<enhanced:img
					src={BannerImage}
					alt="afro-americain-avec-des-sacs-en-papier"
					class="absolute top-0 z-0"
				/>
				<div class="relative z-20">
					<h1 class="mt-3 text-3xl font-extrabold text-white sm:text-4xl">
						La marketplace des comoriens
					</h1>
					<p class="mt-2 text-sm font-medium text-white">
						Parcourez les dernières arrivées, trouvez des idées et soutenez des vendeurs ou
						devenez-en un.
					</p>
				</div>
			</div>
		</div>
	</section>

	{#if errorMsg}
		<div class="mx-auto max-w-7xl mb-4 bg-red-50 p-3 text-sm text-red-700">
			{errorMsg}
		</div>
	{/if}

	<!-- Categories bar: horizontally scrollable with dropdown arrows -->
	<div class="mx-auto max-w-7xl px-2 xl:px-0">
		<div class="flex items-center gap-2 py-3">
			<div class="flex-1 overflow-x-auto overflow-y-visible no-scrollbar" bind:this={categoriesScroller} onscroll={closeDropdown}>
				<div class="flex w-max gap-2">
					{#each Object.keys($sousCategories || {}) as cat}
						<div class="relative" data-cat-chip>
							<div class="flex items-center gap-1">
								<button
									class="whitespace-nowrap rounded-full border px-3 py-1 text-[13px] sm:text-[15px] transition-colors {selectedCategory === cat ? 'border-yellow-500 bg-yellow-50 text-yellow-800' : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50'}"
									onclick={() => onCategoryClick(cat)}
								>
									{cat}
								</button>
								{#if selectedCategory === cat}
									<button
										class="rounded-full border border-gray-200 bg-white px-2 py-1 text-xs text-gray-600 hover:bg-gray-50"
										aria-label={`Réinitialiser ${cat}`}
										onclick={clearFilters}
									>
										&times;
									</button>
								{/if}
								<button
									class="rounded-full border border-gray-200 bg-white p-1 text-gray-600 hover:bg-gray-50"
									aria-label={`Voir sous-catégories de ${cat}`}
									onclick={(e) => toggleCategoryDropdown(cat, e)}
								>
									<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" class="h-4 w-4 {expandedCategory===cat ? 'rotate-180' : ''}"><path fill-rule="evenodd" d="M12 14.5a.75.75 0 0 1-.53-.22l-5.25-5.25a.75.75 0 1 1 1.06-1.06L12 12.69l4.72-4.72a.75.75 0 1 1 1.06 1.06l-5.25 5.25a.75.75 0 0 1-.53.22Z" clip-rule="evenodd"/></svg>
								</button>
							</div>
						</div>
					{/each}
				</div>
			</div>
		</div>
		<!-- Active filters chips and results count -->
		<div class="flex flex-wrap items-center justify-between gap-2 px-1 pb-2">
			<div class="flex flex-wrap items-center gap-2">
				{#if hasSearch}
					<span class="inline-flex items-center gap-2 rounded-full border border-gray-200 bg-white px-3 py-1 text-sm text-gray-700">
						Recherche: <em class="not-italic text-gray-900">{searchQuery}</em>
						<button class="ml-1 text-gray-500 hover:text-gray-700" aria-label="Effacer la recherche" onclick={() => goto('/')}>×</button>
					</span>
				{/if}
				{#if selectedCategory}
					<span class="inline-flex items-center gap-2 rounded-full border border-yellow-300 bg-yellow-50 px-3 py-1 text-sm text-yellow-800">
						{selectedCategory}
						<button class="ml-1 text-yellow-700 hover:text-yellow-900" aria-label="Effacer la catégorie" onclick={() => { selectedCategory = null; selectedSubcategories = []; currentPage = 1; refreshing = true; syncFiltersToUrl(); fetchProducts(1, false); }}>×</button>
					</span>
				{/if}
				{#each selectedSubcategories as sub (sub)}
					<span class="inline-flex items-center gap-2 rounded-full border border-gray-200 bg-white px-3 py-1 text-sm text-gray-700">
						{sub}
						<button class="ml-1 text-gray-500 hover:text-gray-700" aria-label={`Retirer ${sub}`} onclick={() => onToggleSubcategory(sub)}>×</button>
					</span>
				{/each}
				{#if hasSearch && (selectedCategory || selectedSubcategories.length > 0)}
					<button class="inline-flex items-center rounded border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50" onclick={clearFilters}>Effacer tout</button>
				{/if}
			</div>
			{#if !loading && hasActiveFilter}
				<div class="text-sm text-gray-600">{total} résultat{total>1?'s':''}</div>
			{/if}
		</div>
	</div>

<!-- Global subcategories dropdown (fixed overlay) -->
{#if expandedCategory}
	<div
		class="fixed inset-0 z-[100]"
		role="button"
		tabindex="0"
		aria-label="Fermer le menu des sous-catégories"
		onclick={() => { expandedCategory = null; dropdownAnchorEl = null; }}
		onkeydown={(e) => { if (e.key === 'Escape' || e.key === 'Enter' || e.key === ' ') { expandedCategory = null; dropdownAnchorEl = null; } }}
	>
		<div
			class="absolute rounded-lg border border-gray-200 bg-white p-2 shadow-lg"
			style={`left:${dropdownPos.left}px;top:${dropdownPos.top}px;min-width:${dropdownPos.minWidth}px`}
			bind:this={dropdownPanelEl}
			role="dialog"
			aria-modal="true"
			tabindex="-1"
			onclick={(e) => e.stopPropagation()}
			onkeydown={(e) => e.stopPropagation()}
		>
			<div class="max-h-64 overflow-y-auto pr-1">
				{#each (($sousCategories as Record<string, string[]>)[expandedCategory] || []) as sub}
					<label class="flex cursor-pointer items-center gap-2 rounded px-2 py-1 text-sm hover:bg-yellow-50">
						<input type="checkbox" class="rounded border-gray-300 text-yellow-600 focus:ring-yellow-500" checked={selectedSubcategories.includes(sub)} onchange={() => onToggleSubcategory(sub)} />
						<span class="line-clamp-1">{sub}</span>
					</label>
				{/each}
			</div>
		</div>
	</div>
{/if}

	{#if loading && (products.length === 0 || refreshing)}
		<!-- Skeleton grid while loading initial products -->
		<div class="mx-auto max-w-7xl grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 px-2 xl:px-0">
			{#each SKELETONS as _, i}
				<div class="group relative overflow-hidden rounded-lg bg-white">
					<div class="relative aspect-[3/4] overflow-hidden rounded-lg bg-gray-100 animate-pulse">
						<!-- Placeholder for the add-to-cart button position -->
						<div class="absolute bottom-2 right-2 h-9 w-9 rounded-full border border-gray-200 bg-white shadow"></div>
					</div>
					<div class="p-2 pt-3">
						<div class="h-3 w-4/5 rounded bg-gray-200 animate-pulse"></div>
					</div>
				</div>
			{/each}
		</div>
	{:else}
		{#if products.length === 0 && hasActiveFilter}
			<div class="mx-auto max-w-7xl px-2 xl:px-0 my-6">
				<div class="rounded-lg border border-gray-200 bg-white p-6 text-center">
					<p class="text-sm sm:text-base text-gray-700 font-medium">
						{hasSearch ? 'Aucun produit ne correspond à votre recherche pour le moment.' : 'Aucun produit ne correspond à vos filtres pour le moment.'}
					</p>
					{#if hasSearch}
						<button class="mt-3 inline-flex items-center rounded border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50" onclick={() => goto('/')}>Effacer la recherche</button>
					{:else}
						<button class="mt-3 inline-flex items-center rounded border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50" onclick={clearFilters}>Effacer les filtres</button>
					{/if}
				</div>
			</div>
		{:else}
			<!-- Products grid styled like seller-dashboard cards -->
			<div class="mx-auto max-w-7xl grid grid-cols-2 gap-3 mb-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 px-2 xl:px-0">
				{#each products as p (p.uuid)}
					<div class="group relative overflow-hidden rounded-lg bg-white">
						<!-- Product Image -->
						<div class="relative aspect-[3/4] overflow-hidden rounded-lg bg-gray-50">
							{#if p.image_url}
								<img src={p.image_url} alt={p.name} class="h-full w-full object-cover transition-transform group-hover:scale-105" loading="lazy" />
							{:else}
								<div class="flex h-full items-center justify-center"><span class="text-gray-300">Aperçu</span></div>
							{/if}

							<!-- Click-through layer opens modal and updates URL -->
						<button type="button" aria-label={p.name} class="absolute inset-0 z-0" onclick={() => navigateToProduct(p.uuid)}></button>
							<!-- Add to cart button -->
							<button type="button" class="absolute bottom-2 right-2 z-10 rounded-full bg-white p-2 text-yellow-600 opacity-100 shadow border border-gray-200 hover:bg-yellow-50 focus:outline-none focus:ring-2 focus:ring-yellow-500 focus:ring-offset-2" title="Ajouter au panier" onclick={() => addToPanier(p)}>
								<ShoppingCart class="h-4 w-4" />
							</button>
						</div>

						<!-- Product Details -->
						<div class="p-2 pt-3">
							<h3 class="line-clamp-2 text-xs font-bold leading-tight text-gray-600"><a href={`/produit/${p.uuid}`}>{p.name}</a></h3>
						</div>
					</div>
				{/each}
			</div>
		{/if}

		{#if loadingMore}
			<!-- Additional skeletons during load more -->
			<div class="mx-auto max-w-7xl grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 px-2 xl:px-0">
				{#each Array.from({ length: 6 }) as _}
					<div class="group relative overflow-hidden rounded-lg bg-white">
						<div class="relative aspect-[3/4] overflow-hidden rounded-lg bg-gray-100 animate-pulse"></div>
						<div class="p-2 pt-3">
							<div class="h-3 w-3/5 rounded bg-gray-200 animate-pulse"></div>
						</div>
					</div>
				{/each}
			</div>
		{/if}

		{#if hasMore}
			<div class="mt-2 mb-4 flex justify-center">
				<button class="rounded-lg border border-yellow-500 bg-white px-5 py-2 text-sm font-medium text-yellow-700 hover:bg-yellow-50 disabled:opacity-60" disabled={loadingMore} onclick={loadMore}>
					{loadingMore ? 'Chargement...' : 'Voir plus'}
				</button>
			</div>
		{/if}
	{/if}

	<!-- Modal rendering -->
		{#if modalOpen}
			<div class="fixed inset-0 z-[200] flex items-center justify-center bg-black/40 p-2" role="dialog" aria-modal="true" tabindex="-1" onkeydown={(e) => { if (e.key === 'Escape') closeProductModal(); }} onclick={(e) => { if (e.target === e.currentTarget) closeProductModal(); }}>
			<div class="max-h-[95vh] w-full max-w-5xl overflow-auto rounded-xl bg-white p-4 shadow-xl">
				<div class="flex justify-end">
					<button class="rounded p-2 text-gray-600 hover:bg-gray-100" aria-label="Fermer" onclick={closeProductModal}>✕</button>
				</div>
				{#if modalLoading}
					<div class="h-64 animate-pulse rounded-lg bg-gray-100"></div>
				{:else if modalError}
					<div class="rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700">{modalError}</div>
				{:else if modalProduct}
					<ProductView product={modalProduct} onBack={closeProductModal} />
				{/if}
			</div>
		</div>
	{/if}
</div>

<style>
	/* Hide scrollbars but keep scrollability */
	:global(.no-scrollbar) {
		-ms-overflow-style: none; /* IE and Edge */
		scrollbar-width: none; /* Firefox */
	}
	:global(.no-scrollbar::-webkit-scrollbar) {
		display: none; /* Chrome, Safari */
	}
</style>

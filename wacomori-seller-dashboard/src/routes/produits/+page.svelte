<script lang="ts">
	import { onMount } from 'svelte';
	import CubeIcon from '$lib/wacomori-icons/cube.svg?component';
	import LoadingIcon from '$lib/wacomori-icons/loading.svg?component';
	import WarningIcon from '$lib/wacomori-icons/warning-icon.svg?component';
	import AddIcon from '$lib/wacomori-icons/add-icon.svg?component';
	import { showAddProductModal, editingProduct, smallScreen } from '$lib/components/reusable-variables';
	import { sousCategories } from '$lib/components/categories';
	import CategoryMultiSelect from '$lib/components/CategoryMultiSelect.svelte';

	interface Product {
		uuid: string;
		name: string;
		description: string;
		subcategory: string[];
		sizes?: string[];
		colors?: string[];
		image_file_id: string;
		image_file_ids?: string[];
		seller_uuid: string;
		status?: string; // "active" or "inactive"
		image_url?: string; // Server-generated primary image URL
		image_urls?: string[]; // Server-generated additional image URLs
	}

	interface ProductsResponse {
		products: Product[];
		page: number;
		limit: number;
		total: number;
		has_more: boolean;
	}

	let products = $state<Product[]>([]);
	let loading = $state(true);
	let loadingMore = $state(false);
	let errorMsg = $state('');
	let deleting = $state<string | null>(null);
	let showDeleteModal = $state(false);
	let productToDelete = $state<Product | null>(null);
	let activeProductId = $state<string | null>(null);
	let currentPage = $state(1);
	let hasMore = $state(false);
	let total = $state(0);
	let limit = $state(20);
	
	// Search state
	let searchQuery = $state('');
	let selectedSubcategories = $state<string[]>([]);
	let searchTimeout: number | null = null;
	let previousSubcategories: string[] = [];
	
	// Remove the old subcategory dropdown state as we'll use CategoryMultiSelect
	// let showSubcategoryDropdown = $state(false);
	// let availableSubcategories = $state<string[]>([]);
	// let filteredSubcategories = $state<string[]>([]);

	function toggleProductActions(productId: string) {
		// Toggle visibility for mobile - if already active, hide it, otherwise show it
		activeProductId = activeProductId === productId ? null : productId;
	}

	async function fetchProducts(page = 1, append = false) {
		try {
			if (page === 1) {
				loading = true;
			} else {
				loadingMore = true;
			}

			const url = new URL('/api/list-products/seller', window.location.origin);
			url.searchParams.set('page', page.toString());
			url.searchParams.set('limit', limit.toString());
			
			// Add search parameters if they exist
			if (searchQuery.trim()) {
				url.searchParams.set('search', searchQuery.trim());
			}
			if (selectedSubcategories.length > 0) {
				url.searchParams.set('subcategories', selectedSubcategories.join('|'));
			}

			const response = await fetch(url.toString(), {
				credentials: 'include',
				headers: {
					'Content-Type': 'application/json'
				}
			});

			if (!response.ok) {
				const error = await response.json();
				// Only show error for actual server errors (500, etc), not empty results
				if (response.status >= 500) {
					throw new Error(error.error || 'Erreur lors du chargement des produits');
				} else {
					// For 400, 404, etc, treat as empty result
					if (append) {
						// Don't append anything
					} else {
						products = [];
					}
					currentPage = page;
					hasMore = false;
					total = 0;
					errorMsg = '';
					return;
				}
			}

			const data: ProductsResponse = await response.json();

			if (append) {
				products = [...products, ...data.products];
			} else {
				products = data.products;
			}

			currentPage = data.page;
			hasMore = data.has_more;
			total = data.total;
			
			// Clear any existing error messages on successful fetch
			errorMsg = '';
		} catch (error) {
			console.error('Error fetching products:', error);
			errorMsg = error instanceof Error ? 'Erreur lors du chargement des produits' : 'Erreur lors du chargement des produits';
		} finally {
			loading = false;
			loadingMore = false;
		}
	}

	async function loadMoreProducts() {
		if (hasMore && !loadingMore) {
			await fetchProducts(currentPage + 1, true);
		}
	}

	// Search functionality
	function handleSearchInput() {
		// Clear existing timeout
		if (searchTimeout) {
			clearTimeout(searchTimeout);
		}
		
		// Debounce search for 300ms
		searchTimeout = setTimeout(() => {
			performSearch();
		}, 300);
	}

	// React to subcategory changes
	$effect(() => {
		// Check if subcategories have actually changed
		const currentSorted = [...selectedSubcategories].sort();
		const previousSorted = [...previousSubcategories].sort();
		
		if (JSON.stringify(currentSorted) !== JSON.stringify(previousSorted)) {
			// Update previous state
			previousSubcategories = [...selectedSubcategories];
			
			// Only trigger search if we've mounted and subcategories actually changed
			if (previousSorted.length > 0 || currentSorted.length > 0) {
				// Clear existing timeout
				if (searchTimeout) {
					clearTimeout(searchTimeout);
				}
				
				// Debounce search for 300ms
				searchTimeout = setTimeout(() => {
					performSearch();
				}, 300);
			}
		}
	});

	async function performSearch() {
		currentPage = 1;
		await fetchProducts(1, false);
	}

	function clearSearch() {
		searchQuery = '';
		selectedSubcategories = [];
		performSearch();
	}

	function startEdit(product: Product) {
		editingProduct.set(product);
	}

	function confirmDelete(product: Product) {
		productToDelete = product;
		showDeleteModal = true;
	}

	function cancelDelete() {
		productToDelete = null;
		showDeleteModal = false;
	}

	async function deleteProduct() {
		if (!productToDelete) return;

		const productToDeleteSafe = productToDelete; // Store reference to avoid null issues

		try {
			deleting = productToDeleteSafe.uuid;

			const response = await fetch(`/api/products/${productToDeleteSafe.uuid}`, {
				method: 'DELETE',
				credentials: 'include'
			});

			if (!response.ok) {
				const error = await response.json();
				throw new Error(error.error || 'Erreur lors de la suppression');
			}

			// Remove from local state
			products = products.filter((p) => p.uuid !== productToDeleteSafe.uuid);
			total = Math.max(0, total - 1); // Update total count
			
			// Clear any existing error messages on successful delete
			errorMsg = '';
			
			cancelDelete();
		} catch (error) {
			console.error('Error hiding product:', error);
			errorMsg = error instanceof Error ? error.message : 'Erreur lors du masquage';
		} finally {
			deleting = null;
		}
	}

	onMount(() => {
		fetchProducts(1, false);

		// Close active product actions when clicking outside
		const handleClickOutside = () => {
			if (activeProductId) {
				activeProductId = null;
			}
		};

		document.addEventListener('click', handleClickOutside);

		// Listen for when edit modal closes to refresh products
		const unsubEditingProduct = editingProduct.subscribe((product) => {
			// If modal just closed (product became null), refresh the products list
			if (product === null) {
				fetchProducts(1, false);
			}
		});

		return () => {
			document.removeEventListener('click', handleClickOutside);
			unsubEditingProduct();
		};
	});
</script>

<div class="mx-auto h-screen max-w-6xl space-y-4">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between">
		<div class="flex items-center gap-3">
			<CubeIcon class="h-6 w-6 text-yellow-600" />
			<div>
				<h1 class="text-2xl font-bold text-gray-900">Mes Produits</h1>
				<div class="flex gap-1">
					<p>•</p>
				<p class="pt-0.5 text-sm text-gray-600">Gérez vos produits et leurs informations</p>
				</div>
			</div>
		</div>
		{#if $smallScreen}
		<button
			onclick={() => showAddProductModal.set(true)}
			class="mt-2 inline-flex items-center justify-center rounded-lg bg-yellow-500 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-yellow-600 focus:outline-none focus:ring-2 focus:ring-yellow-500 focus:ring-offset-2"
		>
			<AddIcon class="mr-2 h-4 w-4" />
			Ajouter Produit
		</button>
		{/if}
	</div>

	<!-- Error Message -->
	{#if errorMsg}
		<div class="flex items-center gap-3 rounded-lg border border-red-200 bg-red-50 p-4">
			<WarningIcon class="h-5 w-5 flex-shrink-0 text-red-500" />
			<span class="text-sm text-red-700">{errorMsg}</span>
		</div>
	{/if}

	<!-- Search and Filter Bar -->
	<div class="space-y-4">
		<div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
			<!-- Search Input -->
			<div class="flex-1 max-w-md">
				<div class="relative">
					<input
						type="text"
						placeholder="Rechercher par nom ou description..."
						bind:value={searchQuery}
						oninput={handleSearchInput}
						class="w-full rounded-lg border border-gray-200 px-4 py-2 pl-10 text-sm focus:border-yellow-400 focus:outline-none focus:ring-1 focus:ring-yellow-400"
					/>
					<div class="absolute inset-y-0 left-0 flex items-center pl-3">
						<svg class="h-4 w-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
						</svg>
					</div>
				</div>
			</div>

			<!-- Subcategory Filter -->
			<div class="flex gap-2 sm:flex-none">
				<div class="min-w-[250px]">
					<CategoryMultiSelect
						bind:value={selectedSubcategories}
						groupedOptions={$sousCategories}
						placeholder="Filtrer par sous-catégories..."
						id="subcategory-filter"
					/>
				</div>
			</div>
		</div>

		<!-- Results Summary -->
		{#if searchQuery || selectedSubcategories.length > 0}
			<div class="text-sm text-gray-600 ml-1">
				{#if loading}
					Recherche en cours...
				{:else}
					{total} produit{total !== 1 ? 's' : ''} trouvé{total !== 1 ? 's' : ''}
					{#if searchQuery && selectedSubcategories.length > 0}
						pour "{searchQuery}" dans {selectedSubcategories.length > 1 ? `${selectedSubcategories.length} sous-catégories` : `"${selectedSubcategories[0]}"`}
					{:else if searchQuery}
						pour "{searchQuery}"
					{:else if selectedSubcategories.length > 0}
						dans {selectedSubcategories.length > 1 ? `${selectedSubcategories.length} sous-catégories` : `"${selectedSubcategories[0]}"`}
					{/if}
				{/if}
			</div>
		{:else}
			<div class="text-sm text-gray-600 ml-1">
				{total || 0} produit{total !== 1 ? 's' : ''} au total
			</div>
		{/if}
	</div>

	<!-- Loading State -->
	{#if loading}
		<div class="flex items-center justify-center py-12">
			<LoadingIcon class="h-8 w-8 animate-spin text-yellow-500" />
			<span class="ml-3 text-gray-600">Chargement des produits...</span>
		</div>

		<!-- Empty State -->
	{:else if products.length === 0}
		<div class="rounded-lg border-2 border-dashed border-gray-300 p-12 text-center">
			<CubeIcon class="mx-auto h-12 w-12 text-gray-400" />
			{#if searchQuery || selectedSubcategories.length > 0}
				<h3 class="mt-4 text-lg font-medium text-gray-900">Aucun produit trouvé</h3>
				<p class="mt-2 text-sm text-gray-500">
					Aucun produit ne correspond à vos critères de recherche.
					{#if selectedSubcategories.length > 0}
						<br/>Essayez de modifier les sous-catégories sélectionnées.
					{/if}
				</p>
				<button
					onclick={clearSearch}
					class="mt-4 inline-flex items-center rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50"
				>
					Effacer les filtres
				</button>
			{:else}
				<h3 class="mt-4 text-lg font-medium text-gray-900">Aucun produit</h3>
				<p class="mt-2 text-sm text-gray-500">Commencez par ajouter votre premier produit.</p>
				<button
					onclick={() => showAddProductModal.set(true)}
					class="mt-4 inline-flex items-center rounded-lg bg-yellow-500 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-yellow-600"
				>
					<AddIcon class="mr-2 h-4 w-4" />
					Ajouter Produit
				</button>
			{/if}
		</div>

		<!-- Products Grid -->
	{:else}
		<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
			{#each products as product (product.uuid)}
				<div
					class="group relative overflow-hidden rounded-lg bg-white"
					onclick={() => toggleProductActions(product.uuid)}
					onkeydown={(e) => e.key === 'Enter' && toggleProductActions(product.uuid)}
					role="button"
					tabindex="0"
				>
					<!-- Product Image -->
					<div class="aspect-[3/4] overflow-hidden rounded-lg bg-gray-50">
						{#if product.image_url}
							<img
								src={product.image_url}
								alt={product.name}
								class="h-full w-full object-cover transition-transform group-hover:scale-105"
								loading="lazy"
							/>
						{:else}
							<div class="flex h-full items-center justify-center">
								<CubeIcon class="h-12 w-12 text-gray-300" />
							</div>
						{/if}
						<!-- Image Count Badge -->
						{#if product.image_urls && product.image_urls.length > 0}
							<div
								class="absolute right-2 top-2 z-30 rounded-full bg-black bg-opacity-60 px-2 py-1 text-xs text-white"
							>
								+{product.image_urls.length}
							</div>
						{/if}

						<!-- Action Buttons Overlay - Centered with Dark Background -->
						<div
							class="absolute inset-0 flex items-center justify-center opacity-0 transition-opacity group-hover:opacity-100 {activeProductId ===
							product.uuid
								? 'opacity-100'
								: ''}"
						>
							<div class="absolute z-0 h-full w-full bg-gray-200 opacity-80"></div>
							<div class="z-10 flex flex-wrap justify-center gap-2 px-4">
								<button
									onclick={(e) => {
										e.stopPropagation();
										startEdit(product);
									}}
									class="rounded-lg bg-white px-4 py-2 text-sm font-medium text-gray-800"
									title="Modifier"
								>
									Modifier
								</button>
								<button
									onclick={(e) => {
										e.stopPropagation();
										confirmDelete(product);
									}}
									disabled={deleting === product.uuid}
									class="rounded-lg bg-red-500 px-4 py-2 text-sm font-medium text-white"
									title="Masquer"
								>
									{#if deleting === product.uuid}
										<LoadingIcon class="mx-auto h-4 w-4 animate-spin" />
									{:else}
										Retirer
									{/if}
								</button>
							</div>
						</div>
					</div>

					<!-- Product Details -->
					<div class="p-2 pt-3">
						<h3 class="line-clamp-2 text-xs font-bold leading-tight text-gray-600">
							{product.name}
						</h3>
					</div>
				</div>
			{/each}
		</div>

		<!-- Load More Button -->
		{#if hasMore}
			<div class="mt-6 flex justify-center pb-4">
				<button
					onclick={loadMoreProducts}
					disabled={loadingMore}
					class="inline-flex items-center rounded-lg border border-yellow-500 bg-white px-6 py-3 text-xs font-medium text-yellow-700 transition-colors hover:bg-yellow-50 focus:outline-none focus:ring-2 focus:ring-yellow-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
				>
					{#if loadingMore}
						<LoadingIcon class="mr-2 h-4 w-4 animate-spin" />
						Chargement...
					{:else}
						Charger plus de produits
					{/if}
				</button>
			</div>
		{/if}
	{/if}
</div>

<!-- Delete Confirmation Modal -->
{#if showDeleteModal && productToDelete}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<div class="absolute z-60 bg-black opacity-50 w-full h-full"></div>
		<div class="w-full z-[70] max-w-md rounded-lg bg-white p-6 shadow-xl">
			<div class="flex items-center gap-3">
				<WarningIcon class="h-6 w-6 text-red-500" />
				<h2 class="text-lg font-medium text-gray-900">Masquer le produit</h2>
			</div>

			<p class="mt-3 text-sm text-gray-600">
				Êtes-vous sûr de vouloir retirer le produit "{productToDelete?.name}" ?
			</p>

			<div class="mt-6 flex gap-3">
				<button
					onclick={cancelDelete}
					class="flex-1 rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50"
				>
					Annuler
				</button>
				<button
					onclick={deleteProduct}
					disabled={deleting !== null}
					class="flex-1 rounded-lg bg-red-500 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-red-600 disabled:cursor-not-allowed disabled:opacity-50"
				>
					{#if deleting}
						<LoadingIcon class="mx-auto h-4 w-4 animate-spin" />
					{:else}
						Retirer
					{/if}
				</button>
			</div>
		</div>
	</div>
{/if}

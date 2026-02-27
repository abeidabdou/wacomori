<script lang="ts">
	import { onMount } from 'svelte';
	import StarBulbMessage from '$lib/wacomori-icons/star-bulb-message.svg?component';
	import LoadingIcon from '$lib/wacomori-icons/loading.svg?component';
	import WhatsAppLogo from '$lib/wacomori-icons/whatsapp-logo.svg?component';
	import CubeIcon from '$lib/wacomori-icons/cube.svg?component';

	interface WhatsAppInquiry {
		id: string;
		customerName: string;
		phoneNumber: string;
		productName: string;
		productUuid: string;
		productImageUrl?: string;
		date: string;
		status: 'new' | 'contacted' | 'closed';
		note?: string;
	}

	let inquiries = $state<WhatsAppInquiry[]>([]);
	let filteredInquiries = $state<WhatsAppInquiry[]>([]);
	let loading = $state(true);
	let errorMsg = $state('');
	let searchQuery = $state('');
	let statusFilter = $state<'all' | 'new' | 'contacted' | 'closed'>('all');
	let currentPage = $state(1);
	let itemsPerPage = 20;
	let totalPages = $state(1);

	// Stats
	let stats = $state({
		total: 0,
		new: 0,
		contacted: 0,
		closed: 0
	});

	onMount(() => {
		fetchInquiries();
	});

	async function fetchInquiries() {
		loading = true;
		errorMsg = '';

		try {
			// Mock data for now - replace with actual API call
			// const response = await fetch('/api/whatsapp-inquiries', {
			// 	credentials: 'include'
			// });
			// const data = await response.json();

			// Simulate API delay
			await new Promise((resolve) => setTimeout(resolve, 800));

			// Mock data
			const mockInquiries: WhatsAppInquiry[] = [
				{
					id: '1',
					customerName: 'Jean Mukazi',
					phoneNumber: '+243701234567',
					productName: 'Smartphone Samsung Galaxy S24 Ultra 256GB',
					productUuid: 'prod-1',
					date: '2026-02-27T08:30:00Z',
					status: 'new',
					productImageUrl: 'https://via.placeholder.com/100'
				},
				{
					id: '2',
					customerName: 'Marie Nana',
					phoneNumber: '+243702345678',
					productName: 'Laptop Dell Inspiron 15 Intel Core i7',
					productUuid: 'prod-2',
					date: '2026-02-26T14:20:00Z',
					status: 'contacted',
					note: 'Client intéressé, demande plus d\'informations sur la garantie',
					productImageUrl: 'https://via.placeholder.com/100'
				},
				{
					id: '3',
					customerName: 'Paul Kiiza',
					phoneNumber: '+243703456789',
					productName: 'Casque Sony WH-1000XM5 Sans Fil',
					productUuid: 'prod-3',
					date: '2026-02-26T10:15:00Z',
					status: 'contacted',
					productImageUrl: 'https://via.placeholder.com/100'
				},
				{
					id: '4',
					customerName: 'Sarah Mukama',
					phoneNumber: '+243704567890',
					productName: 'Tablette iPad Pro 11 pouces M2',
					productUuid: 'prod-4',
					date: '2026-02-25T16:45:00Z',
					status: 'closed',
					note: 'Vente finalisée',
					productImageUrl: 'https://via.placeholder.com/100'
				},
				{
					id: '5',
					customerName: 'David Nsamba',
					phoneNumber: '+243705678901',
					productName: 'Apple Watch Series 9 45mm GPS',
					productUuid: 'prod-5',
					date: '2026-02-25T11:30:00Z',
					status: 'new',
					productImageUrl: 'https://via.placeholder.com/100'
				},
				{
					id: '6',
					customerName: 'Grace Nalwanga',
					phoneNumber: '+243706789012',
					productName: 'iPhone 15 Pro Max 512GB',
					productUuid: 'prod-6',
					date: '2026-02-24T09:20:00Z',
					status: 'contacted',
					productImageUrl: 'https://via.placeholder.com/100'
				},
				{
					id: '7',
					customerName: 'Emmanuel Okello',
					phoneNumber: '+243707890123',
					productName: 'MacBook Pro 16 pouces M3 Pro',
					productUuid: 'prod-7',
					date: '2026-02-24T13:15:00Z',
					status: 'new',
					productImageUrl: 'https://via.placeholder.com/100'
				},
				{
					id: '8',
					customerName: 'Rebecca Nambi',
					phoneNumber: '+243708901234',
					productName: 'AirPods Pro 2ème génération',
					productUuid: 'prod-8',
					date: '2026-02-23T15:40:00Z',
					status: 'closed',
					note: 'Client a acheté ailleurs',
					productImageUrl: 'https://via.placeholder.com/100'
				}
			];

			inquiries = mockInquiries;
			filterInquiries();
			calculateStats();
		} catch (error) {
			console.error('Error fetching inquiries:', error);
			errorMsg = 'Erreur lors du chargement des demandes';
		} finally {
			loading = false;
		}
	}

	function filterInquiries() {
		let filtered = [...inquiries];

		// Apply search filter
		if (searchQuery.trim()) {
			const query = searchQuery.toLowerCase();
			filtered = filtered.filter(
				(inquiry) =>
					inquiry.customerName.toLowerCase().includes(query) ||
					inquiry.phoneNumber.includes(query) ||
					inquiry.productName.toLowerCase().includes(query)
			);
		}

		// Apply status filter
		if (statusFilter !== 'all') {
			filtered = filtered.filter((inquiry) => inquiry.status === statusFilter);
		}

		filteredInquiries = filtered;
		totalPages = Math.ceil(filteredInquiries.length / itemsPerPage);
		currentPage = 1;
	}

	function calculateStats() {
		stats = {
			total: inquiries.length,
			new: inquiries.filter((i) => i.status === 'new').length,
			contacted: inquiries.filter((i) => i.status === 'contacted').length,
			closed: inquiries.filter((i) => i.status === 'closed').length
		};
	}

	function handleSearch() {
		filterInquiries();
	}

	function handleStatusFilter(status: 'all' | 'new' | 'contacted' | 'closed') {
		statusFilter = status;
		filterInquiries();
	}

	function formatDate(dateString: string): string {
		const date = new Date(dateString);
		const now = new Date();
		const diffInMs = now.getTime() - date.getTime();
		const diffInHours = Math.floor(diffInMs / (1000 * 60 * 60));
		const diffInDays = Math.floor(diffInHours / 24);

		if (diffInHours < 1) {
			return 'Il y a moins d\'une heure';
		} else if (diffInHours < 24) {
			return `Il y a ${diffInHours}h`;
		} else if (diffInDays === 1) {
			return 'Hier';
		} else if (diffInDays < 7) {
			return `Il y a ${diffInDays} jours`;
		} else {
			return date.toLocaleDateString('fr-FR', {
				day: 'numeric',
				month: 'short',
				year: 'numeric'
			});
		}
	}

	function getStatusBadgeClass(status: string): string {
		switch (status) {
			case 'new':
				return 'bg-green-100 text-green-800';
			case 'contacted':
				return 'bg-blue-100 text-blue-800';
			case 'closed':
				return 'bg-gray-100 text-gray-800';
			default:
				return 'bg-gray-100 text-gray-800';
		}
	}

	function getStatusLabel(status: string): string {
		switch (status) {
			case 'new':
				return 'Nouveau';
			case 'contacted':
				return 'Contacté';
			case 'closed':
				return 'Fermé';
			default:
				return status;
		}
	}

	function openWhatsApp(phoneNumber: string, productName: string) {
		const message = encodeURIComponent(
			`Bonjour, je vous contacte concernant votre demande pour "${productName}".`
		);
		window.open(`https://wa.me/${phoneNumber.replace(/\+/g, '')}?text=${message}`, '_blank');
	}

	$effect(() => {
		searchQuery;
		handleSearch();
	});

	// Compute paginated inquiries
	let paginatedInquiries = $derived.by(() => {
		return filteredInquiries.slice(
			(currentPage - 1) * itemsPerPage,
			currentPage * itemsPerPage
		);
	});
</script>

<div class="mx-auto max-w-7xl p-4 md:p-6">
	<!-- Header -->
	<div class="mb-6">
		<h1 class="text-2xl font-bold text-gray-900 md:text-3xl">Demandes WhatsApp</h1>
		<p class="mt-1 text-sm text-gray-600">
			Gérez toutes les demandes de vos clients pour vos produits
		</p>
	</div>

	{#if loading}
		<div class="flex h-64 items-center justify-center">
			<LoadingIcon class="h-8 w-8 animate-spin text-yellow-500" />
		</div>
	{:else if errorMsg}
		<div class="rounded-lg border border-red-200 bg-red-50 p-4">
			<p class="text-sm text-red-600">{errorMsg}</p>
		</div>
	{:else}
		<!-- Stats Cards -->
		<div class="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
			<div class="rounded-lg border border-gray-200 bg-white p-4 shadow-sm">
				<p class="text-sm font-medium text-gray-600">Total</p>
				<p class="mt-2 text-2xl font-bold text-gray-900">{stats.total}</p>
			</div>
			<div class="rounded-lg border border-gray-200 bg-white p-4 shadow-sm">
				<p class="text-sm font-medium text-gray-600">Nouveaux</p>
				<p class="mt-2 text-2xl font-bold text-green-600">{stats.new}</p>
			</div>
			<div class="rounded-lg border border-gray-200 bg-white p-4 shadow-sm">
				<p class="text-sm font-medium text-gray-600">Contactés</p>
				<p class="mt-2 text-2xl font-bold text-blue-600">{stats.contacted}</p>
			</div>
			<div class="rounded-lg border border-gray-200 bg-white p-4 shadow-sm">
				<p class="text-sm font-medium text-gray-600">Fermés</p>
				<p class="mt-2 text-2xl font-bold text-gray-600">{stats.closed}</p>
			</div>
		</div>

		<!-- Filters -->
		<div class="mb-6 flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
			<!-- Search -->
			<div class="flex-1">
				<input
					type="text"
					placeholder="Rechercher par nom, téléphone ou produit..."
					bind:value={searchQuery}
					class="w-full rounded-lg border border-gray-300 px-4 py-2 focus:border-yellow-500 focus:outline-none focus:ring-2 focus:ring-yellow-500"
				/>
			</div>

			<!-- Status Filter -->
			<div class="flex gap-2">
				<button
					onclick={() => handleStatusFilter('all')}
					class={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
						statusFilter === 'all'
							? 'bg-yellow-500 text-white'
							: 'bg-white text-gray-700 hover:bg-gray-50'
					}`}
				>
					Tous
				</button>
				<button
					onclick={() => handleStatusFilter('new')}
					class={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
						statusFilter === 'new'
							? 'bg-yellow-500 text-white'
							: 'bg-white text-gray-700 hover:bg-gray-50'
					}`}
				>
					Nouveaux
				</button>
				<button
					onclick={() => handleStatusFilter('contacted')}
					class={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
						statusFilter === 'contacted'
							? 'bg-yellow-500 text-white'
							: 'bg-white text-gray-700 hover:bg-gray-50'
					}`}
				>
					Contactés
				</button>
				<button
					onclick={() => handleStatusFilter('closed')}
					class={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
						statusFilter === 'closed'
							? 'bg-yellow-500 text-white'
							: 'bg-white text-gray-700 hover:bg-gray-50'
					}`}
				>
					Fermés
				</button>
			</div>
		</div>

		<!-- Inquiries List -->
		{#if paginatedInquiries.length === 0}
			<div class="rounded-lg border border-gray-200 bg-white p-12 text-center shadow-sm">
				<StarBulbMessage class="mx-auto h-12 w-12 text-gray-400" />
				<h3 class="mt-4 text-lg font-medium text-gray-900">Aucune demande trouvée</h3>
				<p class="mt-2 text-sm text-gray-600">
					{statusFilter === 'all'
						? 'Aucune demande WhatsApp pour le moment'
						: `Aucune demande avec le statut "${getStatusLabel(statusFilter)}"`}
				</p>
			</div>
		{:else}
			<div class="space-y-4">
				{#each paginatedInquiries as inquiry (inquiry.id)}
					<div class="rounded-lg border border-gray-200 bg-white p-4 shadow-sm hover:shadow-md transition-shadow">
						<div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
							<!-- Product Info -->
							<div class="flex flex-1 items-start gap-4">
								<div class="h-16 w-16 flex-shrink-0">
									{#if inquiry.productImageUrl}
										<img
											src={inquiry.productImageUrl}
											alt={inquiry.productName}
											class="h-16 w-16 rounded-lg object-cover"
										/>
									{:else}
										<div
											class="flex h-16 w-16 items-center justify-center rounded-lg bg-gray-100"
										>
											<CubeIcon class="h-8 w-8 text-gray-400" />
										</div>
									{/if}
								</div>

								<div class="flex-1 min-w-0">
									<div class="flex items-start justify-between gap-2">
										<div class="flex-1 min-w-0">
											<h3 class="text-sm font-semibold text-gray-900 truncate">
												{inquiry.productName}
											</h3>
											<p class="mt-1 text-sm text-gray-600">
												<span class="font-medium">{inquiry.customerName}</span>
											</p>
											<p class="mt-0.5 text-sm text-gray-500">{inquiry.phoneNumber}</p>
										</div>
										<span
											class={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${getStatusBadgeClass(inquiry.status)}`}
										>
											{getStatusLabel(inquiry.status)}
										</span>
									</div>

									<div class="mt-2 flex items-center text-xs text-gray-500">
										<svg
											class="mr-1 h-4 w-4"
											fill="none"
											stroke="currentColor"
											viewBox="0 0 24 24"
										>
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
											></path>
										</svg>
										{formatDate(inquiry.date)}
									</div>

									{#if inquiry.note}
										<p class="mt-2 text-sm text-gray-600 italic">
											Note: {inquiry.note}
										</p>
									{/if}
								</div>
							</div>

							<!-- Actions -->
							<div class="flex gap-2 md:flex-col">
								<button
									onclick={() => openWhatsApp(inquiry.phoneNumber, inquiry.productName)}
									class="flex flex-1 items-center justify-center gap-2 rounded-lg bg-green-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-green-700 md:flex-initial"
								>
									<WhatsAppLogo class="h-4 w-4" />
									<span>Contacter</span>
								</button>
							</div>
						</div>
					</div>
				{/each}
			</div>

			<!-- Pagination -->
			{#if totalPages > 1}
				<div class="mt-6 flex items-center justify-center gap-2">
					<button
						onclick={() => (currentPage = Math.max(1, currentPage - 1))}
						disabled={currentPage === 1}
						class="rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50"
					>
						Précédent
					</button>
					<span class="text-sm text-gray-600">
						Page {currentPage} sur {totalPages}
					</span>
					<button
						onclick={() => (currentPage = Math.min(totalPages, currentPage + 1))}
						disabled={currentPage === totalPages}
						class="rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50"
					>
						Suivant
					</button>
				</div>
			{/if}
		{/if}
	{/if}
</div>

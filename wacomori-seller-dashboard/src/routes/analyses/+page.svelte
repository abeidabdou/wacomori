<script lang="ts">
	import { onMount } from 'svelte';
	import AnalyticsIcon from '$lib/wacomori-icons/analytics.svg?component';
	import CubeIcon from '$lib/wacomori-icons/cube.svg?component';
	import LoadingIcon from '$lib/wacomori-icons/loading.svg?component';
	import StarBulbMessage from '$lib/wacomori-icons/star-bulb-message.svg?component';

	interface ProductAnalytics {
		uuid: string;
		name: string;
		views: number;
		whatsappClicks: number;
		inquiries: number;
		conversionRate: number;
		image_url?: string;
	}

	interface OverallStats {
		totalViews: number;
		totalClicks: number;
		totalInquiries: number;
		avgConversionRate: number;
		viewsTrend: number;
		clicksTrend: number;
		inquiriesTrend: number;
	}

	interface PeriodData {
		date: string;
		views: number;
		clicks: number;
		inquiries: number;
	}

	let loading = $state(true);
	let errorMsg = $state('');
	let timeRange = $state<'7days' | '30days' | '90days'>('30days');
	let topProducts = $state<ProductAnalytics[]>([]);
	let overallStats = $state<OverallStats>({
		totalViews: 0,
		totalClicks: 0,
		totalInquiries: 0,
		avgConversionRate: 0,
		viewsTrend: 0,
		clicksTrend: 0,
		inquiriesTrend: 0
	});
	let periodData = $state<PeriodData[]>([]);

	onMount(() => {
		fetchAnalytics();
	});

	async function fetchAnalytics() {
		loading = true;
		errorMsg = '';

		try {
			// Mock data for now - replace with actual API call
			// const response = await fetch(`/api/analytics?range=${timeRange}`, {
			// 	credentials: 'include'
			// });
			// const data = await response.json();

			// Simulate API delay
			await new Promise((resolve) => setTimeout(resolve, 800));

			// Mock data
			overallStats = {
				totalViews: 18542,
				totalClicks: 5420,
				totalInquiries: 2840,
				avgConversionRate: 15.3,
				viewsTrend: 12.5,
				clicksTrend: 8.3,
				inquiriesTrend: 18.7
			};

			topProducts = [
				{
					uuid: '1',
					name: 'Smartphone Samsung Galaxy S24 Ultra 256GB',
					views: 2456,
					whatsappClicks: 423,
					inquiries: 98,
					conversionRate: 23.2,
					image_url: 'https://via.placeholder.com/100'
				},
				{
					uuid: '2',
					name: 'Laptop Dell Inspiron 15 Intel Core i7',
					views: 1892,
					whatsappClicks: 356,
					inquiries: 76,
					conversionRate: 21.3,
					image_url: 'https://via.placeholder.com/100'
				},
				{
					uuid: '3',
					name: 'Casque Sony WH-1000XM5 Sans Fil',
					views: 1654,
					whatsappClicks: 312,
					inquiries: 65,
					conversionRate: 20.8,
					image_url: 'https://via.placeholder.com/100'
				},
				{
					uuid: '4',
					name: 'Tablette iPad Pro 11 pouces M2',
					views: 1423,
					whatsappClicks: 267,
					inquiries: 54,
					conversionRate: 20.2,
					image_url: 'https://via.placeholder.com/100'
				},
				{
					uuid: '5',
					name: 'Apple Watch Series 9 45mm GPS',
					views: 1287,
					whatsappClicks: 234,
					inquiries: 48,
					conversionRate: 20.5,
					image_url: 'https://via.placeholder.com/100'
				}
			];

			// Generate mock period data
			const days = timeRange === '7days' ? 7 : timeRange === '30days' ? 30 : 90;
			periodData = Array.from({ length: days }, (_, i) => {
				const date = new Date();
				date.setDate(date.getDate() - (days - i - 1));
				return {
					date: date.toLocaleDateString('fr-FR', { month: 'short', day: 'numeric' }),
					views: Math.floor(Math.random() * 800 + 200),
					clicks: Math.floor(Math.random() * 300 + 50),
					inquiries: Math.floor(Math.random() * 150 + 20)
				};
			});
		} catch (error) {
			console.error('Error fetching analytics:', error);
			errorMsg = 'Erreur lors du chargement des analyses';
		} finally {
			loading = false;
		}
	}

	function handleTimeRangeChange(range: '7days' | '30days' | '90days') {
		timeRange = range;
		fetchAnalytics();
	}
</script>

<div class="mx-auto max-w-7xl p-4 md:p-6">
	<!-- Header -->
	<div class="mb-6">
		<h1 class="text-2xl font-bold text-gray-900 md:text-3xl">Analyses & Statistiques</h1>
		<p class="mt-1 text-sm text-gray-600">
			Suivez les performances de vos produits et votre boutique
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
		<!-- Time Range Selector -->
		<div class="mb-6 flex flex-wrap gap-2">
			<button
				onclick={() => handleTimeRangeChange('7days')}
				class={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
					timeRange === '7days'
						? 'bg-yellow-500 text-white'
						: 'bg-white text-gray-700 hover:bg-gray-50'
				}`}
			>
				7 derniers jours
			</button>
			<button
				onclick={() => handleTimeRangeChange('30days')}
				class={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
					timeRange === '30days'
						? 'bg-yellow-500 text-white'
						: 'bg-white text-gray-700 hover:bg-gray-50'
				}`}
			>
				30 derniers jours
			</button>
			<button
				onclick={() => handleTimeRangeChange('90days')}
				class={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
					timeRange === '90days'
						? 'bg-yellow-500 text-white'
						: 'bg-white text-gray-700 hover:bg-gray-50'
				}`}
			>
				90 derniers jours
			</button>
		</div>

		<!-- Overall Stats Cards -->
		<div class="mb-8 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
			<!-- Total Views -->
			<div class="rounded-lg border border-gray-200 bg-white p-6 shadow-sm">
				<div class="flex items-center justify-between">
					<div>
						<p class="text-sm font-medium text-gray-600">Vues Totales</p>
						<p class="mt-2 text-3xl font-bold text-gray-900">
							{overallStats.totalViews.toLocaleString()}
						</p>
					</div>
					<div class="rounded-full bg-blue-100 p-3">
						<svg class="h-6 w-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
							></path>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"
							></path>
						</svg>
					</div>
				</div>
				<div class="mt-4">
					<span class="text-sm font-medium text-green-600">
						+{overallStats.viewsTrend}% ce mois
					</span>
				</div>
			</div>

			<!-- Total Clicks -->
			<div class="rounded-lg border border-gray-200 bg-white p-6 shadow-sm">
				<div class="flex items-center justify-between">
					<div>
						<p class="text-sm font-medium text-gray-600">Clics WhatsApp</p>
						<p class="mt-2 text-3xl font-bold text-gray-900">
							{overallStats.totalClicks.toLocaleString()}
						</p>
					</div>
					<div class="rounded-full bg-green-100 p-3">
						<StarBulbMessage class="h-6 w-6 text-green-600" />
					</div>
				</div>
				<div class="mt-4">
					<span class="text-sm font-medium text-green-600">
						+{overallStats.clicksTrend}% ce mois
					</span>
				</div>
			</div>

			<!-- Total Inquiries -->
			<div class="rounded-lg border border-gray-200 bg-white p-6 shadow-sm">
				<div class="flex items-center justify-between">
					<div>
						<p class="text-sm font-medium text-gray-600">Demandes</p>
						<p class="mt-2 text-3xl font-bold text-gray-900">
							{overallStats.totalInquiries.toLocaleString()}
						</p>
					</div>
					<div class="rounded-full bg-purple-100 p-3">
						<svg
							class="h-6 w-6 text-purple-600"
							fill="none"
							stroke="currentColor"
							viewBox="0 0 24 24"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
							></path>
						</svg>
					</div>
				</div>
				<div class="mt-4">
					<span class="text-sm font-medium text-green-600">
						+{overallStats.inquiriesTrend}% ce mois
					</span>
				</div>
			</div>

			<!-- Conversion Rate -->
			<div class="rounded-lg border border-gray-200 bg-white p-6 shadow-sm">
				<div class="flex items-center justify-between">
					<div>
						<p class="text-sm font-medium text-gray-600">Taux de Conversion</p>
						<p class="mt-2 text-3xl font-bold text-gray-900">
							{overallStats.avgConversionRate.toFixed(1)}%
						</p>
					</div>
					<div class="rounded-full bg-yellow-100 p-3">
						<svg
							class="h-6 w-6 text-yellow-600"
							fill="none"
							stroke="currentColor"
							viewBox="0 0 24 24"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6"
							></path>
						</svg>
					</div>
				</div>
				<div class="mt-4">
					<span class="text-xs text-gray-500">Clics / Vues</span>
				</div>
			</div>
		</div>

		<!-- Top Performing Products -->
		<div class="mb-8 rounded-lg border border-gray-200 bg-white shadow-sm">
			<div class="border-b border-gray-200 px-6 py-4">
				<h2 class="text-lg font-semibold text-gray-900">Produits les Plus Performants</h2>
				<p class="mt-1 text-sm text-gray-600">Vos 5 meilleurs produits par taux de conversion</p>
			</div>
			<div class="overflow-x-auto">
				<table class="w-full">
					<thead class="bg-gray-50">
						<tr>
							<th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
								Produit
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
								Vues
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
								Clics
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
								Demandes
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
								Conversion
							</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-gray-200 bg-white">
						{#each topProducts as product}
							<tr class="hover:bg-gray-50">
								<td class="whitespace-nowrap px-6 py-4">
									<div class="flex items-center">
										<div class="h-12 w-12 flex-shrink-0">
											{#if product.image_url}
												<img
													src={product.image_url}
													alt={product.name}
													class="h-12 w-12 rounded-lg object-cover"
												/>
											{:else}
												<div
													class="flex h-12 w-12 items-center justify-center rounded-lg bg-gray-100"
												>
													<CubeIcon class="h-6 w-6 text-gray-400" />
												</div>
											{/if}
										</div>
										<div class="ml-4">
											<div class="text-sm font-medium text-gray-900">
												{product.name}
											</div>
										</div>
									</div>
								</td>
								<td class="whitespace-nowrap px-6 py-4">
									<div class="text-sm text-gray-900">{product.views.toLocaleString()}</div>
								</td>
								<td class="whitespace-nowrap px-6 py-4">
									<div class="text-sm text-gray-900">
										{product.whatsappClicks.toLocaleString()}
									</div>
								</td>
								<td class="whitespace-nowrap px-6 py-4">
									<div class="text-sm text-gray-900">{product.inquiries.toLocaleString()}</div>
								</td>
								<td class="whitespace-nowrap px-6 py-4">
									<div class="flex items-center">
										<div class="text-sm font-medium text-green-600">
											{product.conversionRate.toFixed(1)}%
										</div>
										<div class="ml-2 h-2 w-24 overflow-hidden rounded-full bg-gray-200">
											<div
												class="h-2 bg-green-500"
												style="width: {Math.min(product.conversionRate, 100)}%"
											></div>
										</div>
									</div>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>

		<!-- Simple Trend Visualization -->
		<div class="rounded-lg border border-gray-200 bg-white p-6 shadow-sm">
			<h2 class="mb-4 text-lg font-semibold text-gray-900">Tendances Récentes</h2>
			<div class="space-y-4">
				<div>
					<div class="mb-2 flex items-center justify-between">
						<span class="text-sm font-medium text-gray-700">Vues</span>
						<span class="text-sm text-gray-600">+{overallStats.viewsTrend}%</span>
					</div>
					<div class="h-2 overflow-hidden rounded-full bg-gray-200">
						<div class="h-2 bg-blue-500" style="width: {Math.min(overallStats.viewsTrend * 2, 100)}%"></div>
					</div>
				</div>
				<div>
					<div class="mb-2 flex items-center justify-between">
						<span class="text-sm font-medium text-gray-700">Clics WhatsApp</span>
						<span class="text-sm text-gray-600">+{overallStats.clicksTrend}%</span>
					</div>
					<div class="h-2 overflow-hidden rounded-full bg-gray-200">
						<div class="h-2 bg-green-500" style="width: {Math.min(overallStats.clicksTrend * 3, 100)}%"></div>
					</div>
				</div>
				<div>
					<div class="mb-2 flex items-center justify-between">
						<span class="text-sm font-medium text-gray-700">Demandes</span>
						<span class="text-sm text-gray-600">+{overallStats.inquiriesTrend}%</span>
					</div>
					<div class="h-2 overflow-hidden rounded-full bg-gray-200">
						<div class="h-2 bg-purple-500" style="width: {Math.min(overallStats.inquiriesTrend * 2, 100)}%"></div>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>

<script lang="ts">
	import { onMount } from 'svelte';
	import UserSettingsIcon from '$lib/wacomori-icons/user-settings-icon.svg?component';
	import LoadingIcon from '$lib/wacomori-icons/loading.svg?component';
	import Shop from '$lib/wacomori-icons/shop.svg?component';
	import WhatsAppLogo from '$lib/wacomori-icons/whatsapp-logo.svg?component';
	import WarningIcon from '$lib/wacomori-icons/warning-icon.svg?component';
	import CategoryMultiSelect from '$lib/components/CategoryMultiSelect.svelte';
	import LocationMultiSelect from '$lib/components/LocationMultiSelect.svelte';
	import { userWhatsappNumber } from '$lib/components/reusable-variables';

	interface SellerProfile {
		businessName: string;
		whatsappNumber: string;
		categories: string[];
		locations: { island: string; city: string }[];
		description: string;
		logoUrl: string;
	}

	let loading = $state(true);
	let saving = $state(false);
	let errorMsg = $state('');
	let successMsg = $state('');
	let fieldErrors = $state<{
		businessName?: string;
		whatsappNumber?: string;
		categories?: string;
		locations?: string;
		description?: string;
		logoFile?: string;
	}>({});

	// Form fields
	let profile = $state<SellerProfile>({
		businessName: '',
		whatsappNumber: '',
		categories: [],
		locations: [],
		description: '',
		logoUrl: ''
	});

	let logoFile: File | null = null;
	let logoUploading = $state(false);
	let logoPreview = $state('');
	let showErrors = $state(false);

	// Active section
	let activeSection = $state<'profile' | 'account' | 'notifications'>('profile');

	onMount(() => {
		fetchProfile();
	});

	async function fetchProfile() {
		loading = true;
		errorMsg = '';

		try {
			// Mock data for now - replace with actual API call
			// const response = await fetch('/api/seller-profile', {
			// 	credentials: 'include'
			// });
			// const data = await response.json();

			// Simulate API delay
			await new Promise((resolve) => setTimeout(resolve, 800));

			// Mock data
			profile = {
				businessName: 'Électronique Excellence',
				whatsappNumber: $userWhatsappNumber || '3712345',
				categories: ['Électronique', 'Téléphones'],
				locations: [
					{ island: 'Grande Comore', city: 'Moroni' },
					{ island: 'Grande Comore', city: 'Mitsamiouli' }
				],
				description:
					'Votre boutique de confiance pour tous vos besoins en électronique. Nous offrons une large gamme de produits de qualité avec un service client exceptionnel.',
				logoUrl: 'https://via.placeholder.com/200'
			};

			logoPreview = profile.logoUrl;
		} catch (error) {
			console.error('Error fetching profile:', error);
			errorMsg = 'Erreur lors du chargement du profil';
		} finally {
			loading = false;
		}
	}

	async function handleSaveProfile() {
		showErrors = true;
		resetFieldErrors();
		successMsg = '';
		errorMsg = '';

		// Validate
		const nameError = validateBusinessName(profile.businessName);
		if (nameError) fieldErrors.businessName = nameError;

		const phoneError = validateWhatsappNumber(profile.whatsappNumber);
		if (phoneError) fieldErrors.whatsappNumber = phoneError;

		if (profile.categories.length === 0) {
			fieldErrors.categories = 'Veuillez sélectionner au moins une catégorie';
		}

		if (profile.locations.length === 0) {
			fieldErrors.locations = 'Veuillez sélectionner au moins un emplacement';
		}

		const descError = validateDescription(profile.description);
		if (descError) fieldErrors.description = descError;

		// Check if there are any errors
		if (Object.values(fieldErrors).some((error) => error)) {
			return;
		}

		saving = true;

		try {
			// Upload logo if changed
			if (logoFile) {
				await uploadLogo();
			}

			// Save profile
			// const response = await fetch('/api/seller-profile', {
			// 	method: 'PUT',
			// 	credentials: 'include',
			// 	headers: { 'Content-Type': 'application/json' },
			// 	body: JSON.stringify(profile)
			// });

			// Simulate API delay
			await new Promise((resolve) => setTimeout(resolve, 1000));

			successMsg = 'Profil mis à jour avec succès';
			setTimeout(() => (successMsg = ''), 5000);
		} catch (error) {
			console.error('Error saving profile:', error);
			errorMsg = 'Erreur lors de la sauvegarde du profil';
		} finally {
			saving = false;
		}
	}

	async function uploadLogo() {
		if (!logoFile) return;

		logoUploading = true;

		try {
			const formData = new FormData();
			formData.append('logo', logoFile);

			// const response = await fetch('/api/seller-profile/logo', {
			// 	method: 'POST',
			// 	credentials: 'include',
			// 	body: formData
			// });
			// const data = await response.json();
			// profile.logoUrl = data.logoUrl;

			// Simulate upload
			await new Promise((resolve) => setTimeout(resolve, 1000));
			profile.logoUrl = logoPreview; // Use preview as new URL
		} catch (error) {
			console.error('Error uploading logo:', error);
			throw error;
		} finally {
			logoUploading = false;
		}
	}

	function handleLogoChange(event: Event) {
		const target = event.target as HTMLInputElement;
		const file = target.files?.[0];

		if (!file) return;

		// Validate file
		if (!file.type.startsWith('image/')) {
			fieldErrors.logoFile = 'Veuillez sélectionner une image';
			return;
		}

		if (file.size > 5 * 1024 * 1024) {
			fieldErrors.logoFile = 'L\'image ne doit pas dépasser 5 MB';
			return;
		}

		logoFile = file;
		fieldErrors.logoFile = '';

		// Create preview
		const reader = new FileReader();
		reader.onload = (e) => {
			logoPreview = e.target?.result as string;
		};
		reader.readAsDataURL(file);
	}

	function resetFieldErrors() {
		fieldErrors = {};
	}

	function sanitizeText(
		input: string,
		{ allowNewlines = false }: { allowNewlines?: boolean } = {}
	) {
		if (!input) return '';
		let s = input.normalize('NFC');
		s = s.replace(/[\u0000-\u001F\u007F]/g, '');
		s = s.replace(/[<>]/g, '');
		const ws = allowNewlines ? /\s+/g : /[ \t]+/g;
		s = s.replace(ws, ' ');
		s = s.trim();
		return s;
	}

	function sanitizePhone(input: string) {
		let v = (input || '').replace(/[^0-9]/g, '');
		if (v.length > 0 && v[0] !== '3' && v[0] !== '4') v = '';
		return v.substring(0, 7);
	}

	function validateBusinessName(name: string): string | null {
		const s = (name ?? '').trim();
		if (!s) return 'Le nom est obligatoire.';
		if (s.length < 2) return 'Au moins 2 caractères.';
		if (s.length > 100) return 'Maximum 100 caractères.';
		if (!/[a-zA-ZÀ-ÿ]/.test(s)) return 'Le nom doit contenir au moins une lettre.';
		return null;
	}

	function validateWhatsappNumber(phone: string): string | null {
		const p = (phone ?? '').trim();
		if (!p) return 'Le numéro WhatsApp est obligatoire.';
		if (!/^[34]\d{6}$/.test(p)) return 'Numéro invalide (ex: 3712345).';
		return null;
	}

	function validateDescription(desc: string): string | null {
		const d = (desc ?? '').trim();
		if (!d) return 'La description est obligatoire.';
		if (d.length < 5) return 'Au moins 5 caractères.';
		if (d.length > 255) return 'Maximum 255 caractères.';
		return null;
	}

	// Clear specific field errors reactively
	$effect(() => {
		if (profile.categories.length > 0 && fieldErrors.categories) {
			fieldErrors.categories = '';
		}
	});

	$effect(() => {
		if (profile.locations.length > 0 && fieldErrors.locations) {
			fieldErrors.locations = '';
		}
	});

	$effect(() => {
		if (profile.businessName && fieldErrors.businessName) {
			fieldErrors.businessName = '';
		}
	});

	$effect(() => {
		if (profile.whatsappNumber && fieldErrors.whatsappNumber) {
			fieldErrors.whatsappNumber = '';
		}
	});

	$effect(() => {
		if (profile.description && fieldErrors.description) {
			fieldErrors.description = '';
		}
	});
</script>

<div class="mx-auto max-w-7xl p-4 md:p-6">
	<!-- Header -->
	<div class="mb-6">
		<h1 class="text-2xl font-bold text-gray-900 md:text-3xl">Paramètres</h1>
		<p class="mt-1 text-sm text-gray-600">Gérez les paramètres de votre boutique</p>
	</div>

	{#if loading}
		<div class="flex h-64 items-center justify-center">
			<LoadingIcon class="h-8 w-8 animate-spin text-yellow-500" />
		</div>
	{:else}
		<!-- Success Message -->
		{#if successMsg}
			<div class="mb-6 rounded-lg border border-green-200 bg-green-50 p-4">
				<p class="text-sm text-green-600">{successMsg}</p>
			</div>
		{/if}

		<!-- Error Message -->
		{#if errorMsg}
			<div class="mb-6 rounded-lg border border-red-200 bg-red-50 p-4">
				<p class="text-sm text-red-600">{errorMsg}</p>
			</div>
		{/if}

		<div class="grid gap-6 lg:grid-cols-4">
			<!-- Sidebar Navigation -->
			<div class="lg:col-span-1">
				<nav class="space-y-1">
					<button
						onclick={() => (activeSection = 'profile')}
						class={`flex w-full items-center rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
							activeSection === 'profile'
								? 'bg-yellow-50 text-yellow-700'
								: 'text-gray-700 hover:bg-gray-50'
						}`}
					>
						<Shop class="mr-3 h-5 w-5" />
						<span>Profil de la boutique</span>
					</button>
					<button
						onclick={() => (activeSection = 'account')}
						class={`flex w-full items-center rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
							activeSection === 'account'
								? 'bg-yellow-50 text-yellow-700'
								: 'text-gray-700 hover:bg-gray-50'
						}`}
					>
						<UserSettingsIcon class="mr-3 h-5 w-5" />
						<span>Compte</span>
					</button>
					<button
						onclick={() => (activeSection = 'notifications')}
						class={`flex w-full items-center rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
							activeSection === 'notifications'
								? 'bg-yellow-50 text-yellow-700'
								: 'text-gray-700 hover:bg-gray-50'
						}`}
					>
						<svg class="mr-3 h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9"
							></path>
						</svg>
						<span>Notifications</span>
					</button>
				</nav>
			</div>

			<!-- Content Area -->
			<div class="lg:col-span-3">
				{#if activeSection === 'profile'}
					<!-- Profile Section -->
					<div class="rounded-lg border border-gray-200 bg-white shadow-sm">
						<div class="border-b border-gray-200 px-6 py-4">
							<h2 class="text-lg font-semibold text-gray-900">Profil de la boutique</h2>
							<p class="mt-1 text-sm text-gray-600">
								Mettez à jour les informations de votre boutique
							</p>
						</div>

						<div class="space-y-6 p-6">
							<!-- Logo -->
							<div>
								<label for="logo-upload" class="mb-2 block text-sm font-medium text-gray-700">Logo de la boutique</label>
								<div class="flex items-center gap-4">
									<div class="h-24 w-24 flex-shrink-0 overflow-hidden rounded-lg border-2 border-gray-200">
										{#if logoPreview}
											<img
												src={logoPreview}
												alt="Logo"
												class="h-full w-full object-cover"
											/>
										{:else}
											<div class="flex h-full w-full items-center justify-center bg-gray-100">
												<Shop class="h-8 w-8 text-gray-400" />
											</div>
										{/if}
									</div>
									<div>
										<input
											type="file"
											id="logo-upload"
											accept="image/*"
											onchange={handleLogoChange}
											class="block w-full text-sm text-gray-500 file:mr-4 file:rounded-lg file:border-0 file:bg-yellow-50 file:px-4 file:py-2 file:text-sm file:font-medium file:text-yellow-700 hover:file:bg-yellow-100"
										/>
										{#if fieldErrors.logoFile}
											<p class="mt-1 text-sm text-red-600">{fieldErrors.logoFile}</p>
										{/if}
										<p class="mt-1 text-xs text-gray-500">PNG, JPG jusqu'à 5MB</p>
									</div>
								</div>
							</div>

							<!-- Business Name -->
							<div>
								<label for="businessName" class="mb-2 block text-sm font-medium text-gray-700">
									Nom de la boutique <span class="text-red-500">*</span>
								</label>
								<input
									type="text"
									id="businessName"
									bind:value={profile.businessName}
									onblur={(e) => (profile.businessName = sanitizeText(e.currentTarget.value))}
									placeholder="Entrez le nom de votre boutique"
									class={`w-full rounded-lg border px-4 py-2 focus:outline-none focus:ring-2 ${
										showErrors && fieldErrors.businessName
											? 'border-red-300 focus:border-red-500 focus:ring-red-500'
											: 'border-gray-300 focus:border-yellow-500 focus:ring-yellow-500'
									}`}
								/>
								{#if showErrors && fieldErrors.businessName}
									<p class="mt-1 text-sm text-red-600">{fieldErrors.businessName}</p>
								{/if}
							</div>

							<!-- WhatsApp Number -->
							<div>
								<label for="whatsappNumber" class="mb-2 block text-sm font-medium text-gray-700">
									Numéro WhatsApp <span class="text-red-500">*</span>
								</label>
								<div class="flex gap-2">
									<span
										class="inline-flex items-center rounded-lg border border-gray-300 bg-gray-50 px-4 py-2 text-sm text-gray-700"
									>
										+269
									</span>
									<input
										type="tel"
										id="whatsappNumber"
										bind:value={profile.whatsappNumber}
										oninput={(e) => (profile.whatsappNumber = sanitizePhone(e.currentTarget.value))}
										placeholder="3712345"
										maxlength="7"
										class={`flex-1 rounded-lg border px-4 py-2 focus:outline-none focus:ring-2 ${
											showErrors && fieldErrors.whatsappNumber
												? 'border-red-300 focus:border-red-500 focus:ring-red-500'
												: 'border-gray-300 focus:border-yellow-500 focus:ring-yellow-500'
										}`}
									/>
								</div>
								{#if showErrors && fieldErrors.whatsappNumber}
									<p class="mt-1 text-sm text-red-600">{fieldErrors.whatsappNumber}</p>
								{/if}
							</div>

							<!-- Categories -->
							<div>
							<div id="categories-label" class="mb-2 block text-sm font-medium text-gray-700">
								Catégories <span class="text-red-500">*</span>
							</div>
							<CategoryMultiSelect bind:value={profile.categories} />
							{#if showErrors && fieldErrors.categories}
								<p class="mt-1 text-sm text-red-600">{fieldErrors.categories}</p>
							{/if}
						</div>

						<!-- Locations -->
						<div>
							<div id="locations-label" class="mb-2 block text-sm font-medium text-gray-700">
								Emplacements <span class="text-red-500">*</span>
							</div>
							<LocationMultiSelect bind:value={profile.locations} />
							{#if showErrors && fieldErrors.locations}
								<p class="mt-1 text-sm text-red-600">{fieldErrors.locations}</p>
							{/if}
						</div>

						<!-- Description -->
							<div>
								<label for="description" class="mb-2 block text-sm font-medium text-gray-700">
									Description <span class="text-red-500">*</span>
								</label>
								<textarea
									id="description"
									bind:value={profile.description}
									rows="4"
									placeholder="Décrivez votre boutique..."
									class={`w-full rounded-lg border px-4 py-2 focus:outline-none focus:ring-2 ${
										showErrors && fieldErrors.description
											? 'border-red-300 focus:border-red-500 focus:ring-red-500'
											: 'border-gray-300 focus:border-yellow-500 focus:ring-yellow-500'
									}`}
								></textarea>
								<p class="mt-1 text-xs text-gray-500">
									{profile.description.length}/255 caractères
								</p>
								{#if showErrors && fieldErrors.description}
									<p class="mt-1 text-sm text-red-600">{fieldErrors.description}</p>
								{/if}
							</div>

							<!-- Save Button -->
							<div class="flex justify-end">
								<button
									onclick={handleSaveProfile}
									disabled={saving}
									class="flex items-center gap-2 rounded-lg bg-yellow-500 px-6 py-2 text-sm font-medium text-white transition-colors hover:bg-yellow-600 disabled:opacity-50 disabled:cursor-not-allowed"
								>
									{#if saving}
										<LoadingIcon class="h-4 w-4 animate-spin" />
										<span>Enregistrement...</span>
									{:else}
										<span>Enregistrer les modifications</span>
									{/if}
								</button>
							</div>
						</div>
					</div>
				{:else if activeSection === 'account'}
					<!-- Account Section -->
					<div class="rounded-lg border border-gray-200 bg-white shadow-sm">
						<div class="border-b border-gray-200 px-6 py-4">
							<h2 class="text-lg font-semibold text-gray-900">Paramètres du compte</h2>
							<p class="mt-1 text-sm text-gray-600">
								Gérez les paramètres de votre compte
							</p>
						</div>

						<div class="space-y-6 p-6">
							<div>
								<h3 class="text-sm font-medium text-gray-900">Numéro de téléphone</h3>
								<p class="mt-1 text-sm text-gray-600">
									+269 {$userWhatsappNumber || 'Non défini'}
								</p>
								<p class="mt-2 text-xs text-gray-500">
									Pour modifier votre numéro de téléphone, veuillez nous contacter
								</p>
							</div>

							<div class="border-t border-gray-200 pt-6">
								<h3 class="text-sm font-medium text-red-900">Zone de danger</h3>
								<p class="mt-1 text-sm text-gray-600">
									Actions irréversibles sur votre compte
								</p>
								<button
									class="mt-4 rounded-lg border border-red-300 bg-white px-4 py-2 text-sm font-medium text-red-700 transition-colors hover:bg-red-50"
								>
									Supprimer mon compte
								</button>
							</div>
						</div>
					</div>
				{:else if activeSection === 'notifications'}
					<!-- Notifications Section -->
					<div class="rounded-lg border border-gray-200 bg-white shadow-sm">
						<div class="border-b border-gray-200 px-6 py-4">
							<h2 class="text-lg font-semibold text-gray-900">Préférences de notification</h2>
							<p class="mt-1 text-sm text-gray-600">
								Gérez comment vous souhaitez recevoir les notifications
							</p>
						</div>

						<div class="space-y-6 p-6">
							<div class="flex items-center justify-between">
								<div>
									<h3 class="text-sm font-medium text-gray-900">Nouvelles demandes</h3>
									<p class="text-sm text-gray-600">Recevez une notification pour chaque nouvelle demande</p>
								</div>
								<input type="checkbox" checked class="h-5 w-5 rounded border-gray-300 text-yellow-500 focus:ring-yellow-500" />
							</div>

							<div class="flex items-center justify-between">
								<div>
									<h3 class="text-sm font-medium text-gray-900">Mises à jour de produits</h3>
									<p class="text-sm text-gray-600">Notifications sur l'état de vos produits</p>
								</div>
								<input type="checkbox" checked class="h-5 w-5 rounded border-gray-300 text-yellow-500 focus:ring-yellow-500" />
							</div>

							<div class="flex items-center justify-between">
								<div>
									<h3 class="text-sm font-medium text-gray-900">Rapport hebdomadaire</h3>
									<p class="text-sm text-gray-600">Recevez un résumé de vos performances chaque semaine</p>
								</div>
								<input type="checkbox" class="h-5 w-5 rounded border-gray-300 text-yellow-500 focus:ring-yellow-500" />
							</div>
						</div>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>

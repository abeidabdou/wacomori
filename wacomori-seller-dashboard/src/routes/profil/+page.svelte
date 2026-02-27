<script lang="ts">
	import { goto } from '$app/navigation';
	import WacomoriLogo from '$lib/images/wacomori.png?enhanced';
	import Loading from '$lib/wacomori-icons/loading.svg?component';
	import Shop from '$lib/wacomori-icons/shop.svg?component';
	import WhatsAppLogo from '$lib/wacomori-icons/whatsapp-logo.svg?component';
	import WarningIcon from '$lib/wacomori-icons/warning-icon.svg?component';
	import { categoryOptions } from '$lib/components/categories';
	import CategoryMultiSelect from '$lib/components/CategoryMultiSelect.svelte';
	import LocationMultiSelect from '$lib/components/LocationMultiSelect.svelte';
	import { cityOptions, islandOptions } from '$lib/components/locations';
	import {
		createProfilActive,
		sideBarDisplay,
		userWhatsappNumber
	} from '$lib/components/reusable-variables';
	import { onMount } from 'svelte';

	let loading = $state(false);
	let errorMsg = $state('');
	let fieldErrors = $state<{
		businessName?: string;
		whatsappNumber?: string;
		categories?: string;
		locations?: string;
		description?: string;
		logoFile?: string;
	}>({});

	// Form fields
	let logoUrl = $state('');
	let logoFile: File | null = null;
	let logoUploading = $state(false);
	let logoPreview = $state('');
	let businessName = $state('');
	let whatsappNumber = $state($userWhatsappNumber);
	let categories = $state<string[]>([]);
	let locations = $state<{ island: string; city: string }[]>([]);
	let description = $state('');
	// Errors should only be visible after first submit click
	let showErrors = $state(false);

	// Clear specific field errors reactively when user fixes them (Svelte 5 runes)
	$effect(() => {
		if (categories.length > 0 && fieldErrors.categories) fieldErrors.categories = '';
	});

	$effect(() => {
		if (locations.length > 0 && fieldErrors.locations) fieldErrors.locations = '';
	});

	onMount(() => {
		createProfilActive.set(true);
	});

	// Allow only letters, numbers, space, and punctuation .,'-
	function allowedDescription(input: string): string {
		if (!input) return '';
		const re = /[\p{L}\p{N} .,'-]/u; // Unicode letters/numbers
		let out = '';
		for (const ch of input.normalize('NFC')) {
			if (re.test(ch)) out += ch;
		}
		return out;
	}

	// --- Validation & Sanitization helpers ---
	function resetFieldErrors() {
		fieldErrors = {};
	}

	function sanitizeText(
		input: string,
		{ allowNewlines = false }: { allowNewlines?: boolean } = {}
	) {
		if (!input) return '';
		let s = input.normalize('NFC');
		// Strip control chars and angle brackets; collapse whitespace; trim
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

	function validateWhatsapp(value: string): string | null {
		const v = sanitizePhone(value);
		if (!v) return 'Le numéro WhatsApp est obligatoire.';
		if (v.length !== 7) return 'Le numéro doit contenir 7 chiffres (ex: 3xxxxxx ou 4xxxxxx).';
		return null;
	}

	function validateCategoriesValue(list: string[]): string | null {
		if (!list || list.length === 0) return 'Sélectionnez au moins une catégorie.';
		if (list.length > 10) return 'Maximum 10 catégories.';
		return null;
	}

	function validateLocationsValue(list: { island: string; city: string }[]): string | null {
		if (!list || list.length === 0) return 'Sélectionnez au moins une localisation.';
		return null;
	}

	function validateDescriptionValue(text: string): string | null {
		const s = (text ?? '').trim();
		if (s.length < 5) return 'Veuillez entrer une description.';
		if (s.length > 255) return 'Maximum 255 caractères.';
		return null;
	}

	const MAX_LOGO_SIZE = 2 * 1024 * 1024; // 2MB
	const ALLOWED_LOGO_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/svg+xml'];
	function validateLogo(file: File | null): string | null {
		if (!file) return null; // optional
		if (!ALLOWED_LOGO_TYPES.includes(file.type)) return "Format d'image non pris en charge.";
		if (file.size > MAX_LOGO_SIZE) return 'Image trop volumineuse (max 2MB).';
		return null;
	}

	// Preview and store image for later
	function handleLogoChange(event: Event) {
		const input = event.target as HTMLInputElement;
		if (!input.files || input.files.length === 0) return;
		const file = input.files[0];
		const err = validateLogo(file);
		if (err) {
			fieldErrors.logoFile = err;
			logoFile = null;
			logoPreview = '';
			errorMsg = '';
			return;
		}
		fieldErrors.logoFile = '';
		logoFile = file;
		logoPreview = URL.createObjectURL(file);
		errorMsg = '';
	}

	async function submit() {
		loading = true;
		errorMsg = '';
		logoUploading = false;
		try {
			// Show errors after user clicks submit
			showErrors = true;
			// Validate all fields before any network request
			resetFieldErrors();
			const bnErr = validateBusinessName(businessName);
			if (bnErr) fieldErrors.businessName = bnErr;
			const waErr = validateWhatsapp(whatsappNumber);
			if (waErr) fieldErrors.whatsappNumber = waErr;
			const catErr = validateCategoriesValue(categories);
			if (catErr) fieldErrors.categories = catErr;
			const locErr = validateLocationsValue(locations);
			if (locErr) fieldErrors.locations = locErr;
			const descErr = validateDescriptionValue(description);
			if (descErr) fieldErrors.description = descErr;
			const logoErr = validateLogo(logoFile);
			if (logoErr) fieldErrors.logoFile = logoErr;
			const hasErrors = Object.values(fieldErrors).some((v) => v && v.length > 0);
			if (hasErrors) {
				errorMsg = 'Veuillez corriger les champs en rouge.';
				return;
			}

			// Prepare payload values
			const cleanWhatsapp = sanitizePhone(whatsappNumber);
			const cleanCategories = Array.from(new Set(categories.map((c) => sanitizeText(c)))).filter(
				Boolean
			);
			const cleanLocations = locations
				.map((l) => ({ island: sanitizeText(l.island), city: sanitizeText(l.city) }))
				.filter((l) => l.island && l.city);
			const cleanDescription = description;

			let fileId = logoUrl;
			// upload the logo
			if (logoFile) {
				logoUploading = true;
				const formData = new FormData();
				formData.append('image', logoFile);
				const res = await fetch('/api/seller/image', {
					method: 'POST',
					credentials: 'include',
					body: formData
				});
				const data = await res.json();
				if (!res.ok) throw new Error(data.error || "Erreur lors de l'upload de l'image.");
				fileId = data.fileId;
				logoUrl = fileId;
				logoUploading = false;
			}

			const res = await fetch('/api/seller/profile', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				credentials: 'include',
				body: JSON.stringify({
					logo_url: fileId,
					business_name: businessName,
					whatsapp_number: cleanWhatsapp,
					categories: cleanCategories,
					locations: cleanLocations,
					description: cleanDescription
				})
			});
			if (!res.ok) {
				const data = await res.json();
				throw new Error(data.error || 'Erreur lors de la sauvegarde du profil.');
			}
			goto('/');
		} catch (e: any) {
			errorMsg = e.message || 'Erreur inattendue.';
		} finally {
			loading = false;
			logoUploading = false;
		}
	}

	function isErrorMessage(message: string): boolean {
		return (
			message.includes('ERROR') ||
			message.includes('FAILED') ||
			message.includes('INVALID') ||
			message.includes('corriger')
		);
	}
</script>

<div class="min-h-screen bg-gradient-to-br from-gray-50 via-white to-gray-100">
	<!-- Header Section -->
	<div class="bg-white/90">
		<div class="mx-auto flex max-w-2xl flex-wrap items-center justify-center gap-4 px-6 py-10">
			<enhanced:img src={WacomoriLogo} alt="Wacomori logo in full" class="h-8 w-auto" />
			<div class="text-center">
				<h1
					class="mb-2 text-2xl font-semibold leading-tight tracking-tight text-gray-900 md:text-3xl"
				>
					Créer votre profil vendeur.
				</h1>
				<p class="text-sm text-gray-600 md:text-base">Remplissez les champs ci-dessous</p>
			</div>
		</div>
	</div>

	<!-- Main Content -->
	<div class="mx-auto max-w-2xl px-4 pb-12 md:px-6">
		<div class="bg-white/95 p-8 shadow-xl md:p-10">
			<form
				onsubmit={(e) => {
					e.preventDefault();
					submit();
				}}
				class="space-y-7"
			>
				<!-- Warning Box -->
				<div class="mx-auto max-w-md">
					<div class="mb-4 flex gap-2 p-3">
						<WarningIcon class="h-6 w-6 text-yellow-600" />
						<div>
							<p class="mt-1 text-xs text-yellow-700">
								Les cases marquées d'un astérisque (*) sont obligatoires.
							</p>
						</div>
					</div>
				</div>

				<!-- Message Display -->
				{#if errorMsg}
					<div
						class="rounded-md p-3 text-center text-sm {isErrorMessage(errorMsg)
							? 'border border-red-200 bg-red-50 text-red-800'
							: 'border border-emerald-200 bg-emerald-50 text-emerald-800'}"
						role="status"
						aria-live="polite"
					>
						{errorMsg}
					</div>
				{/if}

				<!-- Logo/photo upload (simple inline preview) -->
				<div class="mb-4 flex flex-col">
					<label for="logoFile" class="mb-2 text-sm font-medium text-gray-800"
						>Logo de votre boutique</label
					>
					<div class="flex items-center gap-4">
						<input
							id="logoFile"
							type="file"
							accept="image/*"
							class="hidden"
							onchange={handleLogoChange}
						/>
						<button
							type="button"
							class="rounded-md border border-gray-300 bg-gray-50 px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-100 focus:outline-none focus-visible:border-blue-500 focus-visible:ring-2 focus-visible:ring-blue-500"
							aria-label="Choisir une image de profil"
							title="Choisir une image"
							onclick={() => document.getElementById('logoFile')?.click()}
						>
							{logoPreview ? 'Changer' : 'Choisir une image'}
						</button>
						{#if logoUploading}
							<Loading class="ml-2 h-5 w-5 animate-spin text-blue-500" />
						{/if}
					</div>
					{#if fieldErrors.logoFile}
						<p class="mt-1 text-xs text-red-600">{fieldErrors.logoFile}</p>
					{/if}
					{#if logoPreview}
						<img src={logoPreview} alt="Aperçu du logo" class="mt-2 h-auto w-48" />
					{/if}
					<div class="mt-1 text-xs text-gray-500">
						{logoPreview ? 'Image sélectionnée' : 'Aucune image sélectionnée'}
					</div>
				</div>

				<div>
					<label class="mb-2 block text-sm font-medium text-gray-800" for="businessName"
						>Nom de la boutique *</label
					>
					<div class="relative">
						<input
							id="businessName"
							type="text"
							class="w-full rounded-lg border {showErrors && fieldErrors.businessName
								? 'border-red-300'
								: 'border-gray-200'} px-4 py-2 text-base placeholder-gray-400 transition focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/50"
							bind:value={businessName}
							minlength="2"
							maxlength="100"
							oninput={(e) => {
								const target = e.target as HTMLInputElement | null;
								if (target) {
									businessName = target.value;
									fieldErrors.businessName = '';
									errorMsg = '';
								}
							}}
							onblur={() => {
								fieldErrors.businessName = validateBusinessName(businessName) || '';
							}}
						/>
						<div class="absolute inset-y-0 right-0 flex items-center pr-2">
							<Shop class="h-6 text-gray-400" />
						</div>
					</div>
					{#if showErrors && fieldErrors.businessName}
						<p class="mt-1 text-xs text-red-600">{fieldErrors.businessName}</p>
					{/if}
				</div>

				<div>
					<label class="mb-1 block text-sm font-medium text-gray-800" for="whatsappNumber"
						>Numéro WhatsApp de la boutique *</label
					>
					<label class="mb-1 block text-xs text-gray-500" for="whatsappNumber"
						>Les clients et notre équipe vous contacteront sur ce numéro.</label
					>
					<div class="relative w-60">
						<div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
							<span class="text-sm font-medium text-gray-500">+256</span>
						</div>
						<input
							id="whatsappNumber"
							class="w-full rounded-lg border {showErrors && fieldErrors.whatsappNumber
								? 'border-red-300'
								: 'border-gray-200'} px-4 py-2 pl-16 pr-8 text-base tracking-widest placeholder-gray-400 transition focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/50"
							type="tel"
							pattern="[0-9]*"
							bind:value={whatsappNumber}
							inputmode="numeric"
							oninput={(e) => {
								const target = e.target as HTMLInputElement | null;
								if (target) {
									const value = sanitizePhone(target.value);
									target.value = value;
									whatsappNumber = value;
									fieldErrors.whatsappNumber = '';
									errorMsg = '';
								}
							}}
							onblur={() => (fieldErrors.whatsappNumber = validateWhatsapp(whatsappNumber) || '')}
						/>

						<div class="absolute inset-y-0 right-0 flex items-center pr-2">
							<WhatsAppLogo class="h-6 text-gray-400" />
						</div>
					</div>
					{#if showErrors && fieldErrors.whatsappNumber}
						<p class="mt-1 text-xs text-red-600">{fieldErrors.whatsappNumber}</p>
					{/if}
				</div>

				<div>
					<label class="mb-1 block text-sm font-medium text-gray-800" for="categories"
						>Catégories *</label
					>
					<label class="text-xs text-gray-500" for="categories"
						>Vous pouvez sélectionner plusieurs catégories</label
					>
					<CategoryMultiSelect
						id="categories"
						bind:value={categories}
						options={$categoryOptions}
						error={showErrors && Boolean(fieldErrors.categories)}
					/>
					{#if showErrors && fieldErrors.categories}
						<p class="mt-1 text-xs text-red-600">{fieldErrors.categories}</p>
					{/if}
				</div>

				<div>
					<label class="mb-1 block text-sm font-medium text-gray-800" for="locations"
						>Localisation (Île et Ville/Village) *</label
					>
					<label class="text-xs text-gray-500" for="locations"
						>Vous pouvez sélectionner plusieurs localisations</label
					>
					<LocationMultiSelect
						id="locations"
						bind:value={locations}
						islands={$islandOptions}
						citiesByIsland={$cityOptions}
						error={showErrors && Boolean(fieldErrors.locations)}
					/>
					{#if showErrors && fieldErrors.locations}
						<p class="mt-1 text-xs text-red-600">{fieldErrors.locations}</p>
					{/if}
				</div>

				<div>
					<label class="mb-2 block text-sm font-medium text-gray-800" for="description"
						>Description *</label
					>
					<textarea
						id="description"
						class="w-full rounded-lg border {showErrors && fieldErrors.description
							? 'border-red-300'
							: 'border-gray-200'} px-4 py-2 text-base placeholder-gray-400 transition focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/50"
						placeholder="Donnez une petite description qui distingue votre boutique des autres..."
						bind:value={description}
						oninput={(e) => {
							const target = e.target as HTMLTextAreaElement | null;
							if (!target) return;
							const start = target.selectionStart ?? target.value.length;
							const filtered = allowedDescription(target.value);
							if (filtered !== target.value) {
								target.value = filtered;
								// Try to keep caret in a reasonable position
								const delta = target.value.length - filtered.length;
								target.selectionStart = target.selectionEnd = Math.max(
									0,
									start - Math.max(0, delta)
								);
							}
							description = target.value;
							// Clear description-specific and global errors on input
							fieldErrors.description = '';
							errorMsg = '';
						}}
						onblur={() => (fieldErrors.description = validateDescriptionValue(description) || '')}
						minlength="5"
						maxlength="255"
					></textarea>
					<div class="mt-1 text-right">
						<span class="text-xs text-gray-500">{description.length}/255</span>
					</div>
					{#if showErrors && fieldErrors.description}
						<p class="mt-1 text-xs text-red-600">{fieldErrors.description}</p>
					{/if}
				</div>

				<button
					type="submit"
					class="flex w-full items-center justify-center space-x-2 rounded-lg bg-blue-600 px-4 py-3 text-base font-semibold text-white shadow-md transition-colors duration-150 hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-400/70 active:bg-blue-800 disabled:cursor-not-allowed disabled:bg-gray-400"
					disabled={loading}
				>
					{#if loading}
						<Loading class="h-5 w-5 animate-spin" />
						<span>Enregistrement...</span>
					{:else}
						<span>Enregistrer et continuer</span>
					{/if}
				</button>
			</form>
		</div>
	</div>
</div>

<script lang="ts">
	import { onMount } from 'svelte';
	import PhoneFamilyStyle from '$lib/wacomori-icons/phone-style-family.svg?component';
	import PadLockLocked from '$lib/wacomori-icons/padlock-locked.svg?component';
	import CheckStatus from '$lib/wacomori-icons/check-status.svg?component';
	import Loading from '$lib/wacomori-icons/loading.svg?component';
	import Account from '$lib/wacomori-icons/account.svg?component';
	import WhatsAppLogo from '$lib/wacomori-icons/whatsapp-logo.svg?component';
	import WarningIcon from '$lib/wacomori-icons/warning-icon.svg?component';

	let phone = $state('');
	let otp = $state('');
	let phoneError = $state(false);
	let otpError = $state(false);
	let name = $state('');
	let nameError = $state(false);
	let redirectUrl = $state('');
	let message = $state('');
	let loading = $state(false);
	let progressStep = $state(1);

	// Cooldown management
	let cooldownState = $state({
		active: false,
		remainingSeconds: 0,
		intervalId: null as number | null
	});

	// Clear message when step changes
	$effect(() => {
		progressStep; // Watch for step changes
		message = '';
		phoneError = false;
		otpError = false;
		name; // Watch for name changes
		message = '';
		nameError = false;
	});

	// Cleanup interval on component destroy
	$effect(() => {
		return () => {
			if (cooldownState.intervalId) {
				clearInterval(cooldownState.intervalId);
			}
		};
	});

	onMount(() => {
		const url = new URL(window.location.href);
		const defaultRedirect = window.location.origin.replace(/:\d+$/, ':5173');
		redirectUrl = url.searchParams.get('redirect') || defaultRedirect;
	});

	// Helper function to check if message is an error
	function isErrorMessage(message: string): boolean {
		return (
			message.includes('error') ||
			message.includes('Invalid') ||
			message.includes('Failed') ||
			message.includes('échec') ||
			message.includes('Erreur') ||
			message.includes('invalide')
		);
	}

	// Centralized cooldown management
	function startCooldown(seconds: number = 60) {
		// Clear any existing cooldown
		if (cooldownState.intervalId) {
			clearInterval(cooldownState.intervalId);
		}

		cooldownState.active = true;
		cooldownState.remainingSeconds = seconds;

		cooldownState.intervalId = setInterval(() => {
			cooldownState.remainingSeconds--;
			if (cooldownState.remainingSeconds <= 0) {
				clearCooldown();
			}
		}, 1000);
	}

	function clearCooldown() {
		if (cooldownState.intervalId) {
			clearInterval(cooldownState.intervalId);
			cooldownState.intervalId = null;
		}
		cooldownState.active = false;
		cooldownState.remainingSeconds = 0;
	}

	// Function to request OTP
	async function requestOTP() {
		message = '';
		loading = true;
		try {
			const fullPhoneNumber = '+256' + phone;
			const res = await fetch('/api/auth/request-otp', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ phone: fullPhoneNumber })
			});
			const data = await res.json();
			if (res.ok) {
				progressStep = 2;
				message = data.message;
				phoneError = false;
				startCooldown(); // Start 60-second cooldown
			} else if (res.status === 429) {
				// Handle different types of rate limiting
				if (data.rate_limit_remaining) {
					// 2-hour rate limit exceeded
					message = data.error;
					phoneError = true;
					// No cooldown timer for rate limit - user must wait the full time
				} else if (data.cooldown_remaining) {
					// 60-second cooldown from recent request
					message = data.error;
					phoneError = true;
					startCooldown(data.cooldown_remaining);
				} else {
					// Generic rate limit message
					message = data.error;
					phoneError = true;
				}
			} else {
				message = data.error;
				phoneError = true;
			}
		} catch (e) {
			message = 'Erreur réseau';
			phoneError = true;
		}
		loading = false;
	}

	// Function to verify OTP
	async function verifyOTP() {
		loading = true;
		message = '';
		try {
			const fullPhoneNumber = '+256' + phone;
			const res = await fetch('/api/auth/verify-otp', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				credentials: 'include', // important for cookies
				body: JSON.stringify({ phone: fullPhoneNumber, otp })
			});
			const data = await res.json();
			if (res.ok) {
				if (data.complete) {
					otpError = false;
					window.location.replace(redirectUrl);
				} else {
					otpError = false;
					progressStep = 3;
				}
			} else {
				message = data.error;
				otpError = true;
			}
		} catch (e) {
			message = 'Erreur réseau';
			otpError = true;
		}
		loading = false;
	}

	// Sanitize and validate name input
	function sanitizeName(input: string): string {
		// Remove leading/trailing whitespace
		let sanitized = input.trim();

		// Remove multiple consecutive spaces
		sanitized = sanitized.replace(/\s+/g, ' ');

		// Remove special characters except letters, spaces, hyphens, and apostrophes
		sanitized = sanitized.replace(/[^a-zA-ZÀ-ÿ\s\-']/g, '');

		return sanitized;
	}

	function validateName(name: string): { isValid: boolean; error: string } {
		const sanitized = sanitizeName(name);

		if (!sanitized) {
			return { isValid: false, error: 'Le nom est obligatoire' };
		}

		if (sanitized.length < 2) {
			return { isValid: false, error: 'Le nom doit contenir au moins 2 caractères' };
		}

		if (sanitized.length > 100) {
			return { isValid: false, error: 'Le nom ne peut pas dépasser 100 caractères' };
		}

		// Check for valid name format (at least one letter)
		if (!/[a-zA-ZÀ-ÿ]/.test(sanitized)) {
			return { isValid: false, error: 'Le nom doit contenir au moins une lettre' };
		}

		return { isValid: true, error: '' };
	}

	async function submitInfo() {
		// Validate name before submitting
		const validation = validateName(name);
		if (!validation.isValid) {
			message = validation.error;
			nameError = true;
			return;
		}

		loading = true;
		message = '';

		try {
			const sanitizedName = sanitizeName(name);
			const res = await fetch('/api/auth/submit-info', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				credentials: 'include',
				body: JSON.stringify({ name: sanitizedName })
			});
			const data = await res.json();
			if (res.ok) {
				message = 'Informations enregistrées! Redirection...';
				nameError = false;
				console.log(redirectUrl);
				window.location.replace(redirectUrl);
			} else {
				message = data.error || "Échec de l'enregistrement des informations";
				nameError = true;
			}
		} catch (e) {
			message = 'Erreur réseau';
			nameError = true;
		}
		loading = false;
	}
</script>

<div class="min-h-screen bg-gray-50">
	{#if progressStep !== 3}
		<!-- Header Section -->
		<div class="border-b bg-white shadow-sm">
			<div class="mx-auto max-w-md px-4 py-6">
				<div class="text-center">
					<h1 class="text-2xl font-bold text-gray-900">Connexion Sécurisée</h1>
					<p class="mt-1 text-sm text-gray-600">Vérification par code WhatsApp</p>
				</div>
			</div>
		</div>

		<!-- Progress Steps -->
		<div class="mx-auto max-w-md px-4 py-4">
			<div class="mb-6 flex items-center justify-between">
				<div class="flex items-center">
					<div
						class="h-8 w-8 rounded-full {progressStep === 1
							? 'bg-yellow-500'
							: 'bg-gray-300'} flex items-center justify-center"
					>
						<span class="text-sm font-bold text-white">1</span>
					</div>
					<div
						class="ml-2 text-sm {progressStep === 1
							? 'font-medium text-yellow-600'
							: 'text-gray-500'}"
					>
						Téléphone
					</div>
				</div>
				<div class="mx-3 h-0.5 flex-1 {progressStep === 2 ? 'bg-yellow-500' : 'bg-gray-300'}"></div>
				<div class="flex items-center">
					<div
						class="h-8 w-8 rounded-full {progressStep === 2
							? 'bg-yellow-500'
							: 'bg-gray-300'} flex items-center justify-center"
					>
						<span class="text-sm font-bold text-white">2</span>
					</div>
					<div
						class="ml-2 text-sm {progressStep === 2
							? 'font-medium text-yellow-600'
							: 'text-gray-500'}"
					>
						Code
					</div>
				</div>
			</div>
		</div>

		<!-- Warning Box -->
		<div class="mx-auto max-w-md px-4">
			<div
				class="mb-4 flex gap-2 rounded-md border border-yellow-300 bg-yellow-50 p-3 shadow"
			>
				<WarningIcon class="h-8 w-8 text-yellow-600" />
				<div>
					<p class="mt-1 text-xs text-yellow-700">
						Si vous quittez ou actualisez la page avant d'avoir terminé, vous devrez recommencer le
						processus d'authentification depuis le début.
					</p>
				</div>
			</div>
		</div>

		<!-- Main Content -->
		<div class="mx-auto max-w-md px-4 pb-8">
			<div class="rounded-lg border border-gray-200 bg-white shadow-md">
				{#if progressStep === 1}
					<!-- Step 1: Phone Number -->
					<div class="p-6">
						<div class="mb-6 text-center">
							<div
								class="mx-auto mb-3 flex h-16 w-16 items-center justify-center rounded-full bg-yellow-100"
							>
								<WhatsAppLogo class="h-8 w-8 text-yellow-600" />
							</div>
							<h2 class="text-xl font-semibold text-gray-900">Saisissez votre WhatsApp</h2>
							<p class="mt-1 text-sm text-gray-600">
								Nous enverrons un code de vérification à 6 chiffres
							</p>
						</div>

						<form
							onsubmit={(e) => {
								e.preventDefault();
								requestOTP();
							}}
							class="space-y-4"
						>
							<!-- Message Display -->
							{#if message}
								<div
									class="rounded-md p-3 text-center text-sm {isErrorMessage(message)
										? 'border border-red-200 bg-red-50 text-red-800'
										: 'border border-green-200 bg-green-50 text-green-800'}"
								>
									{message}
								</div>
							{/if}

							<div>
								<label for="phone" class="mb-2 block text-sm font-medium text-gray-700"
									>Numéro de téléphone</label
								>
								<div class="relative">
									<div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
										<span class="text-sm font-medium text-gray-500">+256</span>
									</div>
									<input
										id="phone"
										class="w-full rounded-md border py-3 pl-16 pr-12 text-sm tracking-widest transition-colors focus:outline-none {phoneError
											? 'border-red-300 focus:border-red-500 focus:ring-red-500'
											: 'border-gray-300 focus:border-yellow-500 focus:ring-yellow-500'}"
										type="tel"
										bind:value={phone}
										placeholder="XXXXXXX"
										pattern="[0-9]*"
										inputmode="numeric"
										oninput={(e) => {
											const target = e.target as HTMLInputElement | null;
											if (target) {
												let value = target.value.replace(/[^0-9]/g, '');

												// Enforce first digit must be 3 or 4
												if (value.length > 0 && value[0] !== '3' && value[0] !== '4') {
													value = '';
												}

												// Limit to 7 digits
												value = value.substring(0, 7);
												target.value = value;
												phone = value;

												// Clear message and error state when user starts typing
												message = '';
												phoneError = false;
											}
										}}
										required
									/>
									<div class="absolute inset-y-0 right-0 flex items-center pr-3">
										<PhoneFamilyStyle class="h-6 text-gray-500" />
									</div>
								</div>
							</div>

							<button
								class="flex w-full items-center justify-center space-x-2 rounded-md bg-yellow-500 px-4 py-3 font-medium text-white transition-colors duration-200 hover:bg-yellow-600 disabled:cursor-not-allowed disabled:bg-gray-400"
								type="submit"
								disabled={loading}
							>
								{#if loading}
									<Loading class="h-5 w-5 animate-spin text-white" />
									<span>Envoi en cours...</span>
								{:else}
									<span>Envoyer le code</span>
								{/if}
							</button>
						</form>
					</div>
				{:else}
					<!-- Step 2: OTP Verification -->
					<div class="p-6">
						<div class="mb-6 text-center">
							<div
								class="mx-auto mb-3 flex h-16 w-16 items-center justify-center rounded-full bg-green-100"
							>
								<CheckStatus class="h-8 w-8 text-green-600" />
							</div>
							<h2 class="text-xl font-semibold text-gray-900">Code de vérification</h2>
							<p class="mt-1 text-sm text-gray-600">
								Code envoyé au <span class="font-medium text-gray-900">+256{phone}</span>
							</p>
						</div>

						<form
							onsubmit={(e) => {
								e.preventDefault();
								verifyOTP();
							}}
							class="space-y-4"
						>
							<!-- Message Display -->
							{#if message}
								<div
									class="rounded-md p-3 text-center text-sm {isErrorMessage(message)
										? 'border border-red-200 bg-red-50 text-red-800'
										: 'border border-green-200 bg-green-50 text-green-800'}"
								>
									{message}
								</div>
							{/if}

							<div>
								<label for="otp" class="mb-2 block text-sm font-medium text-gray-700"
									>Code de vérification</label
								>
								<input
									id="otp"
									class="w-full rounded-md border px-4 py-3 text-center font-mono text-sm tracking-widest transition-colors focus:outline-none {otpError
										? 'border-red-300 focus:border-red-500 focus:ring-red-500'
										: 'border-gray-300 focus:border-green-500 focus:ring-green-500'}"
									type="text"
									bind:value={otp}
									placeholder="000000"
									maxlength="6"
									pattern="[0-9]*"
									inputmode="numeric"
									oninput={() => {
										// Clear message and error state when user starts typing
										message = '';
										otpError = false;
									}}
									required
								/>
							</div>

							<button
								class="flex w-full items-center justify-center space-x-2 rounded-md bg-green-500 px-4 py-3 font-medium text-white transition-colors duration-200 hover:bg-green-600 disabled:cursor-not-allowed disabled:bg-gray-400"
								type="submit"
								disabled={loading}
							>
								{#if loading}
									<Loading class="h-5 w-5 animate-spin text-white" />
									<span>Vérification...</span>
								{:else}
									<span>Vérifier le code</span>
								{/if}
							</button>

							<div class="flex items-center justify-between pt-2">
								<button
									type="button"
									class="flex items-center text-sm text-gray-600 transition-colors hover:text-yellow-600"
									onclick={() => {
										progressStep = 1;
										clearCooldown();
									}}
								>
									<svg class="mr-1 h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M15 19l-7-7 7-7"
										></path>
									</svg>
									Numéro incorrect ?
								</button>
								<button
									type="button"
									class="text-sm {cooldownState.active
										? 'cursor-not-allowed text-gray-400'
										: 'text-yellow-600 hover:text-yellow-800'} transition-colors"
									onclick={() => requestOTP()}
									disabled={loading || cooldownState.active}
								>
									{#if cooldownState.active}
										Renvoyer dans {cooldownState.remainingSeconds}s
									{:else}
										Renvoyer le code
									{/if}
								</button>
							</div>
						</form>
					</div>
				{/if}
			</div>
			<!-- Security Info -->
			<div class="mt-6 rounded-md border border-blue-200 bg-blue-50 p-4">
				<div class="flex items-start">
					<PadLockLocked class="mr-3 h-6 w-6 text-blue-600" />
					<div>
						<p class="text-sm font-medium text-blue-900">Connexion sécurisée</p>
						<p class="mt-1 text-xs text-blue-700">
							Vos informations sont protégées par un cryptage SSL
						</p>
					</div>
				</div>
			</div>
		</div>
	{/if}

	{#if progressStep === 3}
		<!-- Header Section -->
		<div class="border-b bg-white shadow-sm">
			<div class="mx-auto max-w-md px-4 py-6">
				<div class="text-center">
					<h1 class="text-2xl font-bold text-gray-900">Finaliser le Profil</h1>
					<p class="mt-1 text-sm text-gray-600">Complétez vos informations personnelles</p>
				</div>
			</div>
		</div>

		<!-- Progress Steps -->
		<div class="mx-auto max-w-md px-4 py-4">
			<div class="mb-6 flex items-center justify-center">
				<div class="flex items-center">
					<div class="flex h-8 w-8 items-center justify-center rounded-full bg-green-500">
						<svg class="h-5 w-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M5 13l4 4L19 7"
							></path>
						</svg>
					</div>
					<div class="ml-2 text-sm font-medium text-green-600">Téléphone vérifié</div>
				</div>
				<div class="mx-3 h-0.5 flex-1 bg-yellow-500"></div>
				<div class="flex items-center">
					<div class="flex h-8 w-8 items-center justify-center rounded-full bg-yellow-500">
						<span class="text-sm font-bold text-white">2</span>
					</div>
					<div class="ml-2 text-sm font-medium text-yellow-600">Informations</div>
				</div>
			</div>
		</div>

		<!-- Warning Box -->
		<div class="mx-auto max-w-md px-4">
			<div
				class="mb-4 flex gap-2 rounded-md border border-yellow-300 bg-yellow-50 p-3 shadow"
			>
				<WarningIcon class="h-8 w-8 text-yellow-600" />
				<div>
					<p class="mt-1 text-xs text-yellow-700">
						Si vous quittez ou actualisez la page avant d'avoir terminé, vous devrez recommencer le
						processus d'authentification depuis le début.
					</p>
				</div>
			</div>
		</div>

		<!-- Main Content -->
		<div class="mx-auto max-w-md px-4 pb-8">
			<div class="rounded-lg border border-gray-200 bg-white shadow-md">
				<div class="p-6">
					<div class="mb-6 text-center">
						<div
							class="mx-auto mb-3 flex h-16 w-16 items-center justify-center rounded-full bg-blue-100"
						>
							<Account class="h-8 w-8 text-blue-500" />
						</div>
						<h2 class="text-xl font-semibold text-gray-900">Vos informations</h2>
						<p class="mt-1 text-sm text-gray-600">Dites-nous comment vous appeler</p>
					</div>

					<form
						onsubmit={(e) => {
							e.preventDefault();
							submitInfo();
						}}
						class="space-y-4"
					>
						<!-- Message Display -->
						{#if message}
							<div
								class="rounded-md p-3 text-center text-sm {isErrorMessage(message)
									? 'border border-red-200 bg-red-50 text-red-800'
									: 'border border-green-200 bg-green-50 text-green-800'}"
							>
								{message}
							</div>
						{/if}

						<div>
							<label for="name" class="mb-2 block text-sm font-medium text-gray-700"
								>Nom complet</label
							>
							<div class="relative">
								<input
									id="name"
									class="w-full rounded-md border px-4 py-3 text-sm transition-colors focus:outline-none {nameError
										? 'border-red-300 focus:border-red-500 focus:ring-red-500'
										: 'border-gray-300 focus:border-blue-500 focus:ring-blue-500'}"
									type="text"
									bind:value={name}
									placeholder="Entrez votre nom complet"
									maxlength="100"
									oninput={(e) => {
										const target = e.target as HTMLInputElement | null;
										if (target) {
											// Real-time sanitization
											const sanitized = sanitizeName(target.value);
											if (sanitized !== target.value) {
												target.value = sanitized;
												name = sanitized;
											}
										}
										// Clear message and error state when user starts typing
										message = '';
										nameError = false;
									}}
									required
								/>
								<div class="absolute inset-y-0 right-0 flex items-center pr-3">
									<Account class="h-5 w-5 text-gray-400" />
								</div>
							</div>
							<!-- Character count indicator -->
							<div class="mt-1 text-right">
								<span class="text-xs text-gray-500">{name.length}/100</span>
							</div>
						</div>

						<button
							class="flex w-full items-center justify-center space-x-2 rounded-md bg-blue-500 px-4 py-3 font-medium text-white transition-colors duration-200 hover:bg-blue-600 disabled:cursor-not-allowed disabled:bg-gray-400"
							type="submit"
							disabled={loading}
						>
							{#if loading}
								<Loading class="h-5 w-5 animate-spin" />
								<span>Enregistrement...</span>
							{:else}
								<span>Finaliser le profil</span>
							{/if}
						</button>
					</form>
				</div>
			</div>

			<!-- Security Info -->
			<div class="mt-6 rounded-md border border-green-200 bg-green-50 p-4">
				<div class="flex items-start">
					<CheckStatus class="mr-2 mt-0.5 h-5 w-5 flex-shrink-0 text-green-600" />
					<div>
						<p class="text-sm font-medium text-green-900">Presque terminé!</p>
						<p class="mt-1 text-xs text-green-700">Votre compte sera activé après validation</p>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>

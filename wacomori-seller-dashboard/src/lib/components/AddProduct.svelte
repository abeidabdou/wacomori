<script lang="ts">
	import { showAddProductModal } from '$lib/components/reusable-variables';
	import { sousCategories } from '$lib/components/categories';
	import CategoryMultiSelect from '$lib/components/CategoryMultiSelect.svelte';
	import LoadingIcon from '$lib/wacomori-icons/loading.svg?component';
	import CubeIcon from '$lib/wacomori-icons/cube.svg?component';
	import WarningIcon from '$lib/wacomori-icons/warning-icon.svg?component';

	// Form reactive state variables
	let name = $state('');
	let description = $state('');
	let price = $state('');
	let selectedSousCategories = $state<string[]>([]);
	let imageFiles = $state<File[]>([]);

	let sizes = $state<string[]>([]);
	let colors = $state<string[]>([]);
	let sizeDraft = $state('');
	let colorDraft = $state('');

	let isSubmitting = $state(false);
	let errorMsg = $state('');
	let attempted = $state(false);

	let previewUrls = $state<string[]>([]);

	// Subscribe to modal visibility store
	let isOpen = $state(false);
	$effect(() => {
		const unsub = showAddProductModal.subscribe((v) => {
			isOpen = v;
			// Reset attempted state when modal opens
			if (v) {
				attempted = false;
				errorMsg = '';
			}
		});
		return () => unsub();
	});

	// Utility to generate a scaled thumbnail data URL
	async function generateThumbnail(file: File, maxWidth = 300, maxHeight = 300): Promise<string> {
		try {
			// Prefer createImageBitmap
			let bitmap: ImageBitmap;
			if ('createImageBitmap' in window) {
				bitmap = await createImageBitmap(file as Blob);
			} else {
				const img = new Image();
				const url = URL.createObjectURL(file);
				await new Promise<void>((res, rej) => {
					img.onload = () => res();
					img.onerror = (e) => rej(e);
					img.src = url;
				});
				bitmap = await createImageBitmap(img as CanvasImageSource);
				URL.revokeObjectURL(url);
			}
			const { width, height } = bitmap;
			const ratio = Math.min(maxWidth / width, maxHeight / height, 1);
			const canvas = document.createElement('canvas');
			canvas.width = Math.round(width * ratio);
			canvas.height = Math.round(height * ratio);
			const ctx = canvas.getContext('2d');
			if (ctx) ctx.drawImage(bitmap as CanvasImageSource, 0, 0, canvas.width, canvas.height);
			bitmap && (bitmap as any).close && (bitmap as any).close();
			return canvas.toDataURL('image/jpeg', 0.7);
		} catch (e) {
			return Promise.reject(e);
		}
	}

	// Compress an image client-side using canvas. Returns a Blob (JPEG) or original file blob on failure.
	async function compressImage(
		file: File,
		maxWidth = 0,
		maxHeight = 0,
		quality = 0
	): Promise<Blob> {
		try {
			// Use createImageBitmap where available
			let bitmap: ImageBitmap | undefined;
			if ('createImageBitmap' in window) {
				bitmap = await createImageBitmap(file as Blob);
			} else {
				const img = new Image();
				const url = URL.createObjectURL(file);
				await new Promise<void>((resolve, reject) => {
					img.onload = () => resolve();
					img.onerror = (e) => reject(e);
					img.src = url;
				});
				bitmap = await createImageBitmap(img as CanvasImageSource);
				URL.revokeObjectURL((img as HTMLImageElement).src);
			}
			const width = bitmap!.width;
			const height = bitmap!.height;
			const ratio = Math.min(maxWidth / width, maxHeight / height, 1);
			const canvas = document.createElement('canvas');
			canvas.width = Math.round(width * ratio);
			canvas.height = Math.round(height * ratio);
			const ctx = canvas.getContext('2d');
			if (ctx) ctx.drawImage(bitmap as CanvasImageSource, 0, 0, canvas.width, canvas.height);
			bitmap && (bitmap as any).close && (bitmap as any).close();
			// Prefer JPEG for smaller size; fallback to original type if toBlob fails
			const blob = await new Promise<Blob | null>((resolve) => {
				canvas.toBlob((b) => resolve(b), 'image/jpeg', quality);
			});
			if (blob) return blob;
			// fallback: return original File as blob
			return file.slice(0, file.size, file.type);
		} catch (err) {
			// on any failure, return the original file as a blob
			return file.slice(0, file.size, file.type);
		}
	}

	// Generate thumbnail previews on image file changes
	$effect(() => {
		let cancelled = false;
		const filesSnapshot = [...imageFiles];
		// Run thumbnail generation during idle time if available, else run after small timeout
		const run = async () => {
			try {
				// limit parallelism to avoid memory spikes
				const limit = 3;
				const results: string[] = [];
				let idx = 0;
				const workers = new Array(Math.min(limit, filesSnapshot.length)).fill(0).map(async () => {
					while (idx < filesSnapshot.length && !cancelled) {
						const i = idx++;
						results[i] = await generateThumbnail(filesSnapshot[i]);
					}
				});
				await Promise.all(workers);
				if (cancelled) return;
				// Only commit if the set hasn't changed
				if (
					filesSnapshot.length === imageFiles.length &&
					filesSnapshot.every((f, i) => f === imageFiles[i])
				) {
					previewUrls = results;
				} else {
					// fallback: regenerate for current list quickly
					previewUrls = await Promise.all(imageFiles.map((f) => generateThumbnail(f)));
				}
			} catch (e) {
				// ignore thumbnail errors
			}
		};

		if ('requestIdleCallback' in window) {
			(requestIdleCallback as any)(() => run());
		} else {
			// small delay so UI can update before heavy work
			setTimeout(() => run(), 50);
		}

		return () => {
			cancelled = true;
		};
	});

	// Validate a string contains only letters and spaces (Unicode-aware) and is at least 2 chars long
	function isAlphaSpace(s: string) {
		const t = s.trim();
		if (t.length < 2) return false;
		// \p{L} = any Unicode letter. Allow spaces between words. Use Unicode flag.
		try {
			return /^\p{L}+(?:[ \p{L}]+)*$/u.test(t);
		} catch (e) {
			// Fallback for older environments: basic Latin + common accented range
			return /^[A-Za-zÀ-ÖØ-öø-ÿ]+(?:[ A-Za-zÀ-ÖØ-öø-ÿ]+)*$/.test(t);
		}
	}

	// Remove any character that is not a letter or space (Unicode-aware). Preserve spacing.
	function sanitizeAlphaSpace(s: string) {
		try {
			// remove non-letters and non-space, keep unicode letters
			return s.replace(/[^\p{L} ]+/gu, '').replace(/\s{2,}/g, ' ');
		} catch (e) {
			return s.replace(/[^A-Za-zÀ-ÖØ-öø-ÿ ]+/g, '').replace(/\s{2,}/g, ' ');
		}
	}

	// Sanitize description: allow letters, numbers, common punctuation and whitespace
	function sanitizeDescription(s: string) {
		try {
			// Keep Unicode letters (\p{L}), numbers (\p{N}), spaces and common punctuation
			// Allowed punctuation: . , ; : ! ? ( ) ' " - — / % & + @ °
			const cleaned = s.replace(/[^\p{L}\p{N}\s\.,;:!\?()'"\-—\/%&+@°]+/gu, '');
			return cleaned.replace(/\s{2,}/g, ' ');
		} catch (e) {
			const cleaned = s.replace(/[^A-Za-z0-9 \.,;:!\?()'"\-\/%&+@°]+/g, '');
			return cleaned.replace(/\s{2,}/g, ' ');
		}
	}

	// Validate description: at least 2 visible characters (allow punctuation)
	function isValidDescription(s: string) {
		return s.trim().length >= 2;
	}

	function isValidPrice(s: string) {
		const num = parseFloat(s);
		return !isNaN(num) && num > 0;
	}

	// Sanitize size: allow letters, numbers and a single decimal point ("."), max length 6
	function sanitizeSize(s: string) {
		// keep letters, numbers and dot
		let cleaned = s.replace(/[^A-Za-z0-9.]+/g, '');
		// remove leading dots
		cleaned = cleaned.replace(/^\.+/, '');
		// If multiple dots, keep only the first and concat the rest (e.g. "38.5.0" -> "38.50")
		const parts = cleaned.split('.');
		if (parts.length > 1) {
			const first = parts.shift() || '';
			cleaned = first + '.' + parts.join('');
		}
		return cleaned.slice(0, 6);
	}

	let canSubmit = $derived(
		isAlphaSpace(name) &&
			isValidDescription(description) &&
			isValidPrice(price) &&
			imageFiles.length > 0 &&
			selectedSousCategories.length > 0
	);

	function onFileChange(e: Event) {
		const input = e.target as HTMLInputElement;
		const files = Array.from(input.files ?? []);
		if (!files.length) return;
		const next = [...imageFiles, ...files].slice(0, 5);
		imageFiles = dedupeFiles(next);
		// Clear the input so selecting the same files again will trigger onchange
		input.value = '';
	}

	function onDrop(e: DragEvent) {
		e.preventDefault();
		const files = Array.from(e.dataTransfer?.files ?? []);
		if (!files.length) return;
		const images = files.filter((f) => f.type.startsWith('image/'));
		if (images.length === 0) {
			errorMsg = 'Le fichier doit être une image';
			return;
		}
		const next = [...imageFiles, ...images].slice(0, 5);
		imageFiles = dedupeFiles(next);
	}

	// Utility: remove duplicate files and limit to 5
	function dedupeFiles(list: File[]): File[] {
		const seen = new Set<string>();
		const out: File[] = [];
		for (const f of list) {
			const key = `${f.name}-${f.size}-${f.lastModified}`;
			if (seen.has(key)) continue;
			seen.add(key);
			out.push(f);
		}
		return out.slice(0, 5);
	}

	function removeImageAt(i: number) {
		imageFiles = imageFiles.filter((_, idx) => idx !== i);
	}

	function addColorsFromDraft() {
		const raw = colorDraft.trim();
		if (!raw) return;
		const parts = raw
			.split(/[,\/;|]/g)
			.map((s) => sanitizeAlphaSpace(s.trim()))
			.filter(Boolean);
		if (parts.length === 0) {
			colorDraft = '';
			return;
		}
		colors = Array.from(new Set([...colors, ...parts]));
		colorDraft = '';
	}

	function addSizesFromDraft() {
		const raw = sizeDraft.trim();
		if (!raw) return;
		const parts = raw
			.split(/[ ,\/;|]/g)
			.map((s) => sanitizeSize(s.trim()))
			.filter(Boolean);
		if (parts.length === 0) {
			sizeDraft = '';
			return;
		}
		sizes = Array.from(new Set([...sizes, ...parts]));
		sizeDraft = '';
	}

	function removeSizeAt(i: number) {
		sizes = sizes.filter((_, idx) => idx !== i);
	}
	function removeColorAt(i: number) {
		colors = colors.filter((_, idx) => idx !== i);
	}

	// Handle form submission: upload images then create product
	async function submit() {
		errorMsg = '';
		attempted = true;

		// Add any remaining draft values to the arrays before validation
		if (sizeDraft.trim()) {
			addSizesFromDraft();
		}
		if (colorDraft.trim()) {
			addColorsFromDraft();
		}

		if (!canSubmit || imageFiles.length === 0) return;
		isSubmitting = true;
		try {
			// 1) Upload images to products bucket via generic image API in parallel (limited concurrency)
			function mapWithLimit<T, R>(items: T[], limit: number, fn: (t: T) => Promise<R>) {
				const results: R[] = [] as any;
				let i = 0;
				const workers = new Array(Math.min(limit, items.length)).fill(0).map(async () => {
					while (i < items.length) {
						const idx = i++;
						results[idx] = await fn(items[idx]);
					}
				});
				return Promise.all(workers).then(() => results);
			}

			async function uploadImage(file: File) {
				const compressedBlob = await compressImage(file, 1600, 1600, 0.85);
				const mime = (compressedBlob as Blob)?.type || file.type || 'image/jpeg';
				const uploadFile = new File([compressedBlob], file.name, { type: mime });
				const fdImage = new FormData();
				fdImage.append('image', uploadFile);
				const uploadRes = await fetch('/api/products/image', {
					method: 'POST',
					body: fdImage,
					credentials: 'include'
				});
				if (!uploadRes.ok) {
					const txt = await uploadRes.text().catch(() => '');
					throw new Error(txt.replace(/["{}:]/g, '') || "Échec de l'import de l'image");
				}
				const uploadJson = (await uploadRes.json().catch(() => ({}))) as { fileId?: string };
				const fileId = uploadJson?.fileId;
				if (!fileId) throw new Error("Réponse d'upload d'image invalide");
				return fileId;
			}

			const concurrency = 3; // tuned for typical mobile/desktop bandwidth
			const uploadedIds = await mapWithLimit(imageFiles, concurrency, uploadImage);

			// 2) Create product document using returned image_file_id
			const fd = new FormData();
			fd.append('name', name.trim());
			fd.append('description', description.trim());
			fd.append('price', String(price));
			// Send all selected subcategories as pipe-separated string to avoid issues with commas in category names
			fd.append('subcategory', selectedSousCategories.join('|'));
			// primary + others
			fd.append('image_file_id', uploadedIds[0]);
			if (uploadedIds.length > 1) {
				fd.append('image_file_ids', uploadedIds.slice(1).join(','));
			}
			fd.append('sizes', sizes.join('|'));
			fd.append('colors', colors.join('|'));

			const res = await fetch('/api/products', {
				method: 'POST',
				body: fd,
				credentials: 'include'
			});
			if (!res.ok) {
				// Try to cleanup uploaded images to avoid orphaned files
				try {
					await Promise.all(
						uploadedIds.map((id) =>
							fetch(`/api/products/image/${id}`, { method: 'DELETE', credentials: 'include' })
						)
					);
				} catch {}
				const txt = await res.text().catch(() => '');
				throw new Error(txt.replace(/["{}:]/g, '') || 'Échec de la création du produit');
			}

			// Reset form and close modal
			resetForm();
			showAddProductModal.set(false);
		} catch (err: any) {
			errorMsg = err?.message || 'Une erreur est survenue';
		} finally {
			isSubmitting = false;
		}
	}

	// Close modal (disabled during submit)
	function close() {
		if (isSubmitting) return;
		// Reset all form state when closing
		showAddProductModal.set(false);
	}

	// Reset form state
	function resetForm() {
		name = '';
		description = '';
		price = '';
		selectedSousCategories = [];
		imageFiles = [];
		sizes = [];
		colors = [];
		sizeDraft = '';
		colorDraft = '';
		errorMsg = '';
		attempted = false;
	}
</script>

{#if isOpen}
	<div
		class="z-5 fixed inset-0 flex items-center justify-center bg-black/50 p-4 backdrop-blur-[1px]"
		role="button"
		tabindex="0"
		onclick={(e) => {
			if (e.currentTarget === e.target) close();
		}}
		onkeydown={(e) => {
			if (e.key === 'Escape') close();
		}}
	>
		<div
			class="flex max-h-[90vh] w-full max-w-3xl flex-col overflow-hidden rounded-xl bg-white shadow-2xl ring-1 ring-gray-100"
			role="dialog"
			aria-modal="true"
		>
			<!-- Header -->
			<div
				class="flex items-center justify-between bg-gradient-to-r from-yellow-50 to-white px-5 py-4"
			>
				<div class="flex items-center gap-3">
					<div
						class="flex h-10 w-10 items-center justify-center rounded-full bg-yellow-100 ring-1 ring-yellow-200"
					>
						<CubeIcon class="h-5 w-5 text-yellow-700" />
					</div>
					<div>
						<h2 class="text-base font-semibold text-gray-900">Ajouter un produit</h2>
						<p class="text-xs text-gray-500">Ajoutez un nouveau produit à votre catalogue</p>
					</div>
				</div>
				<button
					class="rounded p-2 text-gray-500 hover:bg-gray-100"
					onclick={close}
					aria-label="Fermer le modal">x</button
				>
			</div>

			<div class="flex-1 space-y-4 overflow-y-auto overscroll-contain px-5 py-5">
				{#if isSubmitting}
					<div class="flex flex-col items-center justify-center py-12 text-center">
						<LoadingIcon class="mb-4 h-10 w-10 animate-spin text-yellow-500" />
						<h3 class="mb-2 text-lg font-medium text-gray-900">Création en cours...</h3>
						<p class="text-sm text-gray-600">
							Nous ajoutons votre produit à la base de données. Veuillez patienter quelques
							instants.
						</p>
						<div
							class="mt-4 flex flex-wrap justify-center rounded-lg bg-blue-50 p-3 text-xs text-blue-800"
						>
							<WarningIcon class="h-4 w-4" />
							<p>Ne fermez pas cette fenêtre pendant le processus d'ajout.</p>
						</div>
					</div>
				{:else}
					{#if errorMsg}
						<div
							class="flex items-start gap-2 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
						>
							<WarningIcon class="mt-0.5 h-4 w-4" />
							<span>{errorMsg}</span>
						</div>
					{/if}

					<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
						<!-- Left: details -->
						<div class="space-y-4">
							<div>
								<label for="pname" class="mb-1 block text-sm font-medium text-gray-700"
									>Nom du produit *</label
								>
								<label class="mb-1 block text-xs text-gray-500" for="pname"
									>Privilégier la simplicité et la clarté</label
								>
								<div class="relative">
									<span class="pointer-events-none absolute left-3 top-2.5 text-gray-400"
										><CubeIcon class="h-4 w-4" /></span
									>
									<input
										id="pname"
										type="text"
										bind:value={name}
										oninput={(e) => {
											const v = (e.target as HTMLInputElement).value;
											const cleaned = sanitizeAlphaSpace(v).slice(0, 125);
											if (cleaned !== v) {
												// update value to cleaned version
												name = cleaned;
											}
										}}
										maxlength={125}
										disabled={isSubmitting}
										class={`w-full rounded-lg border px-9 py-2 text-sm placeholder-gray-400 focus:border-yellow-400 focus:outline-none focus:ring-1 focus:ring-yellow-400 disabled:bg-gray-50 disabled:text-gray-500 ${attempted && name.trim().length < 2 ? 'border-red-300 focus:border-red-400 focus:ring-red-400' : 'border-gray-200'}`}
										placeholder="Ex: Chemise en coton"
									/>
									<div class="mt-1 flex items-center justify-between">
										<span class="text-xs text-gray-500">Maximum 125 caractères</span>
										<span
											class={`text-xs ${name.length > 120 ? 'text-yellow-700' : 'text-gray-400'}`}
											>{name.length}/125</span
										>
									</div>
								</div>
								{#if attempted && name.trim().length < 2}
									<p class="mt-1 text-xs text-red-600">
										Le nom doit contenir au moins 2 caractères et uniquement des lettres et des
										espaces.
									</p>
								{/if}
							</div>

							<!-- Price -->
							<div>
								<label for="pprice" class="mb-1 block text-sm font-medium text-gray-700"
									>Prix *</label
								>
								<label class="mb-1 block text-xs text-gray-500" for="pprice"
									>Prix en KMF (francs comoriens)</label
								>
								<div class="relative">
									<span class="pointer-events-none absolute left-3 top-2.5 text-xs text-gray-500"
										>KMF</span
									>
									<input
										id="pprice"
										type="number"
										step="1"
										min="1"
										bind:value={price}
										oninput={(e) => {
											const v = (e.target as HTMLInputElement).value;
											// Only allow positive numbers
											if (v && parseFloat(v) < 0) {
												price = '';
											}
										}}
										disabled={isSubmitting}
										class={`w-full rounded-lg border px-12 py-2 text-sm placeholder-gray-400 focus:border-yellow-400 focus:outline-none focus:ring-1 focus:ring-yellow-400 disabled:bg-gray-50 disabled:text-gray-500 ${attempted && !isValidPrice(price) ? 'border-red-300 focus:border-red-400 focus:ring-red-400' : 'border-gray-200'}`}
										placeholder="1000"
									/>
								</div>
								{#if attempted && !isValidPrice(price)}
									<p class="mt-1 text-xs text-red-600">
										Le prix doit être un nombre supérieur à zéro
									</p>
								{/if}
							</div>

							<!-- Sizes -->
							<div>
								<label for="psizes" class="mb-1 block text-sm font-medium text-gray-700"
									>Taille(s) (optionnel)</label
								>
								<div class="rounded-lg border border-gray-200 p-2">
									<div class="flex flex-wrap gap-2">
										{#each sizes as s, i}
											<span
												class="inline-flex items-center gap-1 rounded border border-yellow-200 bg-yellow-50 px-2 py-1 text-xs text-yellow-800"
											>
												{s}
												<button
													class="ml-1 rounded px-1 text-yellow-700 hover:bg-yellow-100"
													aria-label={`Supprimer ${s}`}
													onclick={() => removeSizeAt(i)}>&times;</button
												>
											</span>
										{/each}
										<input
											id="psizes"
											type="text"
											placeholder="Ex: S / 36.5 / 8"
											disabled={isSubmitting}
											class="min-w-[140px] flex-1 border-0 px-2 py-1 text-sm placeholder-gray-400 focus:outline-none focus:ring-0 disabled:bg-gray-50 disabled:text-gray-500"
											bind:value={sizeDraft}
											oninput={(e) => {
												const v = (e.target as HTMLInputElement).value;
												// only keep allowed chars and limit each token to 5 when user types commas/spaces
												// For simplicity, sanitize the whole draft by removing non-alphanum and limiting length
												const tokens = v.split(/[ ,\/;|]/g).map((t) => sanitizeSize(t));
												// reconstruct with single spaces between tokens
												const cleaned = tokens.filter(Boolean).join(' ');
												if (cleaned !== v) sizeDraft = cleaned;
											}}
											onkeydown={(e) => {
												if (
													e.key === 'Enter' ||
													e.key === ',' ||
													e.key === ';' ||
													e.key === '/' ||
													e.key === ' '
												) {
													e.preventDefault();
													addSizesFromDraft();
												}
											}}
										/>
									</div>
									<p class="mt-1 text-xs text-gray-500">
										Séparez par virgule, point-virgule ou / .
									</p>
								</div>
							</div>

							<!-- Colors, before description -->
							<div>
								<label for="pcolors" class="mb-1 block text-sm font-medium text-gray-700"
									>Couleur(s) (optionnel)</label
								>
								<div class="rounded-lg border border-gray-200 p-2">
									<div class="flex flex-wrap gap-2">
										{#each colors as c, i}
											<span
												class="inline-flex items-center gap-1 rounded border border-blue-200 bg-blue-50 px-2 py-1 text-xs text-blue-800"
											>
												{c}
												<button
													class="ml-1 rounded px-1 text-blue-700 hover:bg-blue-100"
													aria-label={`Supprimer ${c}`}
													onclick={() => removeColorAt(i)}>&times;</button
												>
											</span>
										{/each}
										<input
											id="pcolors"
											type="text"
											placeholder="Ex: Gris, Multicolore"
											disabled={isSubmitting}
											class="min-w-[140px] flex-1 border-0 px-2 py-1 text-sm placeholder-gray-400 focus:outline-none focus:ring-0 disabled:bg-gray-50 disabled:text-gray-500"
											bind:value={colorDraft}
											oninput={(e) => {
												const v = (e.target as HTMLInputElement).value;
												const cleaned = sanitizeAlphaSpace(v);
												if (cleaned !== v) colorDraft = cleaned;
											}}
											onkeydown={(e) => {
												if (
													e.key === 'Enter' ||
													e.key === ',' ||
													e.key === ';' ||
													e.key === '/' 
												) {
													e.preventDefault();
													addColorsFromDraft();
												}
											}}
										/>
									</div>
									<p class="mt-1 text-xs text-gray-500">
										Séparez par virgule, point-virgule ou / .
									</p>
								</div>
							</div>

							<!-- Sous-catégories -->
							<div>
								<label for="product-categories" class="mb-1 block text-sm font-medium text-gray-700"
									>Sous-catégorie(s) *</label
								>
								<CategoryMultiSelect
									bind:value={selectedSousCategories}
									groupedOptions={$sousCategories}
									placeholder="Recherchez et sélectionnez des sous-catégories"
									id="product-categories"
								/>
								<p class="mt-1 text-xs text-gray-500">
									Choisissez une ou plusieurs sous-catégories, regroupées par catégorie.
								</p>
							</div>

							<!-- Description -->
							<div>
								<label for="pdesc" class="mb-1 block text-sm font-medium text-gray-700"
									>Description *</label
								>
								<textarea
									id="pdesc"
									rows="6"
									bind:value={description}
									oninput={(e) => {
										const v = (e.target as HTMLTextAreaElement).value;
										const cleaned = sanitizeDescription(v);
										if (cleaned !== v) description = cleaned;
									}}
									disabled={isSubmitting}
									class={`w-full rounded-lg border px-3 py-2 text-sm placeholder-gray-400 focus:border-yellow-400 focus:outline-none focus:ring-1 focus:ring-yellow-400 disabled:bg-gray-50 disabled:text-gray-500 ${attempted && description.trim().length < 2 ? 'border-red-300 focus:border-red-400 focus:ring-red-400' : 'border-gray-200'}`}
									placeholder="Décrivez votre produit en quelques mots..."
								></textarea>
								{#if attempted && description.trim().length < 2}
									<p class="mt-1 text-xs text-red-600">
										La description doit contenir au moins 2 caractères.
									</p>
								{/if}
							</div>
						</div>

						<!-- Right: image uploader -->
						<div class="space-y-2">
							<label for="pimage" class="mb-1 block text-sm font-medium text-gray-700"
								>Image du produit *</label
							>
							<div
								class={`group relative flex w-full cursor-pointer flex-wrap items-center justify-center rounded-lg border-2 border-dashed bg-gray-50 transition-colors hover:bg-gray-100 ${attempted && imageFiles.length === 0 ? 'border-red-300' : 'border-gray-200'} ${isSubmitting ? 'pointer-events-none opacity-60' : ''}`}
								role="button"
								tabindex="0"
								ondragover={(e) => e.preventDefault()}
								ondrop={onDrop}
								onclick={() =>
									!isSubmitting && (document.getElementById('pimage') as HTMLInputElement)?.click()}
								onkeydown={(e) => {
									if (!isSubmitting && (e.key === 'Enter' || e.key === ' '))
										(document.getElementById('pimage') as HTMLInputElement)?.click();
								}}
							>
								{#if previewUrls.length > 0}
									<div class="grid w-full grid-cols-2 gap-2 p-2 sm:grid-cols-3">
										{#each previewUrls as url, i}
											<div class="relative aspect-[4/3] overflow-hidden rounded-md">
												<img src={url} alt={`Aperçu ${i + 1}`} class="h-full w-full object-cover" />
												<button
													class="absolute right-1 top-1 rounded bg-black/60 px-2 py-1 text-xs text-white hover:bg-black/70"
													onclick={(e) => {
														e.stopPropagation();
														removeImageAt(i);
													}}
													aria-label={`Supprimer l'image ${i + 1}`}>&times;</button
												>
												{#if i === 0}
													<span
														class="absolute left-1 top-1 rounded bg-yellow-500 px-1.5 py-0.5 text-[10px] font-semibold text-white"
														>Principale</span
													>
												{/if}
											</div>
										{/each}
									</div>
									<p
										class={`mt-2 text-center text-xs text-gray-500 ${previewUrls.length < 5 ? 'visible' : 'hidden'}`}
									>
										Cliquez ici pour ajouter d'autres images ou déposez de nouveaux fichiers
									</p>
								{:else}
									<div class="flex flex-col items-center p-6 text-center text-gray-500">
										<CubeIcon class="mb-2 h-8 w-8 text-gray-400 group-hover:text-gray-500" />
										<p class="text-sm">
											<span class="font-medium text-yellow-700">Cliquez pour importer</span> ou déposez
											jusqu'à 5 images maximum
										</p>
										<p class="text-xs">Utilisez des images avec une bonne résolution</p>
									</div>
								{/if}
							</div>
							<input
								id="pimage"
								type="file"
								accept="image/*"
								multiple
								onchange={onFileChange}
								class="hidden"
							/>
							{#if attempted && imageFiles.length === 0}
								<p class="mt-1 text-xs text-red-600">Une image est requise.</p>
							{/if}
							{#if imageFiles.length > 0}
								<p class="mt-1 text-xs text-gray-500">
									{imageFiles.length}/5 images sélectionnées. La première est utilisée comme image
									principale.
								</p>
							{/if}
						</div>
					</div>
				{/if}
			</div>

			<div class="flex flex-none items-center justify-end gap-2 bg-gray-50 px-5 py-4">
				<button
					class="rounded-lg px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 disabled:opacity-0"
					onclick={close}
					disabled={isSubmitting}>Annuler</button
				>
				<button
					class="inline-flex items-center rounded-lg bg-yellow-500 px-4 py-2 text-sm font-medium text-white hover:bg-yellow-600 disabled:opacity-60 disabled:hover:bg-yellow-500"
					onclick={submit}
					disabled={!canSubmit || isSubmitting}
				>
					{#if isSubmitting}
						<LoadingIcon class="mr-2 h-4 w-4 animate-spin" />
					{/if}
					Enregistrer
				</button>
			</div>
		</div>
	</div>
{/if}

<script lang="ts">
	import { sousCategories } from '$lib/components/categories';
	import { editingProduct } from '$lib/components/reusable-variables';
	import CategoryMultiSelect from '$lib/components/CategoryMultiSelect.svelte';
	import LoadingIcon from '$lib/wacomori-icons/loading.svg?component';
	import CubeIcon from '$lib/wacomori-icons/cube.svg?component';
	import WarningIcon from '$lib/wacomori-icons/warning-icon.svg?component';

	interface Product {
		uuid: string;
		name: string;
		description: string;
		price: number;
	    subcategory: string[];
		sizes?: string[];
		colors?: string[];
		image_file_id: string;
		image_file_ids?: string[];
		seller_uuid: string;
		image_url?: string;
		image_urls?: string[];
	}

	// Store reactive variables
	let currentProduct = $state<Product | null>(null);
	let isOpen = $state(false);
    
	// Subcategories (grouped options) from the store
	let subcategoriesOptions = $state<Record<string, string[]>>({});

	// Subscribe to the editing product store
	$effect(() => {
		const unsub = editingProduct.subscribe((product) => {
			currentProduct = product;
			isOpen = product !== null;
			// Reset form when modal opens
			if (product) {
				resetForm();
			}
		});
		return () => unsub();
	});

	// Subscribe to sousCategories store and keep a local grouped options object
	$effect(() => {
		const unsub = sousCategories.subscribe((v) => {
			subcategoriesOptions = v ?? {};
		});
		return () => unsub();
	});

	// Form reactive state variables
	let name = $state('');
	let description = $state('');
	let price = $state('');
	let selectedSubcategories = $state<string[]>([]);
	let imageFiles = $state<File[]>([]);

	let sizes = $state<string[]>([]);
	let colors = $state<string[]>([]);
	let sizeDraft = $state('');
	let colorDraft = $state('');

	let isSubmitting = $state(false);
	let errorMsg = $state('');
	let attempted = $state(false);

	let previewUrls = $state<string[]>([]);
	let existingImageUrls = $state<string[]>([]);
	// Track existing image file ids (from server) so we can send them back/modify
	let existingImageIds = $state<string[]>([]);

	// Reset form state
	function resetForm() {
		if (currentProduct) {
			name = currentProduct.name || '';
			description = currentProduct.description || '';
			price = currentProduct.price ? String(currentProduct.price) : '';
			selectedSubcategories = [...(currentProduct.subcategory || [])];
			sizes = [...(currentProduct.sizes || [])];
			colors = [...(currentProduct.colors || [])];
			sizeDraft = '';
			colorDraft = '';
			imageFiles = [];
			previewUrls = [];
			errorMsg = '';
			attempted = false;

			// Set existing images and ids (backend provides image_url/image_urls and image_file_id/image_file_ids)
			existingImageUrls = [];
			existingImageIds = [];
			if (currentProduct.image_file_id) {
				existingImageIds.push(currentProduct.image_file_id);
				if (currentProduct.image_url) existingImageUrls.push(currentProduct.image_url);
			}
			if (currentProduct.image_file_ids) {
				existingImageIds.push(...currentProduct.image_file_ids);
				if (currentProduct.image_urls) existingImageUrls.push(...currentProduct.image_urls);
			}
		}
	}

	// Utility to generate a scaled thumbnail data URL
	async function generateThumbnail(file: File, maxWidth = 300, maxHeight = 300): Promise<string> {
		try {
			let bitmap: ImageBitmap;
			if ('createImageBitmap' in window) {
				bitmap = await createImageBitmap(file as Blob);
			} else {
				// Fallback for older browsers
				const img = new Image();
				const canvas = document.createElement('canvas');
				const ctx = canvas.getContext('2d')!;
				await new Promise((resolve, reject) => {
					img.onload = resolve;
					img.onerror = reject;
					img.src = URL.createObjectURL(file);
				});
				bitmap = img as any;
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

	// Compress an image client-side using canvas
	async function compressImage(
		file: File,
		maxWidth = 1600,
		maxHeight = 1600,
		quality = 0.85
	): Promise<Blob> {
		try {
			let bitmap: ImageBitmap | undefined;
			if ('createImageBitmap' in window) {
				bitmap = await createImageBitmap(file as Blob);
			} else {
				// Fallback for older browsers
				const img = new Image();
				await new Promise((resolve, reject) => {
					img.onload = resolve;
					img.onerror = reject;
					img.src = URL.createObjectURL(file);
				});
				bitmap = img as any;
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

			const blob = await new Promise<Blob | null>((resolve) => {
				canvas.toBlob((b) => resolve(b), 'image/jpeg', quality);
			});

			if (blob) return blob;
			return file.slice(0, file.size, file.type);
		} catch (err) {
			return file.slice(0, file.size, file.type);
		}
	}

	// Generate thumbnail previews on image file changes
	$effect(() => {
		let cancelled = false;
		const filesSnapshot = [...imageFiles];

		const run = async () => {
			try {
				const thumbnails: string[] = [];
				for (const file of filesSnapshot) {
					if (cancelled) break;
					try {
						const thumb = await generateThumbnail(file);
						thumbnails.push(thumb);
					} catch {
						thumbnails.push(''); // placeholder for failed thumbnails
					}
				}
				if (!cancelled) {
					previewUrls = thumbnails;
				}
			} catch (e) {
				console.warn('Thumbnail generation failed:', e);
			}
		};

		if ('requestIdleCallback' in window) {
			(requestIdleCallback as any)(() => run());
		} else {
			setTimeout(() => run(), 50);
		}

		return () => {
			cancelled = true;
		};
	});

	// Validation functions
	function isAlphaSpace(s: string) {
		const t = s.trim();
		if (t.length < 2) return false;
		try {
			return /^\p{L}+(?:[ \p{L}]+)*$/u.test(t);
		} catch (e) {
			return /^[A-Za-zÀ-ÖØ-öø-ÿ]+(?:[ A-Za-zÀ-ÖØ-öø-ÿ]+)*$/.test(t);
		}
	}

	function sanitizeAlphaSpace(s: string) {
		try {
			return s.replace(/[^\p{L} ]+/gu, '').replace(/\s{2,}/g, ' ');
		} catch (e) {
			return s.replace(/[^A-Za-zÀ-ÖØ-öø-ÿ ]+/g, '').replace(/\s{2,}/g, ' ');
		}
	}

	function sanitizeDescription(s: string) {
		try {
			const cleaned = s.replace(/[^\p{L}\p{N}\s\.,;:!\?()'"\-—\/%&+@°]+/gu, '');
			return cleaned.replace(/\s{2,}/g, ' ');
		} catch (e) {
			const cleaned = s.replace(/[^A-Za-z0-9 \.,;:!\?()'"\-\/%&+@°]+/g, '');
			return cleaned.replace(/\s{2,}/g, ' ');
		}
	}

	function isValidDescription(s: string) {
		return s.trim().length >= 2;
	}

	function isValidPrice(s: string) {
		const num = parseFloat(s);
		return !isNaN(num) && num > 0;
	}

	function sanitizeSize(s: string) {
		let cleaned = s.replace(/[^A-Za-z0-9.]+/g, '');
		cleaned = cleaned.replace(/^\.+/, '');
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
			selectedSubcategories.length > 0 &&
			(existingImageUrls.length > 0 || imageFiles.length > 0)
	);

	function onFileChange(e: Event) {
		const input = e.target as HTMLInputElement;
		const files = Array.from(input.files ?? []);
		if (!files.length) return;

		const totalImages = existingImageUrls.length + imageFiles.length + files.length;
		if (totalImages > 5) {
			errorMsg = 'Un maximum de 5 images est autorisé';
			return;
		}

		const next = [...imageFiles, ...files].slice(0, 5 - existingImageUrls.length);
		imageFiles = dedupeFiles(next);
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

		const totalImages = existingImageUrls.length + imageFiles.length + images.length;
		if (totalImages > 5) {
			errorMsg = 'Un maximum de 5 images est autorisé';
			return;
		}

		const next = [...imageFiles, ...images].slice(0, 5 - existingImageUrls.length);
		imageFiles = dedupeFiles(next);
	}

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

	function removeExistingImageAt(i: number) {
		// remove url and corresponding id at same index
		existingImageUrls = existingImageUrls.filter((_, idx) => idx !== i);
		// if there is an id at that position, remove it as well
		if (existingImageIds.length > i) {
			existingImageIds = existingImageIds.filter((_, idx) => idx !== i);
		}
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

	// Handle form submission
	async function submit(e?: Event) {
			// prevent native form navigation
			if (e && typeof (e as Event).preventDefault === 'function') (e as Event).preventDefault();
		if (!currentProduct) return;

		errorMsg = '';
		attempted = true;

		// Add any remaining draft values
		if (sizeDraft.trim()) {
			addSizesFromDraft();
		}
		if (colorDraft.trim()) {
			addColorsFromDraft();
		}

		if (!canSubmit) return;

		isSubmitting = true;
		try {
			// Upload new images if any
			let uploadedImageIds: string[] = [];
			if (imageFiles.length > 0) {
				for (const file of imageFiles) {
					const compressed = await compressImage(file);
					const formData = new FormData();
					formData.append('image', compressed, file.name);

					const uploadResponse = await fetch('/api/products/image', {
						method: 'POST',
						credentials: 'include',
						body: formData
					});

					if (!uploadResponse.ok) {
						throw new Error('Erreur lors du téléchargement de l\'image');
					}

					const { fileId } = await uploadResponse.json();
					uploadedImageIds.push(fileId);
				}
			}

			// Prepare update data
			const updateData = new FormData();
			updateData.append('name', name.trim());
		updateData.append('price', String(price));
			if (sizes.length > 0) {
				updateData.append('sizes', sizes.join('|'));
			} else {
				updateData.append('sizes', ''); // Clear sizes
			}

			if (colors.length > 0) {
				updateData.append('colors', colors.join('|'));
			} else {
				updateData.append('colors', ''); // Clear colors
			}

			// Handle images - we need to send the new image structure
			// Build final list: kept existing ids (existingImageIds) + newly uploaded (uploadedImageIds)
			const finalIds: string[] = [...existingImageIds, ...uploadedImageIds];
			if (finalIds.length > 0) {
				// first is primary, rest are additional
				updateData.append('image_file_id', finalIds[0]);
				if (finalIds.length > 1) {
					updateData.append('image_file_ids', finalIds.slice(1).join(','));
				} else {
					updateData.append('image_file_ids', '');
				}
			} else {
				// Explicitly clear images if user removed all
				updateData.append('image_file_id', '');
				updateData.append('image_file_ids', '');
			}

			const response = await fetch(`/api/products/${currentProduct.uuid}`, {
				method: 'PUT',
				credentials: 'include',
				body: updateData
			});

			if (!response.ok) {
				const error = await response.json();
				throw new Error(error.error || 'Erreur lors de la mise à jour');
			}
            console.log('Product updated successfully');
			// Success! Just close the modal - the parent will handle the refresh
			close();
		} catch (err: any) {
			errorMsg = err?.message || 'Une erreur est survenue';
		} finally {
			isSubmitting = false;
		}
	}

   function close() {
	   // Explicitly clear local state and close modal
	   currentProduct = null;
	   isOpen = false;
	   editingProduct.set(null);
   }
</script>

{#if isOpen && currentProduct}
	<div
		class="z-50 fixed inset-0 flex items-center justify-center bg-black/50 p-4 backdrop-blur-[1px]"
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
			class="relative w-full max-w-2xl max-h-[90vh] overflow-auto rounded-xl bg-white shadow-2xl"
			aria-modal="true"
			onclick={(e) => e.stopPropagation()}
			onkeydown={(e) => e.stopPropagation()}
			role="dialog"
			tabindex="-1"
		>
			<!-- Header -->
			<div class="sticky top-0 z-10 bg-white border-b border-gray-200 px-6 py-4">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-3">
						<div class="rounded-lg bg-yellow-100 p-2">
							<CubeIcon class="h-5 w-5 text-yellow-600" />
						</div>
						<div>
							<h2 class="text-lg font-semibold text-gray-900">Modifier le produit</h2>
							<p class="text-sm text-gray-600">Modifiez les informations de votre produit</p>
						</div>
					</div>
					<button
						onclick={close}
						disabled={isSubmitting}
						class="rounded-lg p-2 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-yellow-500 disabled:cursor-not-allowed disabled:opacity-50"
						aria-label="Fermer"
					>
						x
					</button>
				</div>
			</div>

			<!-- Form Content -->
			<form onsubmit={submit} class="p-6 space-y-6">
				<!-- Error Message -->
				{#if errorMsg}
					<div class="flex items-start gap-3 rounded-lg border border-red-200 bg-red-50 p-4">
						<WarningIcon class="h-5 w-5 flex-shrink-0 text-red-500 mt-0.5" />
						<span class="text-sm text-red-700">{errorMsg}</span>
					</div>
				{/if}

				<!-- Product Name -->
				<div>
					<label for="edit-name" class="block text-sm font-medium text-gray-700 mb-2">
						Nom du produit *
					</label>
					<input
						id="edit-name"
						type="text"
						bind:value={name}
						oninput={(e) => {
							name = sanitizeAlphaSpace(e.currentTarget.value);
						}}
						class="w-full rounded-lg border-gray-300 shadow-sm focus:border-yellow-500 focus:ring-yellow-500 transition-colors"
						placeholder="Nom de votre produit"
						required
						disabled={isSubmitting}
						class:border-red-300={attempted && !isAlphaSpace(name)}
						class:bg-red-50={attempted && !isAlphaSpace(name)}
					/>
					{#if attempted && !isAlphaSpace(name)}
						<p class="mt-1 text-xs text-red-600">
							Le nom doit contenir au moins 2 caractères et uniquement des lettres et espaces.
						</p>
					{/if}
				</div>

				<!-- Price -->
				<div>
					<label for="edit-price" class="block text-sm font-medium text-gray-700 mb-2">
						Prix *
					</label>
					<div class="relative">
						<span class="pointer-events-none absolute left-3 top-2.5 text-xs text-gray-500"
							>KMF</span
						>
						<input
							id="edit-price"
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
							class="w-full rounded-lg border-gray-300 shadow-sm focus:border-yellow-500 focus:ring-yellow-500 transition-colors pl-12"
							placeholder="1000"
							required
							disabled={isSubmitting}
							class:border-red-300={attempted && !isValidPrice(price)}
							class:bg-red-50={attempted && !isValidPrice(price)}
						/>
					</div>
					{#if attempted && !isValidPrice(price)}
						<p class="mt-1 text-xs text-red-600">
							Le prix doit être un nombre supérieur à zéro
						</p>
					{/if}
				</div>

				<!-- Description -->
				<div>
					<label for="edit-description" class="block text-sm font-medium text-gray-700 mb-2">
						Description *
					</label>
					<textarea
						id="edit-description"
						bind:value={description}
						oninput={(e) => {
							description = sanitizeDescription(e.currentTarget.value);
						}}
						rows="4"
						class="w-full rounded-lg border-gray-300 shadow-sm focus:border-yellow-500 focus:ring-yellow-500 transition-colors resize-none"
						placeholder="Décrivez votre produit en détail..."
						required
						disabled={isSubmitting}
						class:border-red-300={attempted && !isValidDescription(description)}
						class:bg-red-50={attempted && !isValidDescription(description)}
					></textarea>
					{#if attempted && !isValidDescription(description)}
						<p class="mt-1 text-xs text-red-600">
							La description doit contenir au moins 2 caractères.
						</p>
					{/if}
				</div>

				<!-- Subcategories -->
				<div>
					<div class="block text-sm font-medium text-gray-700 mb-2">
						Sous-catégories *
					</div>
					{#if selectedSubcategories.length > 0}
						<div class="mb-2 flex flex-wrap gap-2">
							{#each selectedSubcategories as sub}
								<span class="inline-flex items-center px-2 py-1 rounded bg-gray-100 text-sm text-gray-800">{sub}</span>
							{/each}
						</div>
					{/if}
					<CategoryMultiSelect 
						bind:value={selectedSubcategories} 
						groupedOptions={subcategoriesOptions}
						error={attempted && selectedSubcategories.length === 0}
						placeholder="Sélectionnez vos sous-catégories..."
					/>
					{#if attempted && selectedSubcategories.length === 0}
						<p class="mt-1 text-xs text-red-600">Sélectionnez au moins une sous-catégorie.</p>
					{/if}
				</div>

				<!-- Images Section -->
				<div>
					<div class="block text-sm font-medium text-gray-700 mb-2">
						Images {existingImageUrls.length === 0 && imageFiles.length === 0 ? '*' : ''}
					</div>

					<!-- Existing Images -->
					{#if existingImageUrls.length > 0}
						<div class="mb-4">
							<p class="text-xs text-gray-600 mb-2">Images actuelles:</p>
							<div class="grid grid-cols-3 gap-2">
								{#each existingImageUrls as url, i}
									<div class="relative group">
										<img
											src={url}
											alt="Produit existant"
											class="w-full h-20 object-cover rounded-lg border-2 border-gray-200"
										/>
										<button
											type="button"
											onclick={() => removeExistingImageAt(i)}
											disabled={isSubmitting}
											class="absolute -top-2 -right-2 bg-red-500 text-white rounded-full w-6 h-6 flex items-center justify-center text-xs hover:bg-red-600 opacity-0 group-hover:opacity-100 transition-opacity disabled:cursor-not-allowed"
											aria-label="Supprimer l'image"
										>
											x
										</button>
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<!-- New Images Upload -->
					{#if existingImageUrls.length + imageFiles.length < 5}
						<div
							class="border-2 border-dashed border-gray-300 rounded-lg p-6 text-center hover:border-yellow-400 transition-colors"
							class:border-yellow-400={!isSubmitting}
							ondrop={onDrop}
							ondragover={(e) => e.preventDefault()}
							role="button"
							tabindex="0"
							aria-label="Zone de glisser-déposer pour télécharger des images"
							onkeydown={(e) => {
								if (e.key === 'Enter' || e.key === ' ') {
									e.preventDefault();
									document.getElementById('image-upload')?.click();
								}
							}}
						>
							<CubeIcon class="mx-auto h-8 w-8 text-gray-400 mb-3" />
							<p class="text-sm text-gray-600 mb-2">
								Glissez vos images ici ou
								<label
									for="image-upload"
									class="text-yellow-600 hover:text-yellow-500 cursor-pointer font-medium"
								>
									parcourez
								</label>
							</p>
							<input
								id="image-upload"
								type="file"
								multiple
								accept="image/*"
								onchange={onFileChange}
								disabled={isSubmitting}
								class="hidden"
							/>
							<p class="text-xs text-gray-500">
								PNG, JPG, WebP jusqu'à ({5 - existingImageUrls.length - imageFiles.length} restantes)
							</p>
						</div>
					{/if}

					<!-- New Image Previews -->
					{#if imageFiles.length > 0}
						<div class="mt-4">
							<p class="text-xs text-gray-600 mb-2">Nouvelles images:</p>
							<div class="grid grid-cols-3 gap-2">
								{#each imageFiles as file, i}
									<div class="relative group">
										{#if previewUrls[i]}
											<img
												src={previewUrls[i]}
												alt="Aperçu de {file.name}"
												class="w-full h-20 object-cover rounded-lg border-2 border-yellow-200"
											/>
										{:else}
											<div class="w-full h-20 bg-gray-100 rounded-lg border-2 border-gray-200 flex items-center justify-center">
												<LoadingIcon class="h-4 w-4 animate-spin text-gray-400" />
											</div>
										{/if}
										<button
											type="button"
											onclick={() => removeImageAt(i)}
											disabled={isSubmitting}
											class="absolute -top-2 -right-2 bg-red-500 text-white rounded-full w-6 h-6 flex items-center justify-center text-xs hover:bg-red-600 opacity-0 group-hover:opacity-100 transition-opacity disabled:cursor-not-allowed"
											aria-label="Supprimer l'image"
										>
											x
										</button>
									</div>
								{/each}
							</div>
						</div>
					{/if}

					{#if attempted && existingImageUrls.length === 0 && imageFiles.length === 0}
						<p class="mt-1 text-xs text-red-600">Au moins une image est requise.</p>
					{/if}
				</div>

				<!-- Sizes -->
				<div>
					<div class="block text-sm font-medium text-gray-700 mb-2">
						Tailles disponibles
					</div>
					<div class="space-y-3">
						{#if sizes.length > 0}
							<div class="flex flex-wrap gap-2">
								{#each sizes as size, i}
									<span class="inline-flex items-center px-3 py-1 rounded-full text-sm bg-blue-100 text-blue-800">
										{size}
										<button
											type="button"
											onclick={() => removeSizeAt(i)}
											disabled={isSubmitting}
											class="ml-2 text-blue-600 hover:text-blue-800 disabled:cursor-not-allowed"
											aria-label="Supprimer la taille"
										>
											x
										</button>
									</span>
								{/each}
							</div>
						{/if}
						<div class="flex gap-2">
							<label for="size-input" class="sr-only">Ajouter une taille</label>
							<input
								id="size-input"
								type="text"
								bind:value={sizeDraft}
								oninput={(e) => {
									sizeDraft = sanitizeSize(e.currentTarget.value);
								}}
								onkeydown={(e) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										addSizesFromDraft();
									}
								}}
								placeholder="S, M, L, XL, 36, 38..."
								class="flex-1 rounded-lg border-gray-300 shadow-sm focus:border-yellow-500 focus:ring-yellow-500 text-sm"
								disabled={isSubmitting}
							/>
							<button
								type="button"
								onclick={addSizesFromDraft}
								disabled={!sizeDraft.trim() || isSubmitting}
								class="px-4 py-2 bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-50 text-sm font-medium"
							>
								Ajouter
							</button>
						</div>
					</div>
				</div>

				<!-- Colors -->
				<div>
					<div class="block text-sm font-medium text-gray-700 mb-2">
						Couleurs disponibles
					</div>
					<div class="space-y-3">
						{#if colors.length > 0}
							<div class="flex flex-wrap gap-2">
								{#each colors as color, i}
									<span class="inline-flex items-center px-3 py-1 rounded-full text-sm bg-green-100 text-green-800">
										{color}
										<button
											type="button"
											onclick={() => removeColorAt(i)}
											disabled={isSubmitting}
											class="ml-2 text-green-600 hover:text-green-800 disabled:cursor-not-allowed"
											aria-label="Supprimer la couleur"
										>
											x
										</button>
									</span>
								{/each}
							</div>
						{/if}
						<div class="flex gap-2">
							<label for="color-input" class="sr-only">Ajouter une couleur</label>
							<input
								id="color-input"
								type="text"
								bind:value={colorDraft}
								oninput={(e) => {
									colorDraft = sanitizeAlphaSpace(e.currentTarget.value);
								}}
								onkeydown={(e) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										addColorsFromDraft();
									}
								}}
								placeholder="Rouge, Bleu, Vert..."
								class="flex-1 rounded-lg border-gray-300 shadow-sm focus:border-yellow-500 focus:ring-yellow-500 text-sm"
								disabled={isSubmitting}
							/>
							<button
								type="button"
								onclick={addColorsFromDraft}
								disabled={!colorDraft.trim() || isSubmitting}
								class="px-4 py-2 bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-50 text-sm font-medium"
							>
								Ajouter
							</button>
						</div>
					</div>
				</div>

				<!-- Form Actions -->
				<div class="flex gap-3 pt-4 border-t border-gray-200">
					<button
						type="button"
						onclick={close}
						disabled={isSubmitting}
						class="flex-1 rounded-lg border border-gray-300 bg-white px-4 py-3 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-50"
					>
						Annuler
					</button>
					<button
						type="submit"
						disabled={!canSubmit || isSubmitting}
						class="flex-1 rounded-lg bg-yellow-500 px-4 py-3 text-sm font-medium text-white transition-colors hover:bg-yellow-600 focus:outline-none focus:ring-2 focus:ring-yellow-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
					>
						{#if isSubmitting}
							<div class="flex items-center justify-center gap-2">
								<LoadingIcon class="h-4 w-4 animate-spin" />
								Mise à jour...
							</div>
						{:else}
							Sauvegarder les modifications
						{/if}
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}

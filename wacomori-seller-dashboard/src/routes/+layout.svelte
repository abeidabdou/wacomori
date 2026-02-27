<script lang="ts">
	import '../app.css';
	import {
		userWhatsappNumber,
		sideBarDisplay,
		activePage,
		createProfilActive,
		smallScreen
	} from '$lib/components/reusable-variables';
	import NavTabs from '$lib/components/NavTabs.svelte';
	import AddProduct from '$lib/components/AddProduct.svelte';
	import EditProduct from '$lib/components/EditProduct.svelte';
	import { toggleSideBar, getPageKey, getPageName } from '$lib/components/reusable-fonctions';
	import OpenPanel from '$lib/wacomori-icons/panel.svg?component';
	import { onMount } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import Loading from '$lib/wacomori-icons/loading.svg?component';

	let { children, data } = $props();
	let loading = $state(true);
	let errorMsg = $state('');
	let screenWidth = $state(0);
	let pageName = $state('');

	onMount(() => {
		// Keep local title in sync with store
		const unsub = activePage.subscribe((value) => {
			pageName = getPageName(value);
		});

		// Set active page from current route (initial load)
		activePage.set(getPageKey(window.location.pathname));

		// Get the current screen width
		screenWidth = window.innerWidth;

		// Update the sidebar display state based on the screen width
		if (screenWidth < 768) {
			sideBarDisplay.set('hidden');
			smallScreen.set(true);
		} else {
			sideBarDisplay.set('visible');
			smallScreen.set(false);
		}

		// Cleanup
		return () => {
			unsub();
		};
	});

	// Update active page on client-side navigations
	afterNavigate(({ to }) => {
		if (to?.url) {
			activePage.set(getPageKey(to.url.pathname));
		}
	});

	$effect(() => {
		if (data?.errorMsg) {
			loading = false;
			errorMsg = data.errorMsg;
		} else {
			// Set the WhatsApp number in the store for use in components
			userWhatsappNumber.set(data?.user_whatsapp_number || '');
			loading = false;
			errorMsg = '';
		}
	});
</script>

<div class="flex h-full bg-gray-50">
	{#if !$createProfilActive}
		<div
			class={`fixed z-40 left-0 top-0 h-full w-64 bg-white shadow-lg transition-transform duration-300 ease-in-out ${$sideBarDisplay === 'hidden' ? '-translate-x-full' : 'translate-x-0'}`}
		>
			<NavTabs />
		</div>
	{/if}

	<div
		class={`${$createProfilActive ? 'w-full' : `w-full transition-all duration-300 ease-in-out ${$smallScreen ? ' ml-0 py-0 px-2' : $sideBarDisplay === 'hidden' ? 'ml-0 py-0' : 'ml-64 py-4 px-6'}`}`}
	>
		{#if loading}
			<div
				class="mx-auto flex h-screen max-w-6xl items-center justify-center text-lg text-gray-700"
			>
				<Loading class="h-10 w-10 animate-spin text-black-500" />
			</div>
		{:else if errorMsg}
			<div class="mx-auto flex h-screen max-w-6xl items-center justify-center text-lg text-red-700">
				Erreur : {errorMsg}
			</div>
		{:else}
			{#if !$createProfilActive}
				<div
					class={`mx-auto flex max-w-6xl items-center gap-2 py-4 ${$smallScreen ? 'visible' : $sideBarDisplay === 'hidden' ? 'visible' : 'hidden'}`}
				>
					<button type="button" onclick={toggleSideBar} aria-label="Fermer le panneau">
						<OpenPanel class="h-5 w-5 text-gray-500" />
					</button>

					<span class="text-gray-500">{pageName}</span>
				</div>
			{/if}
			{@render children()}
		{/if}
	</div>
</div>

<!-- Global modal portal -->
<AddProduct />
<EditProduct />

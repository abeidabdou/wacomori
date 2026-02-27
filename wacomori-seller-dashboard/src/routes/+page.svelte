<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';

	// Redirect to products page
	onMount(() => {
		goto('/produits', { replaceState: true });
	});
</script>

<script lang="ts">
	import '../../app.css';
	let { children, data } = $props();
	let errorMsg = $state('');
	$effect(() => {
		errorMsg = data?.errorMsg || '';
	});
</script>

{#if errorMsg}
	<div class="flex items-center justify-center h-screen text-lg text-red-700 bg-red-50">
		Erreur : {errorMsg}
	</div>
{:else}
	<div class="flex h-screen flex-col">
		<div class="flex-grow">
			{@render children()}
		</div>
	</div>
{/if}

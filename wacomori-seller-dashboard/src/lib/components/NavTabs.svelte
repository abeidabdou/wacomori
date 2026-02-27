<script>
	import ClosePanel from '$lib/wacomori-icons/close-panel.svg?component';
	import Cube from '$lib/wacomori-icons/cube.svg?component';
	import UserSettingsIcon from '$lib/wacomori-icons/user-settings-icon.svg?component';
	import AddIcon from '$lib/wacomori-icons/add-icon.svg?component';
	import { toggleSideBar } from '$lib/components/reusable-fonctions';
	import { activePage, showAddProductModal } from '$lib/components/reusable-variables';
	import { goto } from '$app/navigation';
</script>

<div class="flex h-full w-64 flex-col border-r border-gray-200 bg-white shadow-sm">
	<div class="flex justify-end py-4 pr-4">
		<button type="button" class="p-1" onclick={toggleSideBar} aria-label="Fermer le panneau">
			<ClosePanel class="h-5 w-5 text-gray-200" />
		</button>
	</div>
	<div class="flex-1 px-2 py-2">
		<div class="space-y-1">
			<nav class="flex flex-col space-y-2">
				<!-- Products Tab -->
				<button
					class={`flex w-full items-center rounded-lg px-3 py-3 text-sm font-medium transition-colors ${$activePage === 'products' ? 'bg-yellow-50 text-yellow-700' : 'text-gray-700 hover:bg-gray-50 hover:text-gray-900'}`}
					aria-current={$activePage === 'products' ? 'page' : undefined}
					onclick={() => {activePage.set('products'); goto('/produits')}}>
					<Cube class="mr-3 h-5 w-5 flex-shrink-0" />
					<span>Produits</span>
				</button>

				<!-- Settings Tab -->
				<button
					class={`flex w-full items-center rounded-lg px-3 py-3 text-sm font-medium transition-colors ${$activePage === 'settings' ? 'bg-yellow-50 text-yellow-700' : 'text-gray-700 hover:bg-gray-50 hover:text-gray-900'}`}
					aria-current={$activePage === 'settings' ? 'page' : undefined}
					onclick={() => {activePage.set('settings'); goto('/parametres')}}>
					<UserSettingsIcon class="mr-3 h-5 w-5 flex-shrink-0" />
					<span>Paramètres</span>
				</button>
			</nav>
		</div>
	</div>
	<div class="border-t border-gray-200 px-4 py-4">
		<button
			class="flex w-full items-center justify-center rounded-lg bg-yellow-500 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-yellow-600"
			onclick={() => showAddProductModal.set(true)}
		>
			<AddIcon class="mr-2 h-4 w-4" />
			<span>Ajouter Produit</span>
		</button>
	</div>
</div>

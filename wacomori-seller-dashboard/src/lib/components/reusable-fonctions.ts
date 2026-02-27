import { sideBarDisplay } from '$lib/components/reusable-variables';

// Toggle the sidebar display state between 'hidden' and 'visible'
function toggleSideBar() {
	sideBarDisplay.update((n) => (n === 'hidden' ? 'visible' : 'hidden'));
}

// Page key type and lookup maps
type PageKey = 'dashboard' | 'products' | 'requests' | 'analytics' | 'settings';

const pageNameByKey: Record<PageKey, string> = {
	dashboard: 'Tableau de bord',
	products: 'Produits',
	requests: 'Demandes WhatsApp',
	analytics: 'Analyses',
	settings: 'Paramètres'
};

function isPageKey(value: string): value is PageKey {
	return (
		value === 'dashboard' ||
		value === 'products' ||
		value === 'requests' ||
		value === 'analytics' ||
		value === 'settings'
	);
}

function keyFromPathname(pathname: string): PageKey {
	if (pathname.startsWith('/produits')) return 'products';
	if (pathname.startsWith('/demandes-whatsapp')) return 'requests';
	if (pathname.startsWith('/analyses')) return 'analytics';
	if (pathname.startsWith('/parametres')) return 'settings';
	return 'dashboard';
}

// Combined resolver: accepts either a key or a pathname and returns both key and name
function resolvePage(input: string): { key: PageKey; name: string } {
	const key: PageKey = input.startsWith('/')
		? keyFromPathname(input)
		: isPageKey(input)
			? input
			: 'dashboard';
	return { key, name: pageNameByKey[key] };
}

// Convenience helpers built on top of the resolver
function getPageKey(input: string): PageKey {
	return resolvePage(input).key;
}

function getPageName(input: string): string {
	return resolvePage(input).name;
}

// Backward-compatible wrappers (can be removed later)
function mapPageName(key: string) { return getPageName(key); }
function pageKeyFromPath(pathname: string) { return keyFromPathname(pathname); }

export { toggleSideBar, resolvePage, getPageKey, getPageName, mapPageName, pageKeyFromPath };

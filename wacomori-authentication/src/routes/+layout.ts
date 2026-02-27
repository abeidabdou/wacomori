import type { LayoutLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: LayoutLoad = async ({ fetch, url }) => {
	try {
		const controller = new AbortController();
		const timeout = setTimeout(() => controller.abort(), 8000); // 8s timeout
		const res = await fetch('/api/protected', {
			credentials: 'include',
			signal: controller.signal
		});
		clearTimeout(timeout);
		const params = new URL(url.href).searchParams;
		const defaultRedirect = url.origin.replace(/:\d+$/, ':5173');
		const redirectUrl = params.get('redirect') || defaultRedirect;
		if (res.ok) {
			// Already authenticated, redirect to the redirectUrl or homepage
			throw redirect(302, redirectUrl);
		}
		return {};
	} catch (err: unknown) {
		if (err instanceof Error && err.name === 'AbortError') {
			return {
				errorMsg: "Le serveur d'authentification est lent ou injoignable. Veuillez réessayer."
			};
		}
		if (typeof err === 'object' && err !== null && 'status' in err && 'location' in err) {
			throw err; // SvelteKit redirect
		}
		return { errorMsg: "Erreur inattendue lors de la vérification de l'authentification." };
	}
};

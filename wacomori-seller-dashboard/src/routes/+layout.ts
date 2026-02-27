import type { LayoutLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: LayoutLoad = async ({ fetch, url }) => {
	try {
		// Run both API calls in parallel
		const controller = new AbortController();
		const timeout = setTimeout(() => controller.abort(), 8000);
		const [authRes, profileRes] = await Promise.all([
			fetch('/api/protected', {
				credentials: 'include',
				signal: controller.signal
			}),
			fetch('/api/seller/profile', {
				credentials: 'include'
			})
		]);
		clearTimeout(timeout);

		// Handle authentication
		if (!authRes.ok) {
			const authUrl = url.origin.replace(/:\d+$/, ':5175');
			throw redirect(302, `${authUrl}/?redirect=${encodeURIComponent(url.href)}`);
		}

		// Get phone for placeholder from protected endpoint
		const info = await authRes.json();
		const phone: string | undefined = info?.phone;
		const digits = (phone ?? '').replace(/\D/g, '');
		const user_whatsapp_number = digits.length >= 7 ? digits.slice(-7) : '';

		// Handle seller profile logic
		if (profileRes.status === 200) {
			if (url.pathname.startsWith('/profil')) {
				throw redirect(302, `/`);
			}
			return { user_whatsapp_number };
		}

		if (profileRes.status === 404) {
			if (!url.pathname.startsWith('/profil')) {
				throw redirect(302, `/profil`);
			}
			return { user_whatsapp_number };
		}

		// Other errors
		return {
			user_whatsapp_number
		};
	} catch (err: unknown) {
		if (err instanceof Error && err.name === 'AbortError') {
			return {
				errorMsg: "Le serveur d'authentification est lent ou injoignable. Veuillez réessayer."
			};
		}
		if (typeof err === 'object' && err !== null && 'status' in err && 'location' in err) {
			throw err; // SvelteKit redirect
		}
		// Optionally log error for debugging
		// console.error(err);
		return {
			errorMsg:
				"Erreur inattendue lors de la vérification de l'authentification ou du profil vendeur."
		};
	}
};

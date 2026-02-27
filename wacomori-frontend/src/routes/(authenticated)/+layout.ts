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
    if (!res.ok) {
      const authUrl = url.origin.replace(/:\d+$/, ':5175');
      throw redirect(302, `${authUrl}/?redirect=${encodeURIComponent(url.href)}`);
    }
    return {};
  } catch (err: unknown) {
    if (err instanceof Error && err.name === 'AbortError') {
      return { errorMsg: "Le serveur d'authentification est lent ou injoignable. Veuillez réessayer." };
    }
    if (typeof err === 'object' && err !== null && 'status' in err && 'location' in err) {
      throw err; // SvelteKit redirect
    }
    return { errorMsg: "Erreur inattendue lors de la vérification de l'authentification." };
  }
};

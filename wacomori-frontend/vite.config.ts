import devtoolsJson from 'vite-plugin-devtools-json';
import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { enhancedImages } from '@sveltejs/enhanced-img';
import svg from '@poppanator/sveltekit-svg';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [tailwindcss(), enhancedImages(), sveltekit(), svg(), devtoolsJson()],
	server: {
		host: '0.0.0.0',
		port: 5173,
		strictPort: false,
		proxy: {
			'/api': {
				target: 'http://192.168.93.36:8080',
				changeOrigin: true,
				secure: false
			}
		}
	}
});

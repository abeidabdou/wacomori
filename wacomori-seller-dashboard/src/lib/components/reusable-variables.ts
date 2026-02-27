import { writable } from "svelte/store";

// Create profil is the active page
export const createProfilActive = writable(false);

// Holds the authenticated seller's WhatsApp number from the backend
export const userWhatsappNumber = writable('');

// Holds the sidebar display state
export const sideBarDisplay = writable('hidden');

// Holds the currently active page in the dashboard
export const activePage = writable('dashboard');

// Controls the visibility of the Add Product modal
export const showAddProductModal = writable(false);

// Check if the user screen is desktop or mobile
export const smallScreen = writable(true);

// Controls the product being edited
export const editingProduct = writable<any>(null);

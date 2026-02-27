import { writable } from 'svelte/store';

export const categoryOptions = writable<string[]>([
	'Mode & Vêtements',
	'Accessoires & Bijoux',
	'Beauté & Santé',
	'Électronique & High-Tech',
	'Scolarité',
	'Maison & Jardin',
	'Sport & Loisirs',
	'Bébés & Puériculture',
	'Auto & Moto',
	'Produits Locaux & Artisanat'
]);

export const sousCategories = writable<Record<string, string[]>>({
	'Mode & Vêtements': [
		'T-shirts & polos',
		'Chemises',
		'Chemisiers & tops',
		'Pulls & gilets',
		'Vestes & manteaux',
		'Costumes & smokings',
		'Robes',
		'Abayas',
		'Jilbabs',
		'Khimars',
		'Hijabs & foulards (voiles)',
		'Niqabs',
		'Tenues de prière (femmes)',
		'Djellabas & qamis (hommes)',
		'Kimonos & caftans',
		'Tuniques & longues chemises',
		'Jupes',
		'Pantalons',
		'Leggings & collants',
		'Sous-vêtements & chaussettes',
		'Lingerie & pyjamas',
		'Maillots de bain',
		'Vêtements de grossesse & allaitement',
		'Vêtements bébés (0-3 ans)',
		'Vêtements enfants (3-12 ans)',
		'Chaussures (baskets, bottes, mocassins, sandales, ...)'
	],
	'Accessoires & Bijoux': [
		'Sacs & pochettes',
		'Bijoux fantaisie',
		'Bijoux en or/argent',
		'Lunettes de soleil',
		'Ceintures & chapeaux',
		'Montres',
		'bonnets & gants'
	],
	'Beauté & Santé': [
		'Maquillage',
		'Soins de la peau',
		'Parfums & déodorants',
		'Produits capillaires',
		'Hygiène et soins personnels',
		'Suppléments & vitamines',
		'Produits de santé',
	],
	'Électronique & High-Tech': [
		'Téléphones & accessoires (coques, chargeurs, écouteurs, ...)',
		'Appareils de Beauté & Santé (soin, santé, bien-être, hygiène, ...)',
		'Appareil de cuisine',
		'Appareils médicaux',
		'Ordinateurs & tablettes',
		'TV, audio & vidéo',
		'Appareils photo & caméras',
		'Consoles & jeux vidéo',
		'Objets connectés (montres, assistants vocaux, ...)'
	],
	'Scolarité': [
		'Fournitures scolaires',
		'Livres & manuels',
		'Matériel éducatif',
	],
	'Maison & Jardin': [
		'Meubles (salon, chambre, bureau)',
		'Décoration intérieure',
		'Luminaires',
		'Cuisine & ustensiles',
		'Électroménager',
		'Literie & linge de maison',
		'Outils de bricolage',
		'Jardinage & plantes',
		'Matériel de construction',
	],
	'Sport & Loisirs': [
		'Vêtements de sport',
		'Équipements de fitness',
		'Accessoires outdoor (tentes, sacs à dos, lampes)',
		'Matériel de sport (football, basket, natation, etc.)',
		'Jeux & jouets',
		'Livres & papeterie',
		'Instruments de musique'
	],
	'Bébés & Puériculture': [
		'Poussettes & sièges auto',
		'Lits & mobilier bébé',
		'Jouets & doudous',
		'Biberons & alimentation bébé',
		"Produits d'hygiène pour bébé",
	],
	'Auto & Moto': [
		'Pièces détachées',
		'Accessoires (GPS, housses, tapis)',
		'Pneus & jantes',
		'Produits d\'entretien',
		'Équipements de sécurité'
	],
	'Produits Locaux & Artisanat': [
		'Vêtements traditionnels (Kadzou, Kofia, ...)',
		'Bijoux artisanaux',
		'Objets de décoration',
		'Cosmétiques naturels'
	],
});

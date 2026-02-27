# Wacomori

Wacomori is an e-commerce platform tailored for the Comoros market, connecting buyers and sellers through a streamlined marketplace experience.

## Key Features

- **Multi-App Architecture**: Separate frontend for customers, seller dashboard, and shared authentication service
- **Product Management**: Create, edit, and manage products with images, categories, sizes, colors, and pricing (KMF)
- **Authentication**: Phone-based OTP authentication with session management (Redis)
- **Seller Profiles**: Business information, WhatsApp integration, location-based listings
- **Category Filtering**: Multi-level category and subcategory filtering with location support
- **Image Storage**: Product images and seller logos via Appwrite storage
- **Network Access**: Configured for local network deployment (supports both localhost and IP access)
- **Responsive Design**: Mobile-first UI with Tailwind CSS, optimized for small screens

## Tech Stack

### Frontend
- **Framework**: SvelteKit 5 with TypeScript
- **Styling**: Tailwind CSS
- **Build Tool**: Vite
- **Ports**: 
  - Customer Frontend: 5173
  - Seller Dashboard: 5174
  - Authentication: 5175

### Backend
- **Language**: Go with Gin framework
- **Database**: PostgreSQL via Supabase
- **Cache**: Redis (Upstash)
- **Storage**: Appwrite for file uploads
- **ORM**: GORM
- **Port**: 8080

## Repo Structure

```
wacomori/
├── wacomori-frontend/          # Customer-facing marketplace
│   ├── src/
│   │   ├── routes/
│   │   │   ├── (app)/          # Main app with product listings
│   │   │   ├── (authenticated)/ # Protected routes (cart, account)
│   │   │   └── produit/        # Product detail pages
│   │   └── lib/
│   │       ├── components/     # Reusable UI components
│   │       ├── types/          # TypeScript interfaces
│   │       └── wacomori-icons/ # SVG icon components
│   ├── static/                 # Static assets
│   └── vite.config.ts
│
├── wacomori-seller-dashboard/  # Seller management interface
│   ├── src/
│   │   ├── routes/
│   │   │   ├── produits/       # Product listing and management
│   │   │   ├── parametres/     # Settings and profile
│   │   │   └── profil/         # Onboarding flow
│   │   └── lib/
│   │       └── components/     # AddProduct, EditProduct, NavTabs, etc.
│   └── messages/               # i18n localization (en, es)
│
├── wacomori-authentication/    # Shared authentication service
│   ├── src/
│   │   └── routes/             # Login/OTP flows
│   └── e2e/                    # Playwright tests
│
├── wacomori-backend/           # Go API server
│   ├── api/                    # HTTP handlers
│   │   ├── auth.go             # Authentication endpoints
│   │   ├── products.go         # Product CRUD
│   │   ├── seller_profile.go   # Seller profile management
│   │   ├── images_upload.go    # Appwrite image upload
│   │   └── images_proxy.go     # Image URL proxy
│   ├── middleware/             # CORS, auth middleware
│   ├── models/                 # Data models (User, Product, SellerProfile)
│   ├── setup/                  # Config and database initialization
│   ├── utils/                  # OTP, migrations
│   └── main.go                 # Server entry point
│
└── .gitignore                  # Git ignore rules
```

## Requirements

### Frontend Apps
- Node.js 18+ and npm/yarn/pnpm
- Modern browser with JavaScript enabled

### Backend
- Go 1.21+
- PostgreSQL database (Supabase)
- Redis instance (Upstash recommended)
- Appwrite instance for file storage

### Environment Variables
Create `.env` in `wacomori-backend/`:
```env
PORT=8080
SUPDSN=postgresql://user:pass@host:port/db?sslmode=require
REDIS_URL=redis://default:password@host:port
APPWRITE_ENDPOINT=https://cloud.appwrite.io/v1
APPWRITE_PROJECT_ID=your-project-id
APPWRITE_API_KEY=your-api-key
APPWRITE_BUCKET_ID=your-bucket-id
CORS_ALLOWED_ORIGIN=http://localhost:5173,http://localhost:5174,http://localhost:5175,http://192.168.93.36:5173,http://192.168.93.36:5174,http://192.168.93.36:5175
```

## Where to Look First

### Customer Frontend (`wacomori-frontend/`)
- Main product page: `src/routes/(app)/+page.svelte`
- Product modal: `src/lib/components/ProductView.svelte`
- Product types: `src/lib/types/product.ts`

### Seller Dashboard (`wacomori-seller-dashboard/`)
- Product management: `src/routes/produits/+page.svelte`
- Add/Edit forms: `src/lib/components/AddProduct.svelte`, `EditProduct.svelte`
- Settings: `src/routes/parametres/+page.svelte`
- Navigation: `src/lib/components/NavTabs.svelte`

### Backend (`wacomori-backend/`)
- API entry: `main.go` and `api/routes.go`
- Product handlers: `api/products.go`
- Auth logic: `api/auth.go` and `middleware/auth.go`
- Data models: `models/product.go`, `models/seller_profile.go`

## Quick Start

### 1. Install Dependencies

**Frontend apps:**
```bash
cd wacomori-frontend && npm install
cd ../wacomori-seller-dashboard && npm install
cd ../wacomori-authentication && npm install
```

**Backend:**
```bash
cd wacomori-backend
go mod download
```

### 2. Setup Infrastructure

1. **Create Supabase Project**
   - Run in SQL Editor: `CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`
   - Copy connection string to `.env` as `SUPDSN`

2. **Setup Redis**
   - Create Upstash Redis instance
   - Copy URL to `.env` as `REDIS_URL`

3. **Setup Appwrite**
   - Create project and storage bucket
   - Add credentials to `.env`

### 3. Run Development Servers

**Terminal 1 - Backend:**
```bash
cd wacomori-backend
go run main.go
# Or with hot reload: air
```

**Terminal 2 - Customer Frontend:**
```bash
cd wacomori-frontend
npm run dev
# Accessible at http://localhost:5173
```

**Terminal 3 - Seller Dashboard:**
```bash
cd wacomori-seller-dashboard
npm run dev
# Accessible at http://localhost:5174
```

**Terminal 4 - Authentication:**
```bash
cd wacomori-authentication
npm run dev
# Accessible at http://localhost:5175
```

## Network Access

For testing on other devices on your local network:

1. Update Vite configs if needed (already configured for `0.0.0.0`)
2. Access using your machine's IP (e.g., `http://192.168.93.36:5173`)
3. Backend CORS is configured for both localhost and network IP

## Build

### Frontend Apps
```bash
# Customer frontend
cd wacomori-frontend && npm run build

# Seller dashboard
cd wacomori-seller-dashboard && npm run build

# Authentication
cd wacomori-authentication && npm run build
```

### Backend
```bash
cd wacomori-backend
go build -o wacomori-server main.go
```

## Currency & Localization

- **Currency**: KMF (Comorian Franc)
- **Phone Format**: +269 XXXXXXX (7 digits after country code)
- **Seller Dashboard**: Supports French, English, Spanish (i18n ready)

## Testing

### E2E Tests (Authentication)
```bash
cd wacomori-authentication
npm run test:e2e
```

### Unit Tests (Frontend)
```bash
cd wacomori-frontend
npm run test:unit
```

## Architecture Notes

- **Session Management**: Redis-based sessions with HTTP-only cookies
- **Image Handling**: Uploaded to Appwrite, proxied through backend for consistent URLs
- **Product Categories**: Hierarchical structure with categories and subcategories
- **Location Support**: Island + City structure for Comoros geography
- **Modal Navigation**: Product modals use browser history for back button support

## Contributing

This is a private project. For questions or issues, contact the development team.

## License

Proprietary - All rights reserved

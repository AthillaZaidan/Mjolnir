# Frontend - Mjolnir

Frontend sistem perpustakaan digital Mjolnir dibangun sebagai **Single Page Application (SPA)** menggunakan **React + TypeScript** dengan **Vite** sebagai build tool.

## 📁 Struktur Direktori

```
frontend/
├── index.html           # HTML entry point
├── package.json         # Dependencies & scripts
├── vite.config.ts       # Vite configuration
├── tsconfig.json        # TypeScript configuration
├── tsconfig.app.json    # TypeScript app config
├── tsconfig.node.json   # TypeScript node config
├── eslint.config.js     # ESLint configuration
├── public/              # Static public assets
└── src/
    ├── main.tsx         # React entry point
    ├── style.css        # Global styles (Tailwind)
    ├── assets/          # Static assets
    │   └── fonts/       # Custom fonts
    ├── components/      # Reusable components
    │   └── AppBar.tsx   # Navigation bar
    └── pages/           # Halaman utama
        └── home.tsx     # Home/Landing page
```

## 🔧 Component Details

### `src/main.tsx`
Entry point React yang setup:
- React Router untuk client-side routing
- Context Provider untuk global state
- Toast notifications

### `src/components/`

| Component | Deskripsi |
|-----------|-----------|
| `AppBar.tsx` | Navigation bar dengan links ke Home, Catalog, About |

### `src/pages/`

| Page | Route | Deskripsi |
|------|-------|-----------|
| `home.tsx` | `/` | Landing page dengan hero section dan navigasi |

## 🎨 Styling

Aplikasi menggunakan **Tailwind CSS** dengan custom utilities:

```css
/* Glassmorphism effect */
.bg-glass {
  @apply bg-clip-padding backdrop-blur border-b 
         border-gray-800/5 shadow rounded-xl bg-white/10;
}
```

**Design System:**
- Font: Custom fonts
- Color scheme: Dark mode dengan accent colors
- Effects: Glassmorphism, smooth transitions
- Responsive: Mobile-first dengan breakpoints sm/md/lg

## 🚀 Cara Menjalankan

```bash
# Masuk ke direktori frontend
cd src/frontend

# Install dependencies
npm install

# Development server (hot reload)
npm run dev

# Build untuk production
npm run build

# Preview production build
npm run preview

# Lint check
npm run lint
```

## 📊 Environment Variables

| Variable | Deskripsi |
|----------|-----------|
| `VITE_API_URL` | URL backend API (e.g., `http://localhost:21232`) |

Set di file `.env`:
```
VITE_API_URL=http://localhost:21232
```

Atau saat build:
```bash
VITE_API_URL=http://api.example.com npm run build
```

## 📦 Dependencies

### Production
- `react` & `react-dom` - UI library
- `react-router-dom` - Client-side routing
- `framer-motion` - Animations
- `sonner` - Toast notifications
- `lucide-react` - Icons

### Development
- `typescript` - Type safety
- `vite` - Build tool
- `tailwindcss` - Utility-first CSS
- `postcss` & `autoprefixer` - CSS processing
- `eslint` - Code linting

## 🔗 API Integration

Frontend berkomunikasi dengan backend melalui REST API:

```typescript
// Fetch books with pagination
GET ${VITE_API_URL}/books?limit=12&offset=0&query=alice

// Get book detail + recommendations
GET ${VITE_API_URL}/books/:id

// Search by image (FormData)
POST ${VITE_API_URL}/image

// Search by text document (FormData)
POST ${VITE_API_URL}/text
```

## ⚡ Features

- ✅ Pencarian buku berdasarkan judul (substring matching)
- ✅ Pencarian buku berdasarkan gambar sampul (PCA)
- ✅ Pencarian buku berdasarkan dokumen teks (LSA)
- ✅ Rekomendasi 5 buku serupa di halaman detail
- ✅ Pagination untuk katalog
- ✅ Responsive design (mobile/tablet/desktop)
- ✅ Smooth animations & transitions
- ✅ Loading states & error handling

## 🛠️ Scripts

| Script | Deskripsi |
|--------|-----------|
| `npm run dev` | Start development server dengan hot reload |
| `npm run build` | Build production bundle |
| `npm run preview` | Preview production build locally |
| `npm run lint` | Run ESLint untuk code quality check |

# Frontend - Mjolnir

React + TypeScript SPA untuk sistem perpustakaan digital.

## Menjalankan

```bash
bun run dev --port 21231
```

Atau dengan npm:
```bash
npm run dev -- --port 21231
```

## Struktur

```
frontend/
└── src/
    ├── main.tsx         # Entry point
    ├── style.css        # Global styles (Tailwind)
    ├── components/      # Reusable components (AppBar)
    ├── hooks/           # Custom hooks & Context
    └── pages/           # Home, Catalog, Book, About
```

## Environment Variables

| Variable | Deskripsi |
|----------|-----------|
| `VITE_API_URL` | URL backend API (default: `http://localhost:21232`) |

Set di file `.env`:
```
VITE_API_URL=http://localhost:21232
```

## Tech Stack

- React + TypeScript
- Vite (build tool)
- Tailwind CSS
- Framer Motion (animations)
- React Router

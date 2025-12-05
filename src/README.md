# Source Code - Mjolnir

Folder ini berisi source code untuk sistem perpustakaan digital Mjolnir.

## 📁 Struktur

```
src/
├── backend/    # Server Go (API, algoritma PCA/LSA)
└── frontend/   # Client React + TypeScript (UI)
```

## 🚀 Quick Start

### Backend
```bash
cd backend
go get .
go run .
# Server jalan di http://localhost:21232
```

### Frontend
```bash
cd frontend
bun install
bun run dev --port 21231

# App jalan di http://localhost:21231
```

## 📖 Detail

Lihat README di masing-masing folder untuk dokumentasi lengkap:
- [`backend/README.md`](./backend/README.md)
- [`frontend/README.md`](./frontend/README.md)

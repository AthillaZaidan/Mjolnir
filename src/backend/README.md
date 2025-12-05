# Backend - Mjolnir

Go server untuk sistem perpustakaan digital dengan pencarian gambar (PCA) dan rekomendasi teks (LSA).

## Menjalankan

```bash
go run .
```

Server berjalan di port `21232`.

## Struktur

```
backend/
├── main.go          # Entry point & API endpoints
├── math/            # SVD, PCA, LSA, TF-IDF
├── preprocess/      # Image & text preprocessing
├── train/           # Model training orchestrator
├── caching/         # Model serialization
└── data/            # Dataset (mapper.json, covers/, txt/)
```

## API Endpoints

| Endpoint | Method | Deskripsi |
|----------|--------|-----------|
| `/books` | GET | Daftar buku (pagination: `limit`, `offset`, `query`) |
| `/books/:id` | GET | Detail buku + 5 rekomendasi LSA |
| `/image` | POST | Pencarian berdasarkan gambar (PCA) |
| `/text` | POST | Pencarian berdasarkan teks (LSA) |

## Environment Variables

| Variable | Default | Deskripsi |
|----------|---------|-----------|
| `PORT` | `21232` | Port server |
| `FRONTEND_URL` | `http://localhost:21231` | URL frontend untuk CORS |

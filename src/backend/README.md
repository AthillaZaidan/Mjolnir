# Backend - Mjolnir

Backend sistem perpustakaan digital Mjolnir dibangun menggunakan **Go (Golang)** dengan arsitektur modular untuk menangani pencarian buku berbasis gambar (PCA) dan rekomendasi teks (LSA).

## 📁 Struktur Direktori

```
backend/
├── main.go              # Entry point aplikasi & API endpoints
├── go.mod               # Go module dependencies
├── go.sum               # Dependency checksums
├── data/                # Dataset buku
│   ├── mapper.json      # Metadata buku (ID, title, paths)
│   ├── covers/          # Gambar sampul buku (.jpg)
│   └── txt/             # Konten teks buku (.txt)
├── math/                # Implementasi algoritma aljabar linear
│   ├── vector.go        # Operasi vektor (dot, norm, cosine similarity)
│   ├── matrix.go        # Operasi matriks (multiply, transpose)
│   ├── svd.go           # Singular Value Decomposition (Power Iteration)
│   ├── pca.go           # Principal Component Analysis untuk image retrieval
│   ├── lsa.go           # Latent Semantic Analysis untuk text recommendation
│   └── tf_idf.go        # Term Frequency-Inverse Document Frequency
├── preprocess/          # Preprocessing data
│   ├── image.go         # Load, grayscale, flatten gambar
│   ├── text.go          # Tokenize, stemming, stopword removal
│   ├── preprocess.go    # Parallel processing dokumen
│   ├── stopwords.go     # Daftar stopwords bahasa Inggris
│   └── mapper.go        # Load metadata dari mapper.json
├── controllers/         # HTTP handlers
│   └── controllers.go   # Request handlers untuk API endpoints
└── routes/              # Routing
    └── routes.go        # Route definitions
```

## 🔧 Package Details

### `main.go`
Entry point aplikasi yang menginisialisasi HTTP server dan mendefinisikan API endpoints:

| Endpoint | Method | Deskripsi |
|----------|--------|-----------|
| `/books` | GET | Daftar buku dengan pagination (`limit`, `offset`, `query`) |
| `/books/:id` | GET | Detail buku + 5 rekomendasi LSA |
| `/image` | POST | Upload gambar untuk pencarian visual (PCA) |
| `/text` | POST | Upload teks untuk pencarian semantik (LSA) |
| `/data/*` | GET | Static file server untuk covers dan txt |

### `math/`
Implementasi algoritma aljabar linear dari scratch:

- **`vector.go`** - Operasi vektor: `Dot()`, `Norm()`, `CosineSimilarity()`, `Add()`, `Sub()`, `Scale()`
- **`matrix.go`** - Wrapper gonum/mat: `Multiply()`, `Transpose()`, `VectorsToMatrix()`
- **`svd.go`** - SVD menggunakan Power Iteration + Deflation untuk eigendecomposition
- **`pca.go`** - PCA model: `Fit()`, `Transform()`, `ComputeImageSimilarity()`
- **`lsa.go`** - LSA model: `Fit()`, `FindSimilarDocuments()`, `SearchByText()`
- **`tf_idf.go`** - Pembobotan TF-IDF: `TermFrequency()`, `InverseDocumentFrequency()`, `Build_TF_IDF()`

### `preprocess/`
Preprocessing data gambar dan teks:

- **`image.go`** - `LoadIMG()`, `ToGray()`, `FlattenGray()`, `ProcessCoverImage()`
- **`text.go`** - `NormalTokenizer()`, `RemoveStopWords()`, `Stemmer()` (Porter Stemmer)
- **`preprocess.go`** - `ProcessAllTexts()`, `BuildVocabs()`, `BuildTermDocumentMatrix()` (parallel)
- **`stopwords.go`** - Daftar 127 stopwords bahasa Inggris untuk text filtering
- **`mapper.go`** - `LoadMapper()` untuk membaca metadata buku dari JSON

### `controllers/`
HTTP request handlers:

- **`controllers.go`** - Handler functions untuk setiap API endpoint

### `routes/`
Route definitions:

- **`routes.go`** - Setup routing dengan Gin framework

## 🚀 Cara Menjalankan

```bash
# Masuk ke direktori backend
cd src/backend

# Install dependencies
go get .

# Jalankan server (port 21232)
go run .

# Atau build binary
go build -o mjolnir main.go
./mjolnir
```

## 📊 Environment Variables

| Variable | Default | Deskripsi |
|----------|---------|-----------|
| `PORT` | `21232` | Port server |
| `FRONTEND_URL` | `http://localhost:21231` | URL frontend untuk CORS |

## ⚡ Performance

- **Training Time**: ~23 detik untuk 523 buku
- **Image Search**: <100ms response time
- **Text Search**: <80ms response time
- **Memory Footprint**: ~250-300MB (models cached in memory)

## 🧮 Algoritma

### SVD (Singular Value Decomposition)
Implementasi menggunakan **Power Iteration** dengan deflation:
- Convergence threshold: ε = 1e-12
- Maximum iterations: 200
- Hasil: U, Σ, V^T matrices

### PCA (Principal Component Analysis)
- Input: 60,000 dimensional vectors (200×300 grayscale images)
- Output: k=50 principal components
- Similarity metric: Cosine similarity

### LSA (Latent Semantic Analysis)
- Input: TF-IDF weighted term-document matrix
- Output: k=50 latent semantic dimensions
- Preprocessing: Tokenization, stopword removal, Porter stemming

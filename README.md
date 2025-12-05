# Tugas Besar 2 Aljabar Linier dan Geometri

## Menjalankan Aplikasi

1. Frontend (Port 21231):

   ```
   cd src/frontend
   bun run dev --port 21231
   ```

2. Backend (Port 21232):

   ```
   cd src/backend
   go run .
   ```

### Directory

1. `data`: berisi dataset yang digunakan pada aplikasi ini. Pada repository remote di GitHub tidak disertakan isinya agar efisien.
2. `docs`: berisi laporan tugas besar dan dokumen lainnya.
3. `src`: berisi source code aplikasi dengan `frontend` and `backend` untuk menyimpan kode aplikasi client dan server.
4. `test`: berisi testcase aplikasi.

### Deployment pada Server

Pada deployment ini, digunakan docker containerization ke server Nginx

1. Login pada Docker Desktop
2. Build & Push \
   Sesuaikan tahap ini dengan username maupun url API masing-masing

   ```
   docker build -t jsndwrd/mjolnir-backend:latest . -f be.Dockerfile
   docker push jsndwrd/mjolnir-backend:latest

   docker build -t jsndwrd/mjolnir-frontend:latest --build-arg VITE_API_URL=http://103.150.227.154:21232 -f fe.Dockerfile .
   docker push jsndwrd/mjolnir-frontend:latest
   ```

   Untuk local deployment sendiri, cukup gunakan command berikut tanpa melanjutkan ke langkah 3.\
   Sesuaikan path backend dengan directory masing-masing

   ```
   docker build -t mjolnir-backend-local -f be.Dockerfile .
   docker run --rm -p 21232:21232 -e FRONTEND_URL=http://localhost:21231 -v "<directory-root>/algeo2-mjolnir/src/backend/data:/app/data:ro" mjolnir-backend-local

   docker build -t mjolnir-frontend-local --build-arg VITE_API_URL=http://localhost:21232 -f fe.Dockerfile .
   docker run --rm -p 21231:80 mjolnir-frontend-local
   ```

3. Pada server Nginx \
   Copy file `docker-compose.yml` ke dalam suatu folder dalam server.\
   Pada folder tersebut juga, pastikan sudah memiliki folder `data` yang berisikan `mapper.json`, `cover`, dan `txt`\
   Selain itu, jika server memiliki spesifikasi CPU ataupun RAM yang tidak memadai, kita dapat menjalankan `go run ./cache` secara lokal lalu menyimpan cache `lsa.gob` dan `pca.gob` yang dihasilkan pada folder `data/cache` pada server.\
   Selanjutnya, kita dapat melakukan pull & run docker containernya.\
   Pastikan juga bahwa konfigurasi Nginx sudah sesuai.\
   Contoh directory:

   ```
   algeo-izin
   --data
   ----cache
   ----mapper.json
   ----txt
   ----cover
   --docker-compose.yml
   ```

   Command Docker pada Server:

   ```
   docker pull jsndwrd/mjolnir-backend:latest
   docker pull jsndwrd/mjolnir-frontend:latest

   docker run -d --name mjolnir-backend -p 21232:21232 -e FRONTEND_URL=http://103.150.227.154:21231 -e VITE_API_URL=http://103.150.227.154:21232 -e PORT=21232 -v ~/apps/algeo-izin/data:/app/data:ro jsndwrd/mjolnir-backend:latest

   docker run -d --name mjolnir-frontend -p 21231:80 -e VITE_API_URL=http://103.150.227.154:21232 jsndwrd/mjolnir-frontend:latest
   ```

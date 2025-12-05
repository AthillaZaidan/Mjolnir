# Tugas Besar 2 Aljabar Linier dan Geometri

## Menjalankan Aplikasi

1. Frontend (Port 21231):

```bash
cd src/frontend
bun run dev --port 21231
```

2. Backend (Port 21232):

```bash
cd src/backend
go run .
```

### Purpose of each directory

1. `data`: to store application data, this should include huge datasets that is used in the applicaiton
2. `docs`: to store final report and other documents
3. `src`: to store source code of the application. Includes `frontend` and `backend` to store each respective component of the app
4. `test`: to store test cases

### Deployment pada Server

Pada deployment ini, digunakan docker containerization ke server Nginx

1. Login pada Docker Desktop
2. Build & Push \
   Sesuaikan tahap ini dengan username maupun url API masing-masing

```bash
docker build -t jsndwrd/mjolnir-backend:latest . -f be.Dockerfile
docker push jsndwrd/mjolnir-backend:latest

docker build -t jsndwrd/mjolnir-frontend:latest --build-arg VITE_API_URL=http://103.150.227.154:21232 -f fe.Dockerfile .
docker push jsndwrd/mjolnir-frontend:latest
```

3. Pada server Nginx \
   Copy file `docker-compose.yml` ke dalam suatu folder dalam server.\
   Pada folder tersebut juga, pastikan sudah memiliki folder `data` yang berisikan `mapper.json`, `cover`, dan `txt`\
   Selain itu, jika server memiliki spesifikasi CPU ataupun RAM yang tidak memadai, kita dapat menjalankan `go run ./cache` secara lokal lalu menyimpan cache `lsa.gob` dan `pca.gob` yang dihasilkan pada folder `data/cache` pada server.\
   Selanjutnya, kita dapat melakukan pull & run docker containernya.\
   Pastikan juga bahwa konfigurasi Nginx sudah sesuai.

```bash
docker pull jsndwrd/mjolnir-backend:latest
docker pull jsndwrd/mjolnir-frontend:latest

docker run -d --name mjolnir-backend -p 21232:21232 -e FRONTEND_URL=http://103.150.227.154:21231 -e VITE_API_URL=http://103.150.227.154:21232 -e PORT=21232 -v ~/apps/algeo-izin/data:/app/data:ro jsndwrd/mjolnir-backend:latest

docker run -d --name mjolnir-frontend -p 21231:80 -e VITE_API_URL=http://103.150.227.154:21232 jsndwrd/mjolnir-frontend:latest
```

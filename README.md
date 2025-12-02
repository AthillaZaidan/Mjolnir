[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/WQhgEYKW)

# Template Tugas Besar 2 Aljabar Linier dan Geometri

## How to Develop

The template base file structure is as below

```
root
├───data
├───docs
├───src
│   ├───backend
│   └───frontend
├───test
├───.gitignore
├───README.md
└───LICENSE
```

## Running

1. Frontend:

```bash
cd src/frontend
bun run dev
```

2. Backend:

```bash
cd src/backend
go run .
```

### Purpose of each directory

1. `data`: to store application data, this should include huge datasets that is used in the applicaiton
2. `docs`: to store final report and other documents
3. `src`: to store source code of the application. Includes `frontend` and `backend` to store each respective component of the app
4. `test`: to store test cases

### TUTOR DOKCERRR

1. login dulu
2. build & push (sesuaikan sama account masing-masing)

# Sesuaiin sama IP masing-masing

```bash
docker build -t jsndwrd/mjolnir-backend:latest . -f be.Dockerfile
docker push jsndwrd/mjolnir-backend:latest

docker build -t jsndwrd/mjolnir-frontend:latest \
  --build-arg VITE_API_URL=http://103.150.227.154:21232 \
  -f fe.Dockerfile .
docker push jsndwrd/mjolnir-frontend:latest
```

3. on server: (pastiin udah ada /data nya di server masing-masing)

```bash
docker run -d --name mjolnir-backend \
  -p 21232:21232 \
  -e FRONTEND_URL=http://103.150.227.154:21231 \
  -e VITE_API_URL=http://103.150.227.154:21232 \
  -v ~/apps/algeo-izin/data:/app/data:ro \
  jsndwrd/mjolnir:latest

docker run -d --name mjolnir-frontend \
  -p 21231:80 \
  jsndwrd/mjolnir-frontend:latest

```

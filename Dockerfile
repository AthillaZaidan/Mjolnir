# frontend
FROM oven/bun:1 AS frontend
WORKDIR /frontend
COPY src/frontend/package*.json src/frontend/bun.lock ./
RUN bun install
COPY src/frontend .
ARG VITE_API_URL=http://localhost:21232
ENV VITE_API_URL=${VITE_API_URL}
RUN bun run build

# backend
FROM golang:1.25 AS backend
WORKDIR /backend
COPY src/backend/go.mod src/backend/go.sum ./
RUN go mod download
COPY src/backend .
COPY --from=frontend /frontend/dist ./public
RUN GOOS=linux go build -o mjolnir ./main.go

FROM ubuntu:22.04
WORKDIR /app
COPY --from=backend /backend/mjolnir .
COPY --from=backend /backend/public ./public
RUN mkdir -p /app/data
VOLUME ["/app/data"]
EXPOSE 21232
ENTRYPOINT ["./mjolnir"]

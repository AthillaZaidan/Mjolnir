FROM oven/bun:1 AS build
WORKDIR /app
COPY src/frontend/package*.json src/frontend/bun.lock* ./
RUN bun install
COPY src/frontend .
ARG VITE_API_URL
ENV VITE_API_URL=${VITE_API_URL}
RUN bun run build

FROM nginx:alpine
COPY nginx-frontend.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80

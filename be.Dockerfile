FROM golang:1.22 AS backend
ENV GOTOOLCHAIN=auto
WORKDIR /backend
COPY src/backend/go.mod src/backend/go.sum ./
RUN go mod download
COPY src/backend .
RUN GOOS=linux go build -o mjolnir ./main.go

FROM ubuntu:22.04
WORKDIR /app
COPY --from=backend /backend/mjolnir .
RUN mkdir -p /app/data
VOLUME ["/app/data"]
EXPOSE 21232
ENTRYPOINT ["./mjolnir"]

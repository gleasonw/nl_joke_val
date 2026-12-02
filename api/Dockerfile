# Railway builds the nl_joke_val service from this Dockerfile (root dir api/).
# It replaces the Nixpacks auto-build so the runtime image can ship pg_dump,
# which backup.go needs. pg_dump must match the DB's major version (Postgres 16).

FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata postgresql16-client
COPY --from=build /out/api /app/api
WORKDIR /app
CMD ["/app/api"]

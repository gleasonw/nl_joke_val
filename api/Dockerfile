# Railway builds the nl_joke_val service from this Dockerfile (root dir api/).
# Database backups are Railway volume backups on the Postgres service, not done here.

FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /out/api /app/api
WORKDIR /app
CMD ["/app/api"]

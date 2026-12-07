# Build both the web server and the one-shot database migration utility.
FROM golang:1.27.4-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/odoris ./cmd/parfume_go \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dbmigrate ./cmd/dbmigrate

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/odoris /out/dbmigrate ./
COPY web ./web
COPY db/migrations ./db/migrations
RUN chown -R app:app /app
USER app
EXPOSE 8080
CMD ["./odoris"]
